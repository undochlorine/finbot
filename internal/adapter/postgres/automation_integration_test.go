//go:build integration

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"finbot/internal/adapter/clock"
	"finbot/internal/domain"
	"finbot/internal/service"
	"finbot/internal/service/mocks"
)

func TestAutomationUniqueNamePerUser(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	autos := NewAutomationRepository(db)
	upsertTestUser(t, users, 1, now)
	upsertTestUser(t, users, 2, now)
	bank := createBank(t, banks, 1, "Holiday", 0, true, now)
	other := createBank(t, banks, 2, "Holiday", 0, true, now)

	if _, err := autos.Create(ctx, 1, sampleAutomation(1, "Salary", bank.ID, now)); err != nil {
		t.Fatalf("create: %v", err)
	}
	_, err := autos.Create(ctx, 1, sampleAutomation(1, "salary", bank.ID, now))
	if !errors.Is(err, domain.ErrAutomationNameTaken) {
		t.Fatalf("duplicate: %v", err)
	}
	if _, err := autos.Create(ctx, 2, sampleAutomation(2, "Salary", other.ID, now)); err != nil {
		t.Fatalf("other user: %v", err)
	}
}

func TestAutomationCascadeFromUserAndAutomation(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	autos := NewAutomationRepository(db)
	upsertTestUser(t, users, 1, now)
	bank := createBank(t, banks, 1, "Holiday", 0, true, now)

	created, err := autos.Create(ctx, 1, sampleAutomation(1, "Salary", bank.ID, now))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := autos.Delete(ctx, 1, created.ID); err != nil {
		t.Fatalf("delete automation: %v", err)
	}
	if n := countSQL(t, db, `SELECT COUNT(*) FROM automation_steps`); n != 0 {
		t.Fatalf("steps after automation delete = %d", n)
	}

	if _, err = autos.Create(ctx, 1, sampleAutomation(1, "Salary", bank.ID, now)); err != nil {
		t.Fatalf("recreate: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM users WHERE telegram_id = $1`, 1); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if n := countSQL(t, db, `SELECT COUNT(*) FROM automations`); n != 0 {
		t.Fatalf("automations after user delete = %d", n)
	}
	if n := countSQL(t, db, `SELECT COUNT(*) FROM automation_steps`); n != 0 {
		t.Fatalf("steps after user delete = %d", n)
	}
}

func TestDeletedBankLeavesAutomationStep(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	autos := NewAutomationRepository(db)
	upsertTestUser(t, users, 1, now)
	bank := createBank(t, banks, 1, "Holiday", 100, true, now)

	created, err := autos.Create(ctx, 1, sampleAutomation(1, "Salary", bank.ID, now))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := banks.Delete(ctx, 1, bank.ID); err != nil {
		t.Fatalf("delete bank: %v", err)
	}
	got, err := autos.Get(ctx, 1, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.Steps) != 1 || got.Steps[0].BankID != bank.ID {
		t.Fatalf("steps %+v", got.Steps)
	}
}

func TestAutomationListAndStepOrder(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	autos := NewAutomationRepository(db)
	upsertTestUser(t, users, 1, now)
	upsertTestUser(t, users, 2, now)
	bank := createBank(t, banks, 1, "Holiday", 0, true, now)
	other := createBank(t, banks, 2, "Gifts", 0, true, now)

	zeta := sampleAutomation(1, "zeta", bank.ID, now)
	alpha := sampleAutomation(1, "Alpha", bank.ID, now)
	alpha.Steps = []domain.AutomationStep{
		{Position: 2, Kind: domain.AutomationKindSpend, BankID: bank.ID, Currency: domain.CurrencyUSD, AmountCents: 50},
		{Position: 1, Kind: domain.AutomationKindAdd, BankID: bank.ID, Currency: domain.CurrencyUSD, AmountCents: 100},
	}
	if _, err := autos.Create(ctx, 1, zeta); err != nil {
		t.Fatalf("zeta: %v", err)
	}
	created, err := autos.Create(ctx, 1, alpha)
	if err != nil {
		t.Fatalf("alpha: %v", err)
	}
	if _, err := autos.Create(ctx, 2, sampleAutomation(2, "Other", other.ID, now)); err != nil {
		t.Fatalf("other: %v", err)
	}

	list, err := autos.List(ctx, 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 2 || list[0].Name != "Alpha" || list[1].Name != "zeta" {
		t.Fatalf("list %+v", list)
	}

	got, err := autos.Get(ctx, 1, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got.Steps) != 2 || got.Steps[0].Position != 1 || got.Steps[1].Position != 2 {
		t.Fatalf("steps %+v", got.Steps)
	}
	if got.Steps[0].Kind != domain.AutomationKindAdd || got.Steps[1].Kind != domain.AutomationKindSpend {
		t.Fatalf("step kinds %+v", got.Steps)
	}

	_, err = autos.Get(ctx, 2, created.ID)
	if !errors.Is(err, domain.ErrAutomationNotFound) {
		t.Fatalf("leak: %v", err)
	}
}

func TestAutomationMutationsLeaveMoneyUnchanged(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, domain.CurrencyUSD)
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	bank, err := svc.CreateBank(ctx, 1, "Holiday", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("bank: %v", err)
	}
	if _, err := svc.Add(ctx, 1, bank.ID, domain.CurrencyUSD, 25000); err != nil {
		t.Fatalf("add: %v", err)
	}

	beforeBalances := snapshotBalances(t, db)
	beforeOps := countSQL(t, db, `SELECT COUNT(*) FROM operations`)

	created, err := svc.CreateAutomation(ctx, 1, "Salary", []domain.AutomationStep{{
		Kind: domain.AutomationKindAdd, BankID: bank.ID, Currency: domain.CurrencyUSD, AmountCents: 25000,
	}})
	if err != nil {
		t.Fatalf("create automation: %v", err)
	}
	if _, err := svc.ResetAutomation(ctx, 1, created.ID, []domain.AutomationStep{{
		Kind: domain.AutomationKindSpend, BankID: bank.ID, Currency: domain.CurrencyUSD, AmountCents: 100,
	}}); err != nil {
		t.Fatalf("reset: %v", err)
	}
	got, err := svc.GetAutomation(ctx, 1, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "Salary" || len(got.Steps) != 1 || got.Steps[0].Kind != domain.AutomationKindSpend {
		t.Fatalf("after reset %+v", got)
	}
	if err := svc.DeleteAutomation(ctx, 1, created.ID); err != nil {
		t.Fatalf("delete automation: %v", err)
	}

	if snapshotBalances(t, db) != beforeBalances {
		t.Fatalf("balances changed")
	}
	if countSQL(t, db, `SELECT COUNT(*) FROM operations`) != beforeOps {
		t.Fatalf("operations changed")
	}
}

func TestRunAutomationWritesBalancesAndOperations(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, domain.CurrencyUSD)
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	holiday, err := svc.CreateBank(ctx, 1, "Holiday", true, domain.CurrencyUSDT)
	if err != nil {
		t.Fatalf("holiday: %v", err)
	}
	live, err := svc.CreateBank(ctx, 1, "Live", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("live: %v", err)
	}
	if _, err := svc.Add(ctx, 1, live.ID, domain.CurrencyUSD, 5000); err != nil {
		t.Fatalf("seed live: %v", err)
	}

	created, err := svc.CreateAutomation(ctx, 1, "Salary", []domain.AutomationStep{
		{Kind: domain.AutomationKindAdd, BankID: holiday.ID, Currency: domain.CurrencyUSD, AmountCents: 25000},
		{Kind: domain.AutomationKindSpend, BankID: live.ID, Currency: domain.CurrencyUSD, AmountCents: 2000},
	})
	if err != nil {
		t.Fatalf("create automation: %v", err)
	}

	beforeOps := countSQL(t, db, `SELECT COUNT(*) FROM operations`)
	if _, _, err := svc.Run(ctx, 1, created.ID); err != nil {
		t.Fatalf("run: %v", err)
	}

	gotHoliday, err := svc.Get(ctx, 1, holiday.ID)
	if err != nil {
		t.Fatalf("get holiday: %v", err)
	}
	usd, ok := gotHoliday.Amount(domain.CurrencyUSD)
	if !ok || usd != 25000 {
		t.Fatalf("holiday usd %+v", gotHoliday.Balances)
	}
	usdt, ok := gotHoliday.Amount(domain.CurrencyUSDT)
	if !ok || usdt != 0 {
		t.Fatalf("holiday usdt %+v", gotHoliday.Balances)
	}
	gotLive, err := svc.Get(ctx, 1, live.ID)
	if err != nil {
		t.Fatalf("get live: %v", err)
	}
	liveUSD, ok := gotLive.Amount(domain.CurrencyUSD)
	if !ok || liveUSD != 3000 {
		t.Fatalf("live %+v", gotLive.Balances)
	}
	if countSQL(t, db, `SELECT COUNT(*) FROM operations`) != beforeOps+2 {
		t.Fatalf("operations after run")
	}

	var last string
	if err := db.QueryRowContext(ctx, `SELECT last_currency FROM users WHERE telegram_id = $1`, 1).Scan(&last); err != nil {
		t.Fatalf("last_currency: %v", err)
	}
	if last != domain.CurrencyUSD {
		t.Fatalf("last_currency %q, want USD", last)
	}
}

func TestRunAutomationFailedSpendLeavesMoneyUnchanged(t *testing.T) {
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
		t.Fatalf("seed: %v", err)
	}
	live, err := svc.CreateBank(ctx, 1, "Live", true, domain.CurrencyUSDT)
	if err != nil {
		t.Fatalf("live: %v", err)
	}

	created, err := svc.CreateAutomation(ctx, 1, "Salary", []domain.AutomationStep{
		{Kind: domain.AutomationKindAdd, BankID: holiday.ID, Currency: domain.CurrencyUSD, AmountCents: 25000},
		{Kind: domain.AutomationKindSpend, BankID: live.ID, Currency: domain.CurrencyUSD, AmountCents: 2000},
	})
	if err != nil {
		t.Fatalf("create automation: %v", err)
	}

	beforeBalances := snapshotBalances(t, db)
	beforeOps := countSQL(t, db, `SELECT COUNT(*) FROM operations`)
	_, _, err = svc.Run(ctx, 1, created.ID)
	if !errors.Is(err, domain.ErrCurrencyNotInBank) {
		t.Fatalf("run: %v", err)
	}
	if snapshotBalances(t, db) != beforeBalances {
		t.Fatalf("balances changed")
	}
	if countSQL(t, db, `SELECT COUNT(*) FROM operations`) != beforeOps {
		t.Fatalf("operations changed")
	}
}

