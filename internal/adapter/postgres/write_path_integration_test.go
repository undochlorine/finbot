//go:build integration

package postgres

import (
	"context"
	"database/sql"
	"errors"
	"math/big"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"finbot/internal/adapter/clock"
	"finbot/internal/domain"
	"finbot/internal/service"
	"finbot/internal/service/mocks"
)

func TestCreateBankStoresChosenCurrency(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, "EUR")
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	bank, err := svc.CreateBank(ctx, 1, "Holiday", true, "uah")
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	amount, ok := bank.Amount("UAH")
	if !ok || amount != 0 {
		t.Fatalf("stored %+v", bank)
	}
	got, err := NewBankRepository(db).GetByID(ctx, 1, bank.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	amount, ok = got.Amount("UAH")
	if !ok || amount != 0 {
		t.Fatalf("stored %+v", got)
	}
	user, err := NewUserRepository(db).Get(ctx, 1)
	if err != nil {
		t.Fatalf("user: %v", err)
	}
	if user.LastCurrency != "UAH" {
		t.Fatalf("last_currency %q, want UAH", user.LastCurrency)
	}
}

func TestCreateEmptyCurrencyDefaultsUSD(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	now := timeNowTruncated()
	if _, err := NewUserRepository(db).Upsert(ctx, testUser(1, now)); err != nil {
		t.Fatalf("user: %v", err)
	}
	got, err := NewBankRepository(db).Create(ctx, 1, domain.Bank{
		Name:      "Live",
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(got.Balances) != 0 {
		t.Fatalf("create stored balances %+v", got.Balances)
	}
}

func TestAddSpendSetAndDeleteWriteOperations(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, "USD")
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	bank, err := svc.CreateBank(ctx, 1, "Live", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Add(ctx, 1, bank.ID, domain.CurrencyUSD, 2500); err != nil {
		t.Fatalf("add: %v", err)
	}
	assertOp(t, db, "add", 2500, 2500, true, bank.ID, true, domain.CurrencyUSD, "Live")

	if _, err := svc.Spend(ctx, 1, bank.ID, domain.CurrencyUSD, 500); err != nil {
		t.Fatalf("spend: %v", err)
	}
	assertOp(t, db, "spend", 500, 2000, true, bank.ID, true, domain.CurrencyUSD, "Live")

	if _, err := svc.Set(ctx, 1, bank.ID, domain.CurrencyUSD, 1000); err != nil {
		t.Fatalf("set: %v", err)
	}
	assertOp(t, db, "set", 1000, 1000, true, bank.ID, true, domain.CurrencyUSD, "Live")

	if err := svc.Delete(ctx, 1, bank.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}

	var (
		typ      string
		amount   int64
		after    sql.NullInt64
		bankID   sql.NullInt64
		meta     sql.NullString
		currency sql.NullString
	)
	if err := db.QueryRowContext(ctx, `
		SELECT type, amount_cents, balance_after_cents, bank_id, meta, currency
		FROM operations WHERE type = 'delete'`).Scan(&typ, &amount, &after, &bankID, &meta, &currency); err != nil {
		t.Fatalf("delete row: %v", err)
	}
	if typ != "delete" || amount != 0 || after.Valid || currency.Valid {
		t.Fatalf("delete op type=%s amount=%d after=%v currency=%v", typ, amount, after, currency)
	}
	if bankID.Valid {
		t.Fatalf("delete bank_id should be null after cascade, got %v", bankID.Int64)
	}
	if !meta.Valid || meta.String != "Live" {
		t.Fatalf("delete meta %+v", meta)
	}

	if err := db.QueryRowContext(ctx, `
		SELECT bank_id, meta FROM operations WHERE type = 'add'`).Scan(&bankID, &meta); err != nil {
		t.Fatalf("add after delete: %v", err)
	}
	if bankID.Valid {
		t.Fatalf("add bank_id should be null after delete, got %v", bankID.Int64)
	}
	if !meta.Valid || meta.String != "Live" {
		t.Fatalf("add meta lost after delete: %+v", meta)
	}
}

func TestRenameWritesOperation(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, "USD")
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	holiday, err := svc.CreateBank(ctx, 1, "Holiday", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Add(ctx, 1, holiday.ID, domain.CurrencyUSD, 2500); err != nil {
		t.Fatalf("add: %v", err)
	}
	gifts, err := svc.CreateBank(ctx, 1, "Gifts", false, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("create gifts: %v", err)
	}

	renamed, err := svc.Rename(ctx, 1, holiday.ID, "holiday")
	if err != nil {
		t.Fatalf("recase: %v", err)
	}
	renamedUSD, _ := renamed.Amount(domain.CurrencyUSD)
	if renamed.Name != "holiday" || renamedUSD != 2500 {
		t.Fatalf("recase %+v", renamed)
	}

	assertOp(t, db, "rename", 0, 0, false, holiday.ID, true, "", "Holiday -> holiday")

	if _, err := svc.Rename(ctx, 1, holiday.ID, "gifts"); !errors.Is(err, domain.ErrBankNameTaken) {
		t.Fatalf("taken: %v", err)
	}
	got, err := NewBankRepository(db).GetByID(ctx, 1, holiday.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "holiday" {
		t.Fatalf("overwrote name %q", got.Name)
	}
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM operations WHERE type = 'rename'`).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatalf("rename ops %d, want 1", n)
	}

	got, err = svc.Rename(ctx, 1, gifts.ID, "Trips")
	if err != nil {
		t.Fatalf("rename gifts: %v", err)
	}
	if got.Name != "Trips" {
		t.Fatalf("renamed %+v", got)
	}
}

func TestTransferWritesOneOperation(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, "USD")
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	holiday, err := svc.CreateBank(ctx, 1, "Holiday", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("create holiday: %v", err)
	}
	if _, err := svc.Add(ctx, 1, holiday.ID, domain.CurrencyUSD, 5000); err != nil {
		t.Fatalf("add: %v", err)
	}
	gifts, err := svc.CreateBank(ctx, 1, "Gifts", false, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("create gifts: %v", err)
	}

	from, to, err := svc.Transfer(ctx, 1, holiday.ID, gifts.ID, domain.CurrencyUSD, domain.CurrencyUSD, 2500, 0)
	if err != nil {
		t.Fatalf("transfer: %v", err)
	}
	fromUSD, _ := from.Amount(domain.CurrencyUSD)
	toUSD, _ := to.Amount(domain.CurrencyUSD)
	if fromUSD != 2500 || toUSD != 2500 {
		t.Fatalf("balances from=%d to=%d", fromUSD, toUSD)
	}

	assertOp(t, db, "transfer", 2500, 2500, true, holiday.ID, true, domain.CurrencyUSD, strconv.FormatInt(gifts.ID, 10))
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM operations WHERE type = 'transfer'`).Scan(&n); err != nil {
		t.Fatalf("count: %v", err)
	}
	if n != 1 {
		t.Fatalf("transfer ops %d, want 1", n)
	}
	assertFXColumns(t, db, false, "", 0, "")

	if _, _, err := svc.Transfer(ctx, 1, holiday.ID, holiday.ID, domain.CurrencyUSD, domain.CurrencyUSD, 100, 0); !errors.Is(err, domain.ErrSameBank) {
		t.Fatalf("same bank: %v", err)
	}
	if _, _, err := svc.Transfer(ctx, 1, holiday.ID, gifts.ID, domain.CurrencyUSD, domain.CurrencyUSD, 0, 0); !errors.Is(err, domain.ErrInvalidAmount) {
		t.Fatalf("zero: %v", err)
	}

	gotFrom, err := NewBankRepository(db).GetByID(ctx, 1, holiday.ID)
	if err != nil {
		t.Fatalf("get from: %v", err)
	}
	gotTo, err := NewBankRepository(db).GetByID(ctx, 1, gifts.ID)
	if err != nil {
		t.Fatalf("get to: %v", err)
	}
	if usdOf(gotFrom) != 2500 || usdOf(gotTo) != 2500 {
		t.Fatalf("rejected transfer changed balances from=%d to=%d", usdOf(gotFrom), usdOf(gotTo))
	}
}

func TestMutatorsRollBackWhenAppendFails(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	svc := testService(db, "USD")
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	bank, err := svc.CreateBank(ctx, 1, "Live", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if _, err := db.ExecContext(ctx, `
		CREATE OR REPLACE FUNCTION operations_fail() RETURNS trigger AS $$
		BEGIN
			RAISE EXCEPTION 'boom';
		END;
		$$ LANGUAGE plpgsql`); err != nil {
		t.Fatalf("function: %v", err)
	}
	if _, err := db.ExecContext(ctx, `
		CREATE TRIGGER operations_fail BEFORE INSERT ON operations
		FOR EACH ROW EXECUTE FUNCTION operations_fail()`); err != nil {
		t.Fatalf("trigger: %v", err)
	}
	t.Cleanup(func() {
		if _, err := db.ExecContext(ctx, `DROP TRIGGER IF EXISTS operations_fail ON operations`); err != nil {
			t.Errorf("drop trigger: %v", err)
		}
		if _, err := db.ExecContext(ctx, `DROP FUNCTION IF EXISTS operations_fail()`); err != nil {
			t.Errorf("drop function: %v", err)
		}
	})

	if _, err := svc.Add(ctx, 1, bank.ID, domain.CurrencyUSD, 2500); err == nil {
		t.Fatal("add: want error")
	}
	got, err := NewBankRepository(db).GetByID(ctx, 1, bank.ID)
	if err != nil {
		t.Fatalf("get after add: %v", err)
	}
	if usdOf(got) != 0 {
		t.Fatalf("add left balance %d", usdOf(got))
	}

	if _, err := svc.Spend(ctx, 1, bank.ID, domain.CurrencyUSD, 100); err == nil {
		t.Fatal("spend: want error")
	}
	got, err = NewBankRepository(db).GetByID(ctx, 1, bank.ID)
	if err != nil {
		t.Fatalf("get after spend: %v", err)
	}
	if usdOf(got) != 0 {
		t.Fatalf("spend left balance %d", usdOf(got))
	}

	if _, err := svc.Set(ctx, 1, bank.ID, domain.CurrencyUSD, 100); err == nil {
		t.Fatal("set: want error")
	}
	got, err = NewBankRepository(db).GetByID(ctx, 1, bank.ID)
	if err != nil {
		t.Fatalf("get after set: %v", err)
	}
	if usdOf(got) != 0 {
		t.Fatalf("set left balance %d", usdOf(got))
	}

	if err := svc.Delete(ctx, 1, bank.ID); err == nil {
		t.Fatal("delete: want error")
	}
	if _, err := NewBankRepository(db).GetByID(ctx, 1, bank.ID); err != nil {
		t.Fatalf("delete removed bank: %v", err)
	}

	if _, err := svc.Rename(ctx, 1, bank.ID, "holiday"); err == nil {
		t.Fatal("rename: want error")
	}
	got, err = NewBankRepository(db).GetByID(ctx, 1, bank.ID)
	if err != nil {
		t.Fatalf("get after rename: %v", err)
	}
	if got.Name != "Live" {
		t.Fatalf("rename left name %q", got.Name)
	}

	other, err := svc.CreateBank(ctx, 1, "Gifts", false, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("create gifts: %v", err)
	}
	if _, _, err := svc.Transfer(ctx, 1, bank.ID, other.ID, domain.CurrencyUSD, domain.CurrencyUSD, 100, 0); err == nil {
		t.Fatal("transfer: want error")
	}
	got, err = NewBankRepository(db).GetByID(ctx, 1, bank.ID)
	if err != nil {
		t.Fatalf("get after transfer: %v", err)
	}
	if usdOf(got) != 0 {
		t.Fatalf("transfer left balance %d", usdOf(got))
	}
	got, err = NewBankRepository(db).GetByID(ctx, 1, other.ID)
	if err != nil {
		t.Fatalf("get to after transfer: %v", err)
	}
	if usdOf(got) != 0 {
		t.Fatalf("transfer credited to %d", usdOf(got))
	}
}

func assertOp(
	t *testing.T,
	db *sql.DB,
	typ string,
	amount, afterCents int64,
	afterValid bool,
	bankID int64,
	bankValid bool,
	currency string,
	meta string,
) {
	t.Helper()
	var (
		gotType     string
		gotAmount   int64
		gotAfter    sql.NullInt64
		gotBank     sql.NullInt64
		gotMeta     sql.NullString
		gotCurrency sql.NullString
	)
	if err := db.QueryRowContext(context.Background(), `
		SELECT type, amount_cents, balance_after_cents, bank_id, meta, currency
		FROM operations WHERE type = $1
		ORDER BY id DESC LIMIT 1`, typ).Scan(
		&gotType, &gotAmount, &gotAfter, &gotBank, &gotMeta, &gotCurrency,
	); err != nil {
		t.Fatalf("%s row: %v", typ, err)
	}
	if gotType != typ || gotAmount != amount || gotAfter.Valid != afterValid {
		t.Fatalf("%s op type=%s amount=%d after=%v", typ, gotType, gotAmount, gotAfter)
	}
	if afterValid && gotAfter.Int64 != afterCents {
		t.Fatalf("%s after %d, want %d", typ, gotAfter.Int64, afterCents)
	}
	if gotBank.Valid != bankValid || (bankValid && gotBank.Int64 != bankID) {
		t.Fatalf("%s bank_id %+v, want valid=%v id=%d", typ, gotBank, bankValid, bankID)
	}
	if !gotMeta.Valid || gotMeta.String != meta {
		t.Fatalf("%s meta %+v, want %q", typ, gotMeta, meta)
	}
	if currency == "" {
		if gotCurrency.Valid {
			t.Fatalf("%s currency %+v, want NULL", typ, gotCurrency)
		}
		return
	}
	if !gotCurrency.Valid || gotCurrency.String != currency {
		t.Fatalf("%s currency %+v, want %q", typ, gotCurrency, currency)
	}
}

func TestTransferFXStoresColumns(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	rates := mocks.NewMockRateProvider(t)
	rates.EXPECT().Quote(mock.Anything, domain.CurrencyUSD, "UAH").Return(domain.RateQuote{
		From: domain.CurrencyUSD, To: "UAH", DestPerSource: big.NewRat(30, 1),
	}, nil).Once()
	rates.EXPECT().Quote(mock.Anything, domain.CurrencyUSD, "PLN").Return(domain.RateQuote{
		From: domain.CurrencyUSD, To: "PLN", DestPerSource: big.NewRat(4, 1),
	}, nil).Once()
	svc := service.New(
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
	if _, err := svc.UpsertUser(ctx, 1, "alice"); err != nil {
		t.Fatalf("user: %v", err)
	}
	holiday, err := svc.CreateBank(ctx, 1, "Holiday", true, domain.CurrencyUSD)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := svc.Add(ctx, 1, holiday.ID, domain.CurrencyUSD, 10000); err != nil {
		t.Fatalf("add: %v", err)
	}
	gifts, err := svc.CreateBank(ctx, 1, "Gifts", false, domain.CurrencyEUR)
	if err != nil {
		t.Fatalf("create gifts: %v", err)
	}

	if _, _, err := svc.Transfer(ctx, 1, holiday.ID, gifts.ID, domain.CurrencyUSD, "UAH", 1000, 30000); err != nil {
		t.Fatalf("cross currency: %v", err)
	}
	assertOp(t, db, "transfer", 1000, 9000, true, holiday.ID, true, domain.CurrencyUSD, strconv.FormatInt(gifts.ID, 10))
	assertFXColumns(t, db, true, "UAH", 30000, "30")

	if _, _, err := svc.Transfer(ctx, 1, holiday.ID, holiday.ID, domain.CurrencyUSD, "PLN", 1000, 4000); err != nil {
		t.Fatalf("same bank: %v", err)
	}
	assertOp(t, db, "transfer", 1000, 8000, true, holiday.ID, true, domain.CurrencyUSD, strconv.FormatInt(holiday.ID, 10))
	assertFXColumns(t, db, true, "PLN", 4000, "4")
}

func assertFXColumns(t *testing.T, db *sql.DB, set bool, currency string, cents int64, rate string) {
	t.Helper()
	var (
		destCurrency sql.NullString
		destAmount   sql.NullInt64
		fxRate       sql.NullString
	)
	err := db.QueryRowContext(context.Background(), `
		SELECT dest_currency, dest_amount_cents, fx_rate
		FROM operations WHERE type = 'transfer'
		ORDER BY id DESC LIMIT 1`).Scan(&destCurrency, &destAmount, &fxRate)
	if err != nil {
		t.Fatalf("fx columns: %v", err)
	}
	if !set {
		if destCurrency.Valid || destAmount.Valid || fxRate.Valid {
			t.Fatalf("fx columns set: currency=%v amount=%v rate=%v", destCurrency, destAmount, fxRate)
		}
		return
	}
	if !destCurrency.Valid || destCurrency.String != currency || !destAmount.Valid || destAmount.Int64 != cents || !fxRate.Valid || fxRate.String != rate {
		t.Fatalf("fx columns currency=%v amount=%v rate=%v", destCurrency, destAmount, fxRate)
	}
}

func usdOf(bank domain.Bank) domain.Money {
	amount, _ := bank.Amount(domain.CurrencyUSD)
	return amount
}

func timeNowTruncated() time.Time {
	return time.Now().UTC().Truncate(time.Second)
}
