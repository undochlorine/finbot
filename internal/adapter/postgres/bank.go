package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"finbot/internal/domain"
	"finbot/internal/service"
)

var _ service.BankRepository = (*BankRepository)(nil)

const selectBank = `
		SELECT id, user_id, name, include_in_total, created_at, updated_at
		FROM banks`

type BankRepository struct {
	db *sql.DB
}

func NewBankRepository(db *sql.DB) *BankRepository {
	return &BankRepository{db: db}
}

func (r *BankRepository) Create(ctx context.Context, userID domain.UserID, bank domain.Bank) (domain.Bank, error) {
	norm, err := domain.NormalizeBankName(bank.Name)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("bank name: %w", err)
	}
	row := conn(ctx, r.db).QueryRowContext(ctx, `
		INSERT INTO banks (user_id, name, name_normalized, include_in_total, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, name, include_in_total, created_at, updated_at`,
		userID,
		bank.Name,
		norm,
		bank.IncludeInTotal,
		utcTime(bank.CreatedAt),
		utcTime(bank.UpdatedAt),
	)
	created, err := scanBank(row)
	if err != nil {
		if mapped := mapUnique(err); mapped != err {
			return domain.Bank{}, mapped
		}
		return domain.Bank{}, fmt.Errorf("create bank: %w", err)
	}
	return created, nil
}

func (r *BankRepository) GetByID(ctx context.Context, userID domain.UserID, bankID int64) (domain.Bank, error) {
	row := conn(ctx, r.db).QueryRowContext(ctx, selectBank+`
		WHERE id = $1 AND user_id = $2`+forUpdate(ctx), bankID, userID)
	bank, err := scanBankRow(row, "get bank")
	if err != nil {
		return domain.Bank{}, err
	}
	if err := r.loadBalances(ctx, userID, &bank); err != nil {
		return domain.Bank{}, err
	}
	return bank, nil
}

func (r *BankRepository) GetByName(ctx context.Context, userID domain.UserID, name string) (domain.Bank, error) {
	norm, err := domain.NormalizeBankName(name)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("bank name: %w", err)
	}
	row := conn(ctx, r.db).QueryRowContext(ctx, selectBank+`
		WHERE user_id = $1 AND name_normalized = $2`+forUpdate(ctx), userID, norm)
	bank, err := scanBankRow(row, "get bank by name")
	if err != nil {
		return domain.Bank{}, err
	}
	if err := r.loadBalances(ctx, userID, &bank); err != nil {
		return domain.Bank{}, err
	}
	return bank, nil
}

func (r *BankRepository) List(ctx context.Context, userID domain.UserID) (banks []domain.Bank, err error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, selectBank+`
		WHERE user_id = $1
		ORDER BY name_normalized`, userID)
	if err != nil {
		return nil, fmt.Errorf("list banks: %w", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("list banks close: %w", cerr)
		}
	}()

	banks = make([]domain.Bank, 0)
	for rows.Next() {
		var bank domain.Bank
		bank, err = scanBank(rows)
		if err != nil {
			return nil, fmt.Errorf("list banks: %w", err)
		}
		banks = append(banks, bank)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list banks: %w", err)
	}
	if err = r.attachBalances(ctx, userID, banks); err != nil {
		return nil, err
	}
	return banks, nil
}

func (r *BankRepository) Update(ctx context.Context, userID domain.UserID, bank domain.Bank) (domain.Bank, error) {
	norm, err := domain.NormalizeBankName(bank.Name)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("bank name: %w", err)
	}
	row := conn(ctx, r.db).QueryRowContext(ctx, `
		UPDATE banks
		SET name = $1, name_normalized = $2, include_in_total = $3, updated_at = $4
		WHERE id = $5 AND user_id = $6
		RETURNING id, user_id, name, include_in_total, created_at, updated_at`,
		bank.Name,
		norm,
		bank.IncludeInTotal,
		utcTime(bank.UpdatedAt),
		bank.ID,
		userID,
	)
	updated, err := scanBank(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Bank{}, domain.ErrBankNotFound
	}
	if err != nil {
		if mapped := mapUnique(err); mapped != err {
			return domain.Bank{}, mapped
		}
		return domain.Bank{}, fmt.Errorf("update bank: %w", err)
	}
	if err := r.loadBalances(ctx, userID, &updated); err != nil {
		return domain.Bank{}, err
	}
	return updated, nil
}

