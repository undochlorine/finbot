//go:build integration

package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"finbot/internal/domain"
)

func TestUserRepositoryUpsertAndGet(t *testing.T) {
	db := mustOpenReset(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	trial := now.Add(24 * time.Hour)
	pct := 50

	created, err := users.Upsert(ctx, domain.User{
		TelegramID:      7,
		Username:        "alice",
		LastActivityAt:  now,
		Plan:            domain.PlanTrial,
		TrialEndsAt:     trial,
		DiscountPercent: &pct,
		Locale:          domain.LocaleEN,
		CreatedAt:       now,
		UpdatedAt:       now,
	})
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if created.TelegramID != 7 || created.Username != "alice" || created.Plan != domain.PlanTrial {
		t.Fatalf("created %+v", created)
	}
	if created.Locale != domain.LocaleEN {
		t.Fatalf("locale %q", created.Locale)
	}
	if created.ReferredBy != nil {
		t.Fatalf("referred_by %+v", created.ReferredBy)
	}
	if created.DiscountPercent == nil || *created.DiscountPercent != pct {
		t.Fatalf("discount %+v", created.DiscountPercent)
	}

	later := now.Add(time.Hour)
	newPct := 100
	updated, err := users.Upsert(ctx, domain.User{
		TelegramID:      7,
		Username:        "alice2",
		LastActivityAt:  later,
		Plan:            domain.PlanFree,
		TrialEndsAt:     later.Add(48 * time.Hour),
		DiscountPercent: &newPct,
		Locale:          "fr",
		CreatedAt:       later,
		UpdatedAt:       later,
	})
	if err != nil {
		t.Fatalf("upsert again: %v", err)
	}
	if updated.Username != "alice2" {
		t.Fatalf("username %q", updated.Username)
	}
	if !updated.LastActivityAt.Equal(later) {
		t.Fatalf("activity %v", updated.LastActivityAt)
	}
	if !updated.TrialEndsAt.Equal(trial) {
		t.Fatalf("trial rewritten: %v", updated.TrialEndsAt)
	}
	if updated.Plan != domain.PlanTrial {
		t.Fatalf("plan rewritten: %q", updated.Plan)
	}
	if updated.DiscountPercent == nil || *updated.DiscountPercent != pct {
		t.Fatalf("discount rewritten: %+v", updated.DiscountPercent)
	}
	if updated.Locale != domain.LocaleEN {
		t.Fatalf("locale rewritten: %q", updated.Locale)
	}
	if updated.ReferredBy != nil {
		t.Fatalf("referred_by rewritten: %+v", updated.ReferredBy)
	}
}

func TestUserRepositoryGetNotFound(t *testing.T) {
	db := mustOpenReset(t)
	_, err := NewUserRepository(db).Get(context.Background(), 99)
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("got %v, want ErrUserNotFound", err)
	}
}

func TestUserRepositoryTouchActivity(t *testing.T) {
	db := mustOpenReset(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := users.Upsert(ctx, testUser(1, now)); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	at := now.Add(2 * time.Hour)
	if err := users.TouchActivity(ctx, 1, at); err != nil {
		t.Fatalf("touch: %v", err)
	}
	got, err := users.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.LastActivityAt.Equal(at) {
		t.Fatalf("activity %v, want %v", got.LastActivityAt, at)
	}

	err = users.TouchActivity(ctx, 99, at)
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("got %v, want ErrUserNotFound", err)
	}
}

func TestUserRepositorySetReferredByIfEmpty(t *testing.T) {
	db := mustOpenReset(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := users.Upsert(ctx, testUser(1, now)); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	if err := users.SetReferredByIfEmpty(ctx, 1, 1); err != nil {
		t.Fatalf("self: %v", err)
	}
	got, err := users.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ReferredBy != nil {
		t.Fatalf("self wrote %+v", got.ReferredBy)
	}

	if err := users.SetReferredByIfEmpty(ctx, 1, 99); err != nil {
		t.Fatalf("first: %v", err)
	}
	got, err = users.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get after first: %v", err)
	}
	if got.ReferredBy == nil || *got.ReferredBy != 99 {
		t.Fatalf("referred_by %+v", got.ReferredBy)
	}

	if err := users.SetReferredByIfEmpty(ctx, 1, 100); err != nil {
		t.Fatalf("second: %v", err)
	}
	got, err = users.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get after second: %v", err)
	}
	if got.ReferredBy == nil || *got.ReferredBy != 99 {
		t.Fatalf("overwrote %+v", got.ReferredBy)
	}

	err = users.SetReferredByIfEmpty(ctx, 2, 99)
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("missing user: %v", err)
	}
}