func TestRunAutomationFillStoresShortfallAndAddOperation(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, domain.CurrencyUSD)
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	bank, err := svc.CreateBank(ctx, 1, "Unplanned", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("bank: %v", err)
	}
	if _, err := svc.Add(ctx, 1, bank.ID, domain.CurrencyUSD, 20000); err != nil {
		t.Fatalf("seed: %v", err)
	}
	created, err := svc.CreateAutomation(ctx, 1, "Salary", []domain.AutomationStep{{
		Kind: domain.AutomationKindFill, BankID: bank.ID, Currency: domain.CurrencyUSD, AmountCents: 50000,
	}})
	if err != nil {
		t.Fatalf("create automation: %v", err)
	}

	beforeOps := countSQL(t, db, `SELECT COUNT(*) FROM operations`)
	if _, _, err := svc.Run(ctx, 1, created.ID); err != nil {
		t.Fatalf("run: %v", err)
	}

	got, err := svc.Get(ctx, 1, bank.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	usd, ok := got.Amount(domain.CurrencyUSD)
	if !ok || usd != 50000 {
		t.Fatalf("usd %+v", got.Balances)
	}
	if countSQL(t, db, `SELECT COUNT(*) FROM operations`) != beforeOps+1 {
		t.Fatalf("operations after fill")
	}
	assertOp(t, db, "add", 30000, 50000, true, bank.ID, true, domain.CurrencyUSD, "Unplanned")
}

