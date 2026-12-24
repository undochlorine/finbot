package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"finbot/internal/domain"
	"finbot/internal/release"
	"finbot/internal/service"
)

var _ release.Users = (*UserRepository)(nil)

var _ service.UserRepository = (*UserRepository)(nil)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Get(ctx context.Context, userID domain.UserID) (domain.User, error) {
	row := conn(ctx, r.db).QueryRowContext(ctx, `
		SELECT telegram_id, username, last_activity_at, plan, trial_ends_at, discount_percent,
		       locale, referred_by, last_currency, inactivity_warned_at, created_at, updated_at
		FROM users
		WHERE telegram_id = $1`, userID)
	user, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (r *UserRepository) Upsert(ctx context.Context, user domain.User) (domain.User, error) {
	_, err := conn(ctx, r.db).ExecContext(ctx, `
		INSERT INTO users (
			telegram_id, username, last_activity_at, plan, trial_ends_at, discount_percent,
			locale, referred_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (telegram_id) DO UPDATE SET
			username = excluded.username,
			last_activity_at = excluded.last_activity_at,
			updated_at = excluded.updated_at,
			inactivity_warned_at = NULL`,
		user.TelegramID,
		user.Username,
		utcTime(user.LastActivityAt),
		user.Plan,
		utcTime(user.TrialEndsAt),
		nullInt(user.DiscountPercent),
		user.Locale,
		nullUserID(user.ReferredBy),
		utcTime(user.CreatedAt),
		utcTime(user.UpdatedAt),
	)
	if err != nil {
		return domain.User{}, fmt.Errorf("upsert user: %w", err)
	}
	return r.Get(ctx, user.TelegramID)
}

func (r *UserRepository) TouchActivity(ctx context.Context, userID domain.UserID, at time.Time) error {
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		UPDATE users
		SET last_activity_at = $1, updated_at = $2, inactivity_warned_at = NULL
		WHERE telegram_id = $3`, utcTime(at), utcTime(at), userID)
	if err != nil {
		return fmt.Errorf("touch activity: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("touch activity rows: %w", err)
	}
	if n == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) SetReferredByIfEmpty(ctx context.Context, userID, referredBy domain.UserID) error {
	if referredBy == userID {
		return nil
	}
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		UPDATE users
		SET referred_by = $1
		WHERE telegram_id = $2 AND referred_by IS NULL`, referredBy, userID)
	if err != nil {
		return fmt.Errorf("set referred by: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("set referred by rows: %w", err)
	}
	if n > 0 {
		return nil
	}
	if _, err := r.Get(ctx, userID); err != nil {
		return err
	}
	return nil
}

func (r *UserRepository) LastCurrency(ctx context.Context, userID domain.UserID) (string, error) {
	var code string
	err := conn(ctx, r.db).QueryRowContext(ctx, `
		SELECT last_currency FROM users WHERE telegram_id = $1`, userID).Scan(&code)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrUserNotFound
	}
	if err != nil {
		return "", fmt.Errorf("last currency: %w", err)
	}
	return code, nil
}

func (r *UserRepository) SetLastCurrency(ctx context.Context, userID domain.UserID, code string, at time.Time) error {
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		UPDATE users
		SET last_currency = $1, updated_at = $2
		WHERE telegram_id = $3`, code, utcTime(at), userID)
	if err != nil {
		return fmt.Errorf("set last currency: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("set last currency rows: %w", err)
	}
	if n == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) SetLocale(ctx context.Context, userID domain.UserID, locale string, at time.Time) error {
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		UPDATE users
		SET locale = $1, updated_at = $2
		WHERE telegram_id = $3`, locale, utcTime(at), userID)
	if err != nil {
		return fmt.Errorf("set locale: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("set locale rows: %w", err)
	}
	if n == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) ReleaseRecipients(ctx context.Context) (out []domain.ReleaseRecipient, err error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, `
		SELECT telegram_id, locale
		FROM users
		ORDER BY telegram_id`)
	if err != nil {
		return nil, fmt.Errorf("release recipients: %w", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("release recipients close: %w", cerr)
		}
	}()
	out = make([]domain.ReleaseRecipient, 0)
	for rows.Next() {
		var user domain.ReleaseRecipient
		if err = rows.Scan(&user.ID, &user.Locale); err != nil {
			return nil, fmt.Errorf("scan release recipient: %w", err)
		}
		out = append(out, user)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("release recipients: %w", err)
	}
	return out, nil
}

func (r *UserRepository) ClaimRelease(ctx context.Context, bodySHA string, at time.Time) (bool, error) {
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		INSERT INTO release_broadcast (body_sha, sent_at)
		VALUES ($1, $2)
		ON CONFLICT (body_sha) DO NOTHING`, bodySHA, utcTime(at))
	if err != nil {
		return false, fmt.Errorf("claim release: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("claim release rows: %w", err)
	}
	return n == 1, nil
}

func (r *UserRepository) ListDue(ctx context.Context, warnBefore time.Time) (out []domain.User, err error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, `
		SELECT telegram_id, username, last_activity_at, plan, trial_ends_at, discount_percent,
		       locale, referred_by, last_currency, inactivity_warned_at, created_at, updated_at
		FROM users
		WHERE last_activity_at < $1
		ORDER BY telegram_id`, utcTime(warnBefore))
	if err != nil {
		return nil, fmt.Errorf("list due users: %w", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("list due users close: %w", cerr)
		}
	}()
	out = make([]domain.User, 0)
	for rows.Next() {
		user, scanErr := scanUser(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, user)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list due users: %w", err)
	}
	return out, nil
}

func (r *UserRepository) MarkWarned(ctx context.Context, userID domain.UserID, at time.Time) error {
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		UPDATE users
		SET inactivity_warned_at = $1, updated_at = $1
		WHERE telegram_id = $2`, utcTime(at), userID)
	if err != nil {
		return fmt.Errorf("mark warned: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("mark warned rows: %w", err)
	}
	if n == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) DeleteInactive(
	ctx context.Context,
	userID domain.UserID,
	warnedBefore time.Time,
) (bool, error) {
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		DELETE FROM users
		WHERE telegram_id = $1
		  AND plan <> $2
		  AND inactivity_warned_at IS NOT NULL
		  AND inactivity_warned_at <= $3
		  AND inactivity_warned_at >= last_activity_at`,
		userID, domain.PlanPaid, utcTime(warnedBefore))
	if err != nil {
		return false, fmt.Errorf("delete inactive: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete inactive rows: %w", err)
	}
	return n == 1, nil
}

func scanUser(row rowScanner) (domain.User, error) {
	var (
		u          domain.User
		username   sql.NullString
		discount   sql.NullInt64
		referredBy sql.NullInt64
		warnedAt   sql.NullTime
	)
	err := row.Scan(
		&u.TelegramID, &username, &u.LastActivityAt, &u.Plan, &u.TrialEndsAt, &discount,
		&u.Locale, &referredBy, &u.LastCurrency, &warnedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, fmt.Errorf("scan user: %w", err)
	}
	u.Username = username.String
	u.DiscountPercent = intPtr(discount)
	u.ReferredBy = userIDPtr(referredBy)
	u.InactivityWarnedAt = timePtr(warnedAt)
	u.LastActivityAt = utcTime(u.LastActivityAt)
	u.TrialEndsAt = utcTime(u.TrialEndsAt)
	u.CreatedAt = utcTime(u.CreatedAt)
	u.UpdatedAt = utcTime(u.UpdatedAt)
	return u, nil
}
