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

var _ service.AutomationRepository = (*AutomationRepository)(nil)

const selectAutomation = `
		SELECT id, user_id, name, created_at, updated_at
		FROM automations`

type AutomationRepository struct {
	db *sql.DB
}

func NewAutomationRepository(db *sql.DB) *AutomationRepository {
	return &AutomationRepository{db: db}
}

func (r *AutomationRepository) Create(
	ctx context.Context,
	userID domain.UserID,
	automation domain.Automation,
) (domain.Automation, error) {
	norm, err := domain.NormalizeBankName(automation.Name)
	if err != nil {
		return domain.Automation{}, domain.ErrInvalidAutomationName
	}
	row := conn(ctx, r.db).QueryRowContext(ctx, `
		INSERT INTO automations (user_id, name, name_normalized, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, name, created_at, updated_at`,
		userID,
		automation.Name,
		norm,
		utcTime(automation.CreatedAt),
		utcTime(automation.UpdatedAt),
	)
	created, err := scanAutomation(row)
	if err != nil {
		if mapped := mapUnique(err); mapped != err {
			return domain.Automation{}, mapped
		}
		return domain.Automation{}, fmt.Errorf("create automation: %w", err)
	}
	if err := r.insertSteps(ctx, created.ID, automation.Steps); err != nil {
		return domain.Automation{}, err
	}
	created.Steps = automation.Steps
	return created, nil
}

func (r *AutomationRepository) Get(
	ctx context.Context,
	userID domain.UserID,
	automationID int64,
) (domain.Automation, error) {
	row := conn(ctx, r.db).QueryRowContext(ctx, selectAutomation+`
		WHERE id = $1 AND user_id = $2`+forUpdate(ctx), automationID, userID)
	automation, err := scanAutomationRow(row, "get automation")
	if err != nil {
		return domain.Automation{}, err
	}
	if err := r.loadSteps(ctx, userID, &automation); err != nil {
		return domain.Automation{}, err
	}
	return automation, nil
}

func (r *AutomationRepository) GetByName(
	ctx context.Context,
	userID domain.UserID,
	name string,
) (domain.Automation, error) {
	norm, err := domain.NormalizeBankName(name)
	if err != nil {
		return domain.Automation{}, domain.ErrInvalidAutomationName
	}
	row := conn(ctx, r.db).QueryRowContext(ctx, selectAutomation+`
		WHERE user_id = $1 AND name_normalized = $2`+forUpdate(ctx), userID, norm)
	automation, err := scanAutomationRow(row, "get automation by name")
	if err != nil {
		return domain.Automation{}, err
	}
	if err := r.loadSteps(ctx, userID, &automation); err != nil {
		return domain.Automation{}, err
	}
	return automation, nil
}