func TestUserRepositorySetLastCurrency(t *testing.T) {
	db := mustOpenReset(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := users.Upsert(ctx, testUser(1, now)); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	at := now.Add(time.Hour)
	if err := users.SetLastCurrency(ctx, 1, "UAH", at); err != nil {
		t.Fatalf("set last: %v", err)
	}
	got, err := users.LastCurrency(ctx, 1)
	if err != nil {
		t.Fatalf("last: %v", err)
	}
	if got != "UAH" {
		t.Fatalf("last_currency %q", got)
	}
	user, err := users.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if user.LastCurrency != "UAH" || !user.UpdatedAt.Equal(at) {
		t.Fatalf("user %+v", user)
	}

	rewritten, err := users.Upsert(ctx, testUser(1, at.Add(time.Hour)))
	if err != nil {
		t.Fatalf("upsert again: %v", err)
	}
	if rewritten.LastCurrency != "UAH" {
		t.Fatalf("upsert rewrote last_currency %q", rewritten.LastCurrency)
	}

	err = users.SetLastCurrency(ctx, 99, "EUR", at)
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("missing user: %v", err)
	}
}

func TestUserRepositorySetLocale(t *testing.T) {
	db := mustOpenReset(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := users.Upsert(ctx, testUser(1, now)); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	at := now.Add(time.Hour)
	if err := users.SetLocale(ctx, 1, domain.LocaleRU, at); err != nil {
		t.Fatalf("set locale: %v", err)
	}
	got, err := users.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Locale != domain.LocaleRU {
		t.Fatalf("locale %q", got.Locale)
	}
	if !got.UpdatedAt.Equal(at) {
		t.Fatalf("updated_at %v, want %v", got.UpdatedAt, at)
	}

	later := at.Add(time.Hour)
	rewritten, err := users.Upsert(ctx, domain.User{
		TelegramID:     1,
		Username:       "u",
		LastActivityAt: later,
		Plan:           domain.PlanFree,
		TrialEndsAt:    later,
		Locale:         domain.LocaleEN,
		CreatedAt:      later,
		UpdatedAt:      later,
	})
	if err != nil {
		t.Fatalf("upsert again: %v", err)
	}
	if rewritten.Locale != domain.LocaleRU {
		t.Fatalf("locale rewritten: %q", rewritten.Locale)
	}

	err = users.SetLocale(ctx, 99, domain.LocaleUK, at)
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("got %v, want ErrUserNotFound", err)
	}
}

func TestReleaseRecipientsAndClaim(t *testing.T) {
	db := mustOpenReset(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := db.ExecContext(ctx, `TRUNCATE release_broadcast`); err != nil {
		t.Fatalf("truncate broadcast: %v", err)
	}
	if _, err := users.Upsert(ctx, testUser(1, now)); err != nil {
		t.Fatalf("user 1: %v", err)
	}
	second := testUser(2, now)
	second.Locale = domain.LocaleRU
	if _, err := users.Upsert(ctx, second); err != nil {
		t.Fatalf("user 2: %v", err)
	}

	got, err := users.ReleaseRecipients(ctx)
	if err != nil {
		t.Fatalf("recipients: %v", err)
	}
	if len(got) != 2 || got[0].ID != 1 || got[1].ID != 2 || got[1].Locale != domain.LocaleRU {
		t.Fatalf("recipients %+v", got)
	}
	claimed, err := users.ClaimRelease(ctx, "abc", now)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if !claimed {
		t.Fatal("first claim")
	}
	claimed, err = users.ClaimRelease(ctx, "abc", now)
	if err != nil {
		t.Fatalf("claim again: %v", err)
	}
	if claimed {
		t.Fatal("same text claimed twice")
	}
	got, err = users.ReleaseRecipients(ctx)
	if err != nil {
		t.Fatalf("recipients after claim: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("recipients after claim %+v", got)
	}
	claimed, err = users.ClaimRelease(ctx, "def", now)
	if err != nil {
		t.Fatalf("claim new: %v", err)
	}
	if !claimed {
		t.Fatal("new text")
	}
}
