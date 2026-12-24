package service

import (
	"context"
	"fmt"

	"finbot/internal/domain"
)

func (s *Service) Profile(ctx context.Context, userID domain.UserID) (domain.Profile, error) {
	user, err := s.users.Get(ctx, userID)
	if err != nil {
		return domain.Profile{}, fmt.Errorf("profile: %w", err)
	}
	return domain.Profile{
		Locale:          user.Locale,
		LastCurrency:    user.LastCurrency,
		Plan:            user.Plan,
		TrialEndsAt:     user.TrialEndsAt,
		DiscountPercent: user.DiscountPercent,
		Access:          domain.Entitlement(user, s.clock.Now()),
	}, nil
}

func (s *Service) requireFullAccess(ctx context.Context, userID domain.UserID) error {
	user, err := s.users.Get(ctx, userID)
	if err != nil {
		return fmt.Errorf("access: %w", err)
	}
	if domain.Entitlement(user, s.clock.Now()) != domain.AccessFull {
		return domain.ErrAccessDenied
	}
	return nil
}
