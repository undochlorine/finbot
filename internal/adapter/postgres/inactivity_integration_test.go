//go:build integration

package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"finbot/internal/domain"
)

func TestListDueMarkWarnedAndDeleteInactive(t *testing.T) {
	db := mustOpenReset(t)
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	active := testUser(1, now)
	if _, err := users.Upsert(ctx, active); err != nil {
		t.Fatalf("active: %v", err)
	}

	due := testUser(2, now.Add(-20*24*time.Hour))
	if _, err := users.Upsert(ctx, due); err != nil {
		t.Fatalf("due: %v", err)
	}
	createBank(t, banks, 2, "Holiday", 100, true, now)

	paid := testUser(3, now.Add(-40*24*time.Hour))
	paid.Plan = domain.PlanPaid
	if _, err := users.Upsert(ctx, paid); err != nil {
		t.Fatalf("paid: %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE users SET plan = $1 WHERE telegram_id = $2`, domain.PlanPaid, 3); err != nil {
		t.Fatalf("set paid: %v", err)
	}

	got, err := users.ListDue(ctx, now.Add(-15*24*time.Hour))
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 2 || got[0].TelegramID != 2 || got[1].TelegramID != 3 {
		t.Fatalf("due %+v", got)
	}

	warnedAt := now.Add(-8 * 24 * time.Hour)
	if err := users.MarkWarned(ctx, 2, warnedAt); err != nil {
		t.Fatalf("mark: %v", err)
	}
	stored, err := users.Get(ctx, 2)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if stored.InactivityWarnedAt == nil || !stored.InactivityWarnedAt.Equal(warnedAt) {
		t.Fatalf("warned_at %+v", stored.InactivityWarnedAt)
	}

	deleted, err := users.DeleteInactive(ctx, 2, now.Add(-7*24*time.Hour))
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if !deleted {
		t.Fatal("expected delete")
	}
	if _, err := users.Get(ctx, 2); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("user remains: %v", err)
	}
	if n := countSQL(t, db, `SELECT COUNT(*) FROM banks WHERE user_id = $1`, 2); n != 0 {
		t.Fatalf("banks remain %d", n)
	}

	if err := users.MarkWarned(ctx, 3, warnedAt); err != nil {
		t.Fatalf("mark paid: %v", err)
	}
	deleted, err = users.DeleteInactive(ctx, 3, now.Add(-7*24*time.Hour))
	if err != nil {
		t.Fatalf("delete paid: %v", err)
	}
	if deleted {
		t.Fatal("paid user deleted")
	}
	if _, err := users.Get(ctx, 3); err != nil {
		t.Fatalf("paid missing: %v", err)
	}
}

func TestTouchActivityClearsInactivityWarning(t *testing.T) {
	db := mustOpenReset(t)
	users := NewUserRepository(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := users.Upsert(ctx, testUser(1, now.Add(-20*24*time.Hour))); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if err := users.MarkWarned(ctx, 1, now.Add(-2*24*time.Hour)); err != nil {
		t.Fatalf("mark: %v", err)
	}
	if err := users.TouchActivity(ctx, 1, now); err != nil {
		t.Fatalf("touch: %v", err)
	}
	got, err := users.Get(ctx, 1)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.InactivityWarnedAt != nil {
		t.Fatalf("warning remains %+v", got.InactivityWarnedAt)
	}
}
