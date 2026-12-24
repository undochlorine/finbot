package inactivity

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"finbot/internal/domain"
	"finbot/internal/inactivity/mocks"
	"finbot/internal/text"
)

func TestPurgeWarnsAtSeventyFivePercent(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour
	warnBefore := now.Add(-ttl * 3 / 4)
	user := domain.User{
		TelegramID:     11,
		Plan:           domain.PlanFree,
		Locale:         domain.LocaleEN,
		LastActivityAt: warnBefore.Add(-time.Hour),
	}

	users := mocks.NewMockUsers(t)
	cache := mocks.NewMockCache(t)
	notify := mocks.NewMockNotifier(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, warnBefore).Return([]domain.User{user}, nil)
	notify.EXPECT().Notify(ctx, user.TelegramID, text.For(domain.LocaleEN).InactivityWarning).Return(nil)
	users.EXPECT().MarkWarned(ctx, user.TelegramID, now).Return(nil)

	job := New(users, cache, notify, clock, ttl)
	require.NoError(t, job.Purge(ctx))
	require.True(t, users.AssertNotCalled(t, "DeleteInactive"))
	require.True(t, cache.AssertNotCalled(t, "Delete"))
}

func TestPurgeWarnsInUserLocale(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour
	warnBefore := now.Add(-ttl * 3 / 4)
	user := domain.User{
		TelegramID:     12,
		Plan:           domain.PlanTrial,
		Locale:         domain.LocaleRU,
		LastActivityAt: warnBefore.Add(-time.Hour),
	}

	users := mocks.NewMockUsers(t)
	notify := mocks.NewMockNotifier(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, warnBefore).Return([]domain.User{user}, nil)
	notify.EXPECT().Notify(ctx, user.TelegramID, text.For(domain.LocaleRU).InactivityWarning).Return(nil)
	users.EXPECT().MarkWarned(ctx, user.TelegramID, now).Return(nil)

	job := New(users, mocks.NewMockCache(t), notify, clock, ttl)
	require.NoError(t, job.Purge(ctx))
}

func TestPurgeDoesNotWarnPayingUser(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour
	warnBefore := now.Add(-ttl * 3 / 4)
	user := domain.User{
		TelegramID:     22,
		Plan:           domain.PlanPaid,
		Locale:         domain.LocaleEN,
		LastActivityAt: now.Add(-ttl - time.Hour),
	}

	users := mocks.NewMockUsers(t)
	cache := mocks.NewMockCache(t)
	notify := mocks.NewMockNotifier(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, warnBefore).Return([]domain.User{user}, nil)

	job := New(users, cache, notify, clock, ttl)
	require.NoError(t, job.Purge(ctx))
	require.True(t, notify.AssertNotCalled(t, "Notify"))
	require.True(t, users.AssertNotCalled(t, "MarkWarned"))
	require.True(t, users.AssertNotCalled(t, "DeleteInactive"))
	require.True(t, cache.AssertNotCalled(t, "Delete"))
}

func TestPurgeDeletesAfterWarningGrace(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour
	warnBefore := now.Add(-ttl * 3 / 4)
	warnedAt := now.Add(-ttl / 4)
	user := domain.User{
		TelegramID:         33,
		Plan:               domain.PlanFree,
		Locale:             domain.LocaleEN,
		LastActivityAt:     now.Add(-ttl - time.Hour),
		InactivityWarnedAt: &warnedAt,
	}

	users := mocks.NewMockUsers(t)
	cache := mocks.NewMockCache(t)
	notify := mocks.NewMockNotifier(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, warnBefore).Return([]domain.User{user}, nil)
	users.EXPECT().DeleteInactive(ctx, user.TelegramID, now.Add(-ttl/4)).Return(true, nil)
	cache.EXPECT().Delete(ctx, "fsm:33").Return(nil)

	job := New(users, cache, notify, clock, ttl)
	require.NoError(t, job.Purge(ctx))
	require.True(t, notify.AssertNotCalled(t, "Notify"))
}

func TestPurgeKeepsWarnedUserDuringGrace(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour
	warnBefore := now.Add(-ttl * 3 / 4)
	warnedAt := now.Add(-ttl/4 + time.Hour)
	user := domain.User{
		TelegramID:         34,
		Plan:               domain.PlanTrial,
		Locale:             domain.LocaleEN,
		LastActivityAt:     warnBefore.Add(-time.Hour),
		InactivityWarnedAt: &warnedAt,
	}

	users := mocks.NewMockUsers(t)
	cache := mocks.NewMockCache(t)
	notify := mocks.NewMockNotifier(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, warnBefore).Return([]domain.User{user}, nil)

	job := New(users, cache, notify, clock, ttl)
	require.NoError(t, job.Purge(ctx))
	require.True(t, notify.AssertNotCalled(t, "Notify"))
	require.True(t, users.AssertNotCalled(t, "DeleteInactive"))
	require.True(t, cache.AssertNotCalled(t, "Delete"))
}

