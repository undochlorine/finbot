package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"finbot/internal/domain"
)

type AutomationRepository interface {
	Create(ctx context.Context, userID domain.UserID, automation domain.Automation) (domain.Automation, error)
	Get(ctx context.Context, userID domain.UserID, automationID int64) (domain.Automation, error)
	GetByName(ctx context.Context, userID domain.UserID, name string) (domain.Automation, error)
	List(ctx context.Context, userID domain.UserID) ([]domain.Automation, error)
	Reset(
		ctx context.Context,
		userID domain.UserID,
		automationID int64,
		steps []domain.AutomationStep,
		at time.Time,
	) (domain.Automation, error)
	Delete(ctx context.Context, userID domain.UserID, automationID int64) error
}

func (s *Service) CreateAutomation(
	ctx context.Context,
	userID domain.UserID,
	name string,
	steps []domain.AutomationStep,
) (domain.Automation, error) {
	name = strings.TrimSpace(name)
	if _, err := domain.NormalizeBankName(name); err != nil {
		return domain.Automation{}, domain.ErrInvalidAutomationName
	}
	prepared, err := prepareAutomationSteps(steps)
	if err != nil {
		return domain.Automation{}, err
	}

	now := s.clock.Now()
	var created domain.Automation
	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.requireAutomationBanks(ctx, userID, prepared); err != nil {
			return err
		}
		_, err := s.automations.GetByName(ctx, userID, name)
		if err == nil {
			return domain.ErrAutomationNameTaken
		}
		if !errors.Is(err, domain.ErrAutomationNotFound) {
			return fmt.Errorf("check automation name: %w", err)
		}
		created, err = s.automations.Create(ctx, userID, domain.Automation{
			UserID:    userID,
			Name:      name,
			Steps:     prepared,
			CreatedAt: now,
			UpdatedAt: now,
		})
		if err != nil {
			return fmt.Errorf("insert automation: %w", err)
		}
		return nil
	}); err != nil {
		return domain.Automation{}, fmt.Errorf("create automation: %w", err)
	}
	return created, nil
}

func (s *Service) ResetAutomation(
	ctx context.Context,
	userID domain.UserID,
	automationID int64,
	steps []domain.AutomationStep,
) (domain.Automation, error) {
	prepared, err := prepareAutomationSteps(steps)
	if err != nil {
		return domain.Automation{}, err
	}

	now := s.clock.Now()
	var updated domain.Automation
	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		if _, err := s.automations.Get(ctx, userID, automationID); err != nil {
			return fmt.Errorf("get automation: %w", err)
		}
		if err := s.requireAutomationBanks(ctx, userID, prepared); err != nil {
			return err
		}
		updated, err = s.automations.Reset(ctx, userID, automationID, prepared, now)
		if err != nil {
			return fmt.Errorf("reset automation: %w", err)
		}
		return nil
	}); err != nil {
		return domain.Automation{}, fmt.Errorf("reset automation: %w", err)
	}
	return updated, nil
}

func (s *Service) DeleteAutomation(ctx context.Context, userID domain.UserID, automationID int64) error {
	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.automations.Delete(ctx, userID, automationID); err != nil {
			return fmt.Errorf("delete automation: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("delete automation: %w", err)
	}
	return nil
}

func (s *Service) GetAutomation(
	ctx context.Context,
	userID domain.UserID,
	automationID int64,
) (domain.Automation, error) {
	automation, err := s.automations.Get(ctx, userID, automationID)
	if err != nil {
		return domain.Automation{}, fmt.Errorf("get automation: %w", err)
	}
	return automation, nil
}

func (s *Service) GetAutomationByName(
	ctx context.Context,
	userID domain.UserID,
	name string,
) (domain.Automation, error) {
	automation, err := s.automations.GetByName(ctx, userID, name)
	if err != nil {
		return domain.Automation{}, fmt.Errorf("get automation by name: %w", err)
	}
	return automation, nil
}

func (s *Service) ListAutomations(ctx context.Context, userID domain.UserID) ([]domain.Automation, error) {
	automations, err := s.automations.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list automations: %w", err)
	}
	return automations, nil
}

func (s *Service) Run(
	ctx context.Context,
	userID domain.UserID,
	automationID int64,
) (domain.Automation, []domain.AutomationResult, error) {
	var ran domain.Automation
	var results []domain.AutomationResult
	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		automation, err := s.automations.Get(ctx, userID, automationID)
		if err != nil {
			return fmt.Errorf("get automation: %w", err)
		}
		if err := s.requireAutomationBanks(ctx, userID, automation.Steps); err != nil {
			return err
		}
		applied, err := s.applyAutomationSteps(ctx, userID, automation.Steps)
		if err != nil {
			return err
		}
		ran = automation
		results = applied
		return nil
	}); err != nil {
		return domain.Automation{}, nil, fmt.Errorf("run automation: %w", err)
	}
	return ran, results, nil
}