func TestRunAutomationFillNoopLeavesBalances(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, domain.CurrencyUSD)
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	bank, err := svc.CreateBank(ctx, 1, "Unplanned", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("bank: %v", err)
	}
	if _, err := svc.Add(ctx, 1, bank.ID, domain.CurrencyUSD, 50000); err != nil {
		t.Fatalf("seed: %v", err)
	}
	created, err := svc.CreateAutomation(ctx, 1, "Salary", []domain.AutomationStep{{
		Kind: domain.AutomationKindFill, BankID: bank.ID, Currency: domain.CurrencyUSD, AmountCents: 50000,
	}})
	if err != nil {
		t.Fatalf("create automation: %v", err)
	}

	beforeBalances := snapshotBalances(t, db)
	beforeOps := countSQL(t, db, `SELECT COUNT(*) FROM operations`)
	if _, _, err := svc.Run(ctx, 1, created.ID); err != nil {
		t.Fatalf("run: %v", err)
	}
	if snapshotBalances(t, db) != beforeBalances {
		t.Fatalf("balances changed")
	}
	if countSQL(t, db, `SELECT COUNT(*) FROM operations`) != beforeOps {
		t.Fatalf("operations changed")
	}
}

func TestRunAutomationFillConvertsForeignBalances(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	rates := mocks.NewMockRateProvider(t)
	rates.EXPECT().Quote(mock.Anything, domain.CurrencyUSDT, domain.CurrencyUSD).Return(domain.RateQuote{
		From: domain.CurrencyUSDT, To: domain.CurrencyUSD, DestPerSource: big.NewRat(1, 1),
	}, nil)
	rates.EXPECT().Quote(mock.Anything, domain.CurrencyEUR, domain.CurrencyUSD).Return(domain.RateQuote{
		From: domain.CurrencyEUR, To: domain.CurrencyUSD, DestPerSource: big.NewRat(1, 1),
	}, nil)
	svc := testServiceRates(db, rates)
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	bank, err := svc.CreateBank(ctx, 1, "Unplanned", true, domain.CurrencyUSDT)
	if err != nil {
		t.Fatalf("bank: %v", err)
	}
	if _, err := svc.Add(ctx, 1, bank.ID, domain.CurrencyEUR, 46300); err != nil {
		t.Fatalf("seed eur: %v", err)
	}
	created, err := svc.CreateAutomation(ctx, 1, "Salary", []domain.AutomationStep{{
		Kind: domain.AutomationKindFill, BankID: bank.ID, Currency: domain.CurrencyUSD, AmountCents: 50000,
	}})
	if err != nil {
		t.Fatalf("create automation: %v", err)
	}

	if _, _, err := svc.Run(ctx, 1, created.ID); err != nil {
		t.Fatalf("run: %v", err)
	}
	got, err := svc.Get(ctx, 1, bank.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	usd, ok := got.Amount(domain.CurrencyUSD)
	if !ok || usd != 3700 {
		t.Fatalf("usd %+v", got.Balances)
	}
	eur, ok := got.Amount(domain.CurrencyEUR)
	if !ok || eur != 46300 {
		t.Fatalf("eur %+v", got.Balances)
	}
	usdt, ok := got.Amount(domain.CurrencyUSDT)
	if !ok || usdt != 0 {
		t.Fatalf("usdt %+v", got.Balances)
	}
}

func testServiceRates(db *sql.DB, rates service.RateProvider) *service.Service {
	return service.New(
		NewBankRepository(db),
		NewAutomationRepository(db),
		NewUserRepository(db),
		NewOperationRepository(db),
		NewTransactor(db),
		clock.New(),
		service.Config{
			Trial:   service.TrialConfig{Duration: time.Hour.String()},
			Default: service.DefaultConfig{Currency: domain.CurrencyUSD},
		},
		rates,
	)
}

func TestOpenRecordsAutomationsMigration(t *testing.T) {
	db := mustOpen(t)
	var n int
	err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM schema_migrations WHERE version = $1`, "008_automations",
	).Scan(&n)
	if err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatalf("schema_migrations 008_automations rows = %d, want 1", n)
	}
}

func sampleAutomation(user domain.UserID, name string, bankID int64, now time.Time) domain.Automation {
	return domain.Automation{
		UserID: user,
		Name:   name,
		Steps: []domain.AutomationStep{{
			Position: 1, Kind: domain.AutomationKindAdd, BankID: bankID,
			Currency: domain.CurrencyUSD, AmountCents: 100,
		}},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func countSQL(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	return n
}

func snapshotBalances(t *testing.T, db *sql.DB) string {
	t.Helper()
	var dump string
	if err := db.QueryRowContext(context.Background(), `
		SELECT COALESCE(string_agg(bank_id::text || ':' || currency || ':' || balance_cents::text, ','
			ORDER BY bank_id, currency), '')
		FROM bank_balances`).Scan(&dump); err != nil {
		t.Fatalf("dump: %v", err)
	}
	return dump
}