func TestPurgeWarnsOverdueUserBeforeDelete(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour
	warnBefore := now.Add(-ttl * 3 / 4)
	user := domain.User{
		TelegramID:     35,
		Plan:           domain.PlanFree,
		Locale:         domain.LocaleEN,
		LastActivityAt: now.Add(-ttl - 48*time.Hour),
	}

	users := mocks.NewMockUsers(t)
	cache := mocks.NewMockCache(t)
	notify := mocks.NewMockNotifier(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, warnBefore).Return([]domain.User{user}, nil)
	notify.EXPECT().Notify(ctx, user.TelegramID, text.For(domain.LocaleEN).InactivityWarning).Return(nil)
	users.EXPECT().MarkWarned(ctx, user.TelegramID, now).Return(nil)

	job := New(users, cache, notify, clock, ttl)
	require.NoError(t, job.Purge(ctx))
	require.True(t, users.AssertNotCalled(t, "DeleteInactive"))
}

func TestPurgeDoesNotMarkWarnedWhenNotifyFails(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour
	warnBefore := now.Add(-ttl * 3 / 4)
	user := domain.User{
		TelegramID:     36,
		Plan:           domain.PlanFree,
		Locale:         domain.LocaleEN,
		LastActivityAt: warnBefore.Add(-time.Hour),
	}

	users := mocks.NewMockUsers(t)
	notify := mocks.NewMockNotifier(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, warnBefore).Return([]domain.User{user}, nil)
	notify.EXPECT().Notify(ctx, user.TelegramID, text.For(domain.LocaleEN).InactivityWarning).
		Return(errors.New("telegram down"))

	job := New(users, mocks.NewMockCache(t), notify, clock, ttl)
	require.NoError(t, job.Purge(ctx))
	require.True(t, users.AssertNotCalled(t, "MarkWarned"))
}

func TestPurgeSkipsCacheWhenDeleteLostRace(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour
	warnBefore := now.Add(-ttl * 3 / 4)
	warnedAt := now.Add(-ttl / 4)
	user := domain.User{
		TelegramID:         37,
		Plan:               domain.PlanFree,
		LastActivityAt:     now.Add(-ttl),
		InactivityWarnedAt: &warnedAt,
	}

	users := mocks.NewMockUsers(t)
	cache := mocks.NewMockCache(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, warnBefore).Return([]domain.User{user}, nil)
	users.EXPECT().DeleteInactive(ctx, user.TelegramID, now.Add(-ttl/4)).Return(false, nil)

	job := New(users, cache, mocks.NewMockNotifier(t), clock, ttl)
	require.NoError(t, job.Purge(ctx))
	require.True(t, cache.AssertNotCalled(t, "Delete"))
}

func TestPurgeListError(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour

	users := mocks.NewMockUsers(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, now.Add(-ttl*3/4)).Return(nil, errors.New("db down"))

	job := New(users, mocks.NewMockCache(t), mocks.NewMockNotifier(t), clock, ttl)
	err := job.Purge(ctx)
	require.Error(t, err)
}

func TestStartStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour

	users := mocks.NewMockUsers(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, now.Add(-ttl*3/4)).Return(nil, nil).Run(func(context.Context, time.Time) {
		cancel()
	})

	job := New(users, mocks.NewMockCache(t), mocks.NewMockNotifier(t), clock, ttl)
	job.Start(ctx, 168*time.Hour)
}

func TestWarnRewarnsWhenActivityAfterPreviousWarning(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, time.December, 24, 12, 0, 0, 0, time.UTC)
	ttl := 720 * time.Hour
	warnBefore := now.Add(-ttl * 3 / 4)
	oldWarn := warnBefore.Add(-48 * time.Hour)
	user := domain.User{
		TelegramID:         38,
		Plan:               domain.PlanFree,
		Locale:             domain.LocaleUK,
		LastActivityAt:     warnBefore.Add(-time.Hour),
		InactivityWarnedAt: &oldWarn,
	}

	users := mocks.NewMockUsers(t)
	notify := mocks.NewMockNotifier(t)
	clock := mocks.NewMockClock(t)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().ListDue(ctx, warnBefore).Return([]domain.User{user}, nil)
	notify.EXPECT().Notify(ctx, user.TelegramID, text.For(domain.LocaleUK).InactivityWarning).Return(nil)
	users.EXPECT().MarkWarned(ctx, user.TelegramID, now).Return(nil)

	job := New(users, mocks.NewMockCache(t), notify, clock, ttl)
	require.NoError(t, job.Purge(ctx))
}