func (s *Service) applyAutomationSteps(
	ctx context.Context,
	userID domain.UserID,
	steps []domain.AutomationStep,
) ([]domain.AutomationResult, error) {
	var lastCode string
	var lastAt time.Time
	results := make([]domain.AutomationResult, 0, len(steps))
	for _, step := range steps {
		if step.Kind == domain.AutomationKindFill {
			return nil, domain.ErrAutomationFillUnavailable
		}
		code, err := domain.ParseCurrency(step.Currency)
		if err != nil {
			return nil, fmt.Errorf("currency: %w", err)
		}
		updated, typ, err := s.applyAutomationMoney(ctx, userID, step, code)
		if err != nil {
			return nil, err
		}
		after, _ := updated.Amount(code)
		before := after - step.AmountCents
		if step.Kind == domain.AutomationKindSpend {
			before = after + step.AmountCents
		}
		if err := s.appendOp(ctx, domain.Operation{
			UserID:       userID,
			BankID:       ptr(updated.ID),
			Type:         typ,
			Amount:       step.AmountCents,
			BalanceAfter: ptr(after),
			Currency:     code,
			Meta:         updated.Name,
			CreatedAt:    updated.UpdatedAt,
		}); err != nil {
			return nil, err
		}
		results = append(results, domain.AutomationResult{
			Kind:     step.Kind,
			BankName: updated.Name,
			Currency: code,
			Amount:   step.AmountCents,
			Before:   before,
			After:    after,
		})
		lastCode = code
		lastAt = updated.UpdatedAt
	}
	if lastCode == "" {
		return nil, domain.ErrEmptyAutomationSteps
	}
	if err := s.users.SetLastCurrency(ctx, userID, lastCode, lastAt); err != nil {
		return nil, fmt.Errorf("set last currency: %w", err)
	}
	return results, nil
}

func (s *Service) applyAutomationMoney(
	ctx context.Context,
	userID domain.UserID,
	step domain.AutomationStep,
	code string,
) (domain.Bank, domain.OperationType, error) {
	switch step.Kind {
	case domain.AutomationKindAdd:
		updated, err := s.shift(ctx, userID, step.BankID, code, step.AmountCents, true)
		if err != nil {
			return domain.Bank{}, "", err
		}
		return updated, domain.OperationAdd, nil
	case domain.AutomationKindSpend:
		updated, err := s.shift(ctx, userID, step.BankID, code, -step.AmountCents, false)
		if err != nil {
			return domain.Bank{}, "", err
		}
		return updated, domain.OperationSpend, nil
	default:
		return domain.Bank{}, "", domain.ErrInvalidAutomationStep
	}
}

func prepareAutomationSteps(steps []domain.AutomationStep) ([]domain.AutomationStep, error) {
	if len(steps) == 0 {
		return nil, domain.ErrEmptyAutomationSteps
	}
	prepared := make([]domain.AutomationStep, 0, len(steps))
	for i, step := range steps {
		if !domain.ValidAutomationKind(step.Kind) {
			return nil, domain.ErrInvalidAutomationStep
		}
		if step.AmountCents < 0 {
			return nil, domain.ErrInvalidAmount
		}
		code, err := domain.ParseCurrency(step.Currency)
		if err != nil {
			return nil, fmt.Errorf("currency: %w", err)
		}
		prepared = append(prepared, domain.AutomationStep{
			Position:    i + 1,
			Kind:        step.Kind,
			BankID:      step.BankID,
			Currency:    code,
			AmountCents: step.AmountCents,
		})
	}
	return prepared, nil
}

func (s *Service) requireAutomationBanks(
	ctx context.Context,
	userID domain.UserID,
	steps []domain.AutomationStep,
) error {
	ids := make([]int64, 0, len(steps))
	seen := make(map[int64]struct{}, len(steps))
	for _, step := range steps {
		if _, ok := seen[step.BankID]; ok {
			continue
		}
		seen[step.BankID] = struct{}{}
		ids = append(ids, step.BankID)
	}
	slices.Sort(ids)
	for _, id := range ids {
		if _, err := s.banks.GetByID(ctx, userID, id); err != nil {
			return fmt.Errorf("get bank: %w", err)
		}
	}
	return nil
}