func (r *BankRepository) Delete(ctx context.Context, userID domain.UserID, bankID int64) error {
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		DELETE FROM banks
		WHERE id = $1 AND user_id = $2`, bankID, userID)
	if err != nil {
		return fmt.Errorf("delete bank: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete bank rows: %w", err)
	}
	if n == 0 {
		return domain.ErrBankNotFound
	}
	return nil
}

func (r *BankRepository) UpsertBalance(
	ctx context.Context,
	userID domain.UserID,
	bankID int64,
	currency string,
	amount domain.Money,
	at time.Time,
) (domain.Bank, error) {
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		UPDATE banks
		SET updated_at = $1
		WHERE id = $2 AND user_id = $3`,
		utcTime(at), bankID, userID,
	)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("touch bank: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return domain.Bank{}, fmt.Errorf("touch bank rows: %w", err)
	}
	if n == 0 {
		return domain.Bank{}, domain.ErrBankNotFound
	}
	if _, err := conn(ctx, r.db).ExecContext(ctx, `
		INSERT INTO bank_balances (bank_id, currency, balance_cents)
		VALUES ($1, $2, $3)
		ON CONFLICT (bank_id, currency) DO UPDATE SET balance_cents = EXCLUDED.balance_cents`,
		bankID, currency, int64(amount),
	); err != nil {
		return domain.Bank{}, fmt.Errorf("upsert balance: %w", err)
	}
	return r.GetByID(ctx, userID, bankID)
}

func (r *BankRepository) TotalIncluded(
	ctx context.Context,
	userID domain.UserID,
) (totals []domain.CurrencyTotal, err error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, `
		SELECT bb.currency, COALESCE(SUM(bb.balance_cents), 0)
		FROM bank_balances bb
		JOIN banks b ON b.id = bb.bank_id
		WHERE b.user_id = $1 AND b.include_in_total
		GROUP BY bb.currency`, userID)
	if err != nil {
		return nil, fmt.Errorf("total included: %w", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("total included close: %w", cerr)
		}
	}()

	totals = make([]domain.CurrencyTotal, 0)
	for rows.Next() {
		var (
			code  string
			cents int64
		)
		if err = rows.Scan(&code, &cents); err != nil {
			return nil, fmt.Errorf("total included: %w", err)
		}
		totals = append(totals, domain.CurrencyTotal{Currency: code, Amount: domain.Money(cents)})
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("total included: %w", err)
	}
	return totals, nil
}

func (r *BankRepository) loadBalances(ctx context.Context, userID domain.UserID, bank *domain.Bank) (err error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, `
		SELECT bb.currency, bb.balance_cents
		FROM bank_balances bb
		JOIN banks b ON b.id = bb.bank_id
		WHERE bb.bank_id = $1 AND b.user_id = $2`, bank.ID, userID)
	if err != nil {
		return fmt.Errorf("load balances: %w", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("load balances close: %w", cerr)
		}
	}()

	bank.Balances = make([]domain.Balance, 0)
	for rows.Next() {
		var row domain.Balance
		var cents int64
		if err = rows.Scan(&row.Currency, &cents); err != nil {
			return fmt.Errorf("load balances: %w", err)
		}
		row.Amount = domain.Money(cents)
		bank.Balances = append(bank.Balances, row)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("load balances: %w", err)
	}
	domain.SortBalances(bank.Balances)
	return nil
}

func (r *BankRepository) attachBalances(ctx context.Context, userID domain.UserID, banks []domain.Bank) (err error) {
	if len(banks) == 0 {
		return nil
	}
	rows, err := conn(ctx, r.db).QueryContext(ctx, `
		SELECT bb.bank_id, bb.currency, bb.balance_cents
		FROM bank_balances bb
		JOIN banks b ON b.id = bb.bank_id
		WHERE b.user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("attach balances: %w", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("attach balances close: %w", cerr)
		}
	}()

	byBank := make(map[int64][]domain.Balance, len(banks))
	for rows.Next() {
		var (
			bankID int64
			row    domain.Balance
			cents  int64
		)
		if err = rows.Scan(&bankID, &row.Currency, &cents); err != nil {
			return fmt.Errorf("attach balances: %w", err)
		}
		row.Amount = domain.Money(cents)
		byBank[bankID] = append(byBank[bankID], row)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("attach balances: %w", err)
	}
	for i := range banks {
		banks[i].Balances = byBank[banks[i].ID]
		domain.SortBalances(banks[i].Balances)
	}
	return nil
}

func scanBankRow(row *sql.Row, op string) (domain.Bank, error) {
	bank, err := scanBank(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Bank{}, domain.ErrBankNotFound
	}
	if err != nil {
		return domain.Bank{}, scanErr(op, err)
	}
	return bank, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanBank(row rowScanner) (domain.Bank, error) {
	var b domain.Bank
	err := row.Scan(&b.ID, &b.UserID, &b.Name, &b.IncludeInTotal, &b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("scan bank: %w", err)
	}
	b.CreatedAt = utcTime(b.CreatedAt)
	b.UpdatedAt = utcTime(b.UpdatedAt)
	return b, nil
}
