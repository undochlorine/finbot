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
