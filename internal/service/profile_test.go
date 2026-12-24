package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"finbot/internal/domain"
	"finbot/internal/service/mocks"
)

func TestProfile(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	pct := 50
	user := domain.User{
		TelegramID:      userA,
		Username:        "alice",
		Plan:            domain.PlanTrial,
		TrialEndsAt:     now.Add(168 * time.Hour),
		DiscountPercent: &pct,
		Locale:          domain.LocaleRU,
		LastCurrency:    "UAH",
	}

	t.Run("returns locale and last currency", func(t *testing.T) {
		users := mocks.NewMockUserRepository(t)
		clock := mocks.NewMockClock(t)
		svc := New(mocks.NewMockBankRepository(t), mocks.NewMockAutomationRepository(t), users, mocks.NewMockOperationRepository(t), passthroughTx(t), clock, testCfg(168*time.Hour, "USD"), nil)
		users.EXPECT().Get(ctx, userA).Return(user, nil)
		clock.EXPECT().Now().Return(now)

		got, err := svc.Profile(ctx, userA)
		require.NoError(t, err)
		require.Equal(t, domain.Profile{
			Locale:          domain.LocaleRU,
			LastCurrency:    "UAH",
			Plan:            domain.PlanTrial,
			TrialEndsAt:     user.TrialEndsAt,
			DiscountPercent: &pct,
			Access:          domain.AccessFull,
		}, got)
	})

	t.Run("unknown user", func(t *testing.T) {
		users := mocks.NewMockUserRepository(t)
		svc := New(mocks.NewMockBankRepository(t), mocks.NewMockAutomationRepository(t), users, mocks.NewMockOperationRepository(t), passthroughTx(t), mocks.NewMockClock(t), testCfg(168*time.Hour, "USD"), nil)
		users.EXPECT().Get(ctx, userB).Return(domain.User{}, domain.ErrUserNotFound)

		_, err := svc.Profile(ctx, userB)
		require.ErrorIs(t, err, domain.ErrUserNotFound)
	})
}

func TestRequireFullAccessAllowsFullEntitlement(t *testing.T) {
	ctx := context.Background()
	svc, banks, _, clock, users := newBankSvc(t)
	allowAccess(users, clock, userA)
	banks.EXPECT().GetByID(ctx, userA, int64(1)).Return(sampleBank(userA, 1, "Live", 0, true), nil)
	clock.EXPECT().Now().Return(fixedNow())
	updated := sampleBank(userA, 1, "Live", 0, false)
	updated.UpdatedAt = fixedNow()
	banks.EXPECT().Update(ctx, userA, updated).Return(updated, nil)

	got, err := svc.Toggle(ctx, userA, 1)
	require.NoError(t, err)
	require.False(t, got.IncludeInTotal)
}

func TestRequireFullAccessUnknownUser(t *testing.T) {
	ctx := context.Background()
	svc, banks, _, _, users := newBankSvc(t)
	users.EXPECT().Get(ctx, userB).Return(domain.User{}, domain.ErrUserNotFound)

	err := svc.Delete(ctx, userB, 1)
	require.ErrorIs(t, err, domain.ErrUserNotFound)
	require.True(t, banks.AssertNotCalled(t, "GetByID"))
}
