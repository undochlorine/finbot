//go:build integration

package postgres

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"finbot/internal/domain"
)

func TestMigration004CopiesBalance(t *testing.T) {
	db := mustOpen(t)
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatalf("conn: %v", err)
	}
	t.Cleanup(func() {
		if _, err := conn.ExecContext(ctx, `SET search_path TO public`); err != nil {
			t.Errorf("reset search_path: %v", err)
		}
		if _, err := conn.ExecContext(ctx, `DROP SCHEMA IF EXISTS mig004 CASCADE`); err != nil {
			t.Errorf("drop schema: %v", err)
		}
		if err := conn.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})
	if _, err := conn.ExecContext(ctx, `DROP SCHEMA IF EXISTS mig004 CASCADE`); err != nil {
		t.Fatalf("drop: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `CREATE SCHEMA mig004`); err != nil {
		t.Fatalf("schema: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `SET search_path TO mig004`); err != nil {
		t.Fatalf("search_path: %v", err)
	}
	for _, version := range []string{"001_init", "002_currency_usd", "003_operation_currency"} {
		applyEmbedded(t, ctx, conn, version)
	}

	now := time.Now().UTC()
	if _, err := conn.ExecContext(ctx, `
		INSERT INTO users (telegram_id, last_activity_at, trial_ends_at, created_at, updated_at)
		VALUES (1, $1, $1, $1, $1)`, now); err != nil {
		t.Fatalf("user: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `
		INSERT INTO banks (
			id, user_id, name, name_normalized, balance_cents, include_in_total, currency, created_at, updated_at
		) VALUES (1, 1, 'Travelling', 'travelling', 24000, TRUE, 'USD', $1, $1)`, now); err != nil {
		t.Fatalf("bank: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `
		INSERT INTO operations (user_id, bank_id, type, amount_cents, balance_after_cents, meta, created_at)
		VALUES
			(1, 1, 'add', 24000, 24000, 'Travelling', $1),
			(1, 1, 'rename', 0, 24000, 'A -> B', $1),
			(1, NULL, 'add', 100, 100, 'Gone', $1)`, now); err != nil {
		t.Fatalf("operations: %v", err)
	}

	applyEmbedded(t, ctx, conn, "004_bank_balances")

	var code string
	var cents int64
	if err := conn.QueryRowContext(ctx, `
		SELECT currency, balance_cents FROM bank_balances WHERE bank_id = 1`).Scan(&code, &cents); err != nil {
		t.Fatalf("copied balance: %v", err)
	}
	if code != domain.CurrencyUSD || cents != 24000 {
		t.Fatalf("copied %s %d", code, cents)
	}

	var columns int
	if err := conn.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_schema = 'mig004' AND table_name = 'banks'
		  AND column_name IN ('balance_cents', 'currency')`).Scan(&columns); err != nil {
		t.Fatalf("columns: %v", err)
	}
	if columns != 0 {
		t.Fatalf("old bank columns remain: %d", columns)
	}

	rows, err := conn.QueryContext(ctx, `
		SELECT type, currency FROM operations ORDER BY id`)
	if err != nil {
		t.Fatalf("ops: %v", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			t.Errorf("close rows: %v", err)
		}
	}()
	want := []struct {
		typ  string
		code sql.NullString
	}{
		{typ: "add", code: sql.NullString{String: domain.CurrencyUSD, Valid: true}},
		{typ: "rename", code: sql.NullString{}},
		{typ: "add", code: sql.NullString{}},
	}
	for i, row := range want {
		if !rows.Next() {
			t.Fatalf("missing operation %d", i)
		}
		var (
			typ  string
			code sql.NullString
		)
		if err := rows.Scan(&typ, &code); err != nil {
			t.Fatalf("scan op: %v", err)
		}
		if typ != row.typ || code != row.code {
			t.Fatalf("op %d got %s %v, want %s %v", i, typ, code, row.typ, row.code)
		}
	}
	if rows.Next() {
		t.Fatal("extra operation")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("ops: %v", err)
	}
}

func TestSecondCurrencyAndIncludedTotals(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, domain.CurrencyUSD)
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	holiday, err := svc.CreateBank(ctx, 1, "Holiday", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("holiday: %v", err)
	}
	if _, err := svc.Add(ctx, 1, holiday.ID, domain.CurrencyUSD, 10000); err != nil {
		t.Fatalf("add usd: %v", err)
	}
	if _, err := svc.Add(ctx, 1, holiday.ID, "PLN", 5000); err != nil {
		t.Fatalf("add pln: %v", err)
	}
	if _, err := svc.Spend(ctx, 1, holiday.ID, "EUR", 100); err == nil {
		t.Fatal("spend of missing currency wrote")
	}
	gifts, err := svc.CreateBank(ctx, 1, "Gifts", false, domain.CurrencyEUR)
	if err != nil {
		t.Fatalf("gifts: %v", err)
	}
	if _, err := svc.Add(ctx, 1, gifts.ID, domain.CurrencyEUR, 100); err != nil {
		t.Fatalf("add eur: %v", err)
	}
	cash, err := svc.CreateBank(ctx, 1, "Cash", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("cash: %v", err)
	}
	if _, err := svc.Add(ctx, 1, cash.ID, domain.CurrencyUSD, 2500); err != nil {
		t.Fatalf("add cash: %v", err)
	}

	var rows int
	if err := db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM bank_balances WHERE bank_id = $1`, holiday.ID).Scan(&rows); err != nil {
		t.Fatalf("count: %v", err)
	}
	if rows != 2 {
		t.Fatalf("holiday balances %d, want 2", rows)
	}

	totals, err := svc.Total(ctx, 1)
	if err != nil {
		t.Fatalf("total: %v", err)
	}
	sums := map[string]domain.Money{}
	for _, row := range totals {
		sums[row.Currency] = row.Amount
	}
	if sums[domain.CurrencyUSD] != 12500 || sums["PLN"] != 5000 {
		t.Fatalf("totals %+v", totals)
	}
	if _, ok := sums[domain.CurrencyEUR]; ok {
		t.Fatalf("excluded currency in %+v", totals)
	}
}

func applyEmbedded(t *testing.T, ctx context.Context, conn *sql.Conn, version string) {
	t.Helper()
	body, err := migrationsFS.ReadFile("migrations/" + version + ".sql")
	if err != nil {
		t.Fatalf("read %s: %v", version, err)
	}
	for _, stmt := range splitStatements(string(body)) {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", version, err)
		}
	}
}