func (r *AutomationRepository) List(
	ctx context.Context,
	userID domain.UserID,
) (automations []domain.Automation, err error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, selectAutomation+`
		WHERE user_id = $1
		ORDER BY name_normalized, id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list automations: %w", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("list automations close: %w", cerr)
		}
	}()

	automations = make([]domain.Automation, 0)
	for rows.Next() {
		var automation domain.Automation
		automation, err = scanAutomation(rows)
		if err != nil {
			return nil, fmt.Errorf("list automations: %w", err)
		}
		automations = append(automations, automation)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("list automations: %w", err)
	}
	if err = r.attachSteps(ctx, userID, automations); err != nil {
		return nil, err
	}
	return automations, nil
}

func (r *AutomationRepository) Reset(
	ctx context.Context,
	userID domain.UserID,
	automationID int64,
	steps []domain.AutomationStep,
	at time.Time,
) (domain.Automation, error) {
	row := conn(ctx, r.db).QueryRowContext(ctx, `
		UPDATE automations
		SET updated_at = $1
		WHERE id = $2 AND user_id = $3
		RETURNING id, user_id, name, created_at, updated_at`,
		utcTime(at), automationID, userID,
	)
	updated, err := scanAutomation(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Automation{}, domain.ErrAutomationNotFound
	}
	if err != nil {
		return domain.Automation{}, fmt.Errorf("reset automation: %w", err)
	}
	if _, err := conn(ctx, r.db).ExecContext(ctx, `
		DELETE FROM automation_steps
		WHERE automation_id IN (
			SELECT id FROM automations WHERE id = $1 AND user_id = $2
		)`, automationID, userID); err != nil {
		return domain.Automation{}, fmt.Errorf("reset automation steps: %w", err)
	}
	if err := r.insertSteps(ctx, automationID, steps); err != nil {
		return domain.Automation{}, err
	}
	updated.Steps = steps
	return updated, nil
}

func (r *AutomationRepository) Delete(ctx context.Context, userID domain.UserID, automationID int64) error {
	res, err := conn(ctx, r.db).ExecContext(ctx, `
		DELETE FROM automations
		WHERE id = $1 AND user_id = $2`, automationID, userID)
	if err != nil {
		return fmt.Errorf("delete automation: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete automation rows: %w", err)
	}
	if n == 0 {
		return domain.ErrAutomationNotFound
	}
	return nil
}

func (r *AutomationRepository) insertSteps(
	ctx context.Context,
	automationID int64,
	steps []domain.AutomationStep,
) error {
	for _, step := range steps {
		if _, err := conn(ctx, r.db).ExecContext(ctx, `
			INSERT INTO automation_steps (
				automation_id, position, kind, bank_id, currency, amount_cents
			) VALUES ($1, $2, $3, $4, $5, $6)`,
			automationID,
			step.Position,
			step.Kind,
			step.BankID,
			step.Currency,
			int64(step.AmountCents),
		); err != nil {
			return fmt.Errorf("insert automation step: %w", err)
		}
	}
	return nil
}

func (r *AutomationRepository) loadSteps(
	ctx context.Context,
	userID domain.UserID,
	automation *domain.Automation,
) (err error) {
	rows, err := conn(ctx, r.db).QueryContext(ctx, `
		SELECT s.position, s.kind, s.bank_id, s.currency, s.amount_cents
		FROM automation_steps s
		JOIN automations a ON a.id = s.automation_id
		WHERE s.automation_id = $1 AND a.user_id = $2
		ORDER BY s.position`, automation.ID, userID)
	if err != nil {
		return fmt.Errorf("load automation steps: %w", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("load automation steps close: %w", cerr)
		}
	}()

	automation.Steps = make([]domain.AutomationStep, 0)
	for rows.Next() {
		step, scanErr := scanAutomationStep(rows)
		if scanErr != nil {
			return fmt.Errorf("load automation steps: %w", scanErr)
		}
		automation.Steps = append(automation.Steps, step)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("load automation steps: %w", err)
	}
	return nil
}

func (r *AutomationRepository) attachSteps(
	ctx context.Context,
	userID domain.UserID,
	automations []domain.Automation,
) (err error) {
	if len(automations) == 0 {
		return nil
	}
	rows, err := conn(ctx, r.db).QueryContext(ctx, `
		SELECT s.automation_id, s.position, s.kind, s.bank_id, s.currency, s.amount_cents
		FROM automation_steps s
		JOIN automations a ON a.id = s.automation_id
		WHERE a.user_id = $1
		ORDER BY s.automation_id, s.position`, userID)
	if err != nil {
		return fmt.Errorf("attach automation steps: %w", err)
	}
	defer func() {
		if cerr := rows.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("attach automation steps close: %w", cerr)
		}
	}()

	byID := make(map[int64][]domain.AutomationStep, len(automations))
	for rows.Next() {
		var automationID int64
		var step domain.AutomationStep
		var cents int64
		if err = rows.Scan(
			&automationID, &step.Position, &step.Kind, &step.BankID, &step.Currency, &cents,
		); err != nil {
			return fmt.Errorf("attach automation steps: %w", err)
		}
		step.AmountCents = domain.Money(cents)
		byID[automationID] = append(byID[automationID], step)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("attach automation steps: %w", err)
	}
	for i := range automations {
		automations[i].Steps = byID[automations[i].ID]
		if automations[i].Steps == nil {
			automations[i].Steps = make([]domain.AutomationStep, 0)
		}
	}
	return nil
}

func scanAutomationRow(row *sql.Row, op string) (domain.Automation, error) {
	automation, err := scanAutomation(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Automation{}, domain.ErrAutomationNotFound
	}
	if err != nil {
		return domain.Automation{}, scanErr(op, err)
	}
	return automation, nil
}

func scanAutomation(row rowScanner) (domain.Automation, error) {
	var a domain.Automation
	err := row.Scan(&a.ID, &a.UserID, &a.Name, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return domain.Automation{}, fmt.Errorf("scan automation: %w", err)
	}
	a.CreatedAt = utcTime(a.CreatedAt)
	a.UpdatedAt = utcTime(a.UpdatedAt)
	return a, nil
}

func scanAutomationStep(row rowScanner) (domain.AutomationStep, error) {
	var step domain.AutomationStep
	var cents int64
	if err := row.Scan(&step.Position, &step.Kind, &step.BankID, &step.Currency, &cents); err != nil {
		return domain.AutomationStep{}, fmt.Errorf("scan automation step: %w", err)
	}
	step.AmountCents = domain.Money(cents)
	return step, nil
}
