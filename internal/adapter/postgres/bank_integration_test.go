//go:build integration

package postgres

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"finbot/internal/domain"
)

func TestUsersCannotSeeEachOthersBanks(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)

	tests := []struct {
		name string
		run  func(*testing.T, context.Context, *BankRepository, domain.Bank, domain.Bank)
	}{
		{
			name: "list is per user",
			run: func(t *testing.T, ctx context.Context, banks *BankRepository, a, b domain.Bank) {
				got, err := banks.List(ctx, b.UserID)
				if err != nil {
					t.Fatalf("list: %v", err)
				}
				if len(got) != 1 || got[0].ID != b.ID {
					t.Fatalf("list %+v", got)
				}
			},
		},
		{
			name: "get by id does not leak",
			run: func(t *testing.T, ctx context.Context, banks *BankRepository, a, b domain.Bank) {
				_, err := banks.GetByID(ctx, b.UserID, a.ID)
				if !errors.Is(err, domain.ErrBankNotFound) {
					t.Fatalf("got %v, want ErrBankNotFound", err)
				}
			},
		},
		{
			name: "get by name is scoped to user",
			run: func(t *testing.T, ctx context.Context, banks *BankRepository, a, b domain.Bank) {
				_, err := banks.GetByName(ctx, b.UserID, a.Name)
				if !errors.Is(err, domain.ErrBankNotFound) {
					t.Fatalf("got %v, want ErrBankNotFound", err)
				}
				got, err := banks.GetByName(ctx, a.UserID, a.Name)
				if err != nil {
					t.Fatalf("own name: %v", err)
				}
				if got.ID != a.ID {
					t.Fatalf("got %+v", got)
				}
			},
		},
		{
			name: "update other user's bank is not found",
			run: func(t *testing.T, ctx context.Context, banks *BankRepository, a, b domain.Bank) {
				patch := a
				patch.UpdatedAt = now.Add(time.Minute)
				_, err := banks.Update(ctx, b.UserID, patch)
				if !errors.Is(err, domain.ErrBankNotFound) {
					t.Fatalf("got %v, want ErrBankNotFound", err)
				}
				got, err := banks.GetByID(ctx, a.UserID, a.ID)
				if err != nil {
					t.Fatalf("owner get: %v", err)
				}
				gotUSD, _ := got.Amount(domain.CurrencyUSD)
				wantUSD, _ := a.Amount(domain.CurrencyUSD)
				if gotUSD != wantUSD {
					t.Fatalf("balance changed to %d", gotUSD)
				}
			},
		},
		{
			name: "delete other user's bank is not found",
			run: func(t *testing.T, ctx context.Context, banks *BankRepository, a, b domain.Bank) {
				err := banks.Delete(ctx, b.UserID, a.ID)
				if !errors.Is(err, domain.ErrBankNotFound) {
					t.Fatalf("got %v, want ErrBankNotFound", err)
				}
				if _, err := banks.GetByID(ctx, a.UserID, a.ID); err != nil {
					t.Fatalf("owner get: %v", err)
				}
			},
		},
		{
			name: "total is per user",
			run: func(t *testing.T, ctx context.Context, banks *BankRepository, a, b domain.Bank) {
				totalA, err := banks.TotalIncluded(ctx, a.UserID)
				if err != nil {
					t.Fatalf("total a: %v", err)
				}
				totalB, err := banks.TotalIncluded(ctx, b.UserID)
				if err != nil {
					t.Fatalf("total b: %v", err)
				}
				wantA, _ := a.Amount(domain.CurrencyUSD)
				wantB, _ := b.Amount(domain.CurrencyUSD)
				requireTotal(t, totalA, domain.CurrencyUSD, wantA)
				requireTotal(t, totalB, domain.CurrencyUSD, wantB)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := mustOpenReset(t)
			ctx := context.Background()
			users := NewUserRepository(db)
			banks := NewBankRepository(db)
			upsertTestUser(t, users, 1, now)
			upsertTestUser(t, users, 2, now)
			a := createBank(t, banks, 1, "Holiday", 10000, true, now)
			b := createBank(t, banks, 2, "Gifts", 2500, true, now)
			tt.run(t, ctx, banks, a, b)
		})
	}
}

func TestBankNameUniquePerUser(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)

	tests := []struct {
		name       string
		firstUser  domain.UserID
		secondUser domain.UserID
		first      string
		second     string
		wantErr    error
	}{
		{name: "same spelling", firstUser: 1, secondUser: 1, first: "Live", second: "Live", wantErr: domain.ErrBankNameTaken},
		{name: "different case", firstUser: 1, secondUser: 1, first: "Live", second: "LIVE", wantErr: domain.ErrBankNameTaken},
		{name: "unicode case", firstUser: 1, secondUser: 1, first: "Подарки", second: "подарки", wantErr: domain.ErrBankNameTaken},
		{name: "other user same name", firstUser: 1, secondUser: 2, first: "Live", second: "Live"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := mustOpenReset(t)
			ctx := context.Background()
			users := NewUserRepository(db)
			banks := NewBankRepository(db)
			upsertTestUser(t, users, tt.firstUser, now)
			if tt.secondUser != tt.firstUser {
				upsertTestUser(t, users, tt.secondUser, now)
			}
			createBank(t, banks, tt.firstUser, tt.first, 0, true, now)

			_, err := banks.Create(ctx, tt.secondUser, domain.Bank{
				Name:      tt.second,
				CreatedAt: now,
				UpdatedAt: now,
			})
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("got %v, want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("create: %v", err)
			}
		})
	}
}

func TestReopenKeepsData(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	db, err := Open(ctx, testURL())
	if err != nil {
		t.Fatalf("first open: %v (start local Postgres with docker compose up -d)", err)
	}
	resetDB(t, db)
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	upsertTestUser(t, users, 1, now)
	upsertTestUser(t, users, 2, now)
	holiday := createBank(t, banks, 1, "Holiday", 10000, true, now)
	createBank(t, banks, 1, "Gifts", 2500, false, now)
	createBank(t, banks, 2, "Holiday", 50, true, now)
	closeDB(t, db)

	reopened, err := Open(ctx, testURL())
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer closeDB(t, reopened)
	banks = NewBankRepository(reopened)

	listed, err := banks.List(ctx, 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(listed) != 2 {
		t.Fatalf("list %+v", listed)
	}
	got, err := banks.GetByID(ctx, 1, holiday.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	gotUSD, _ := got.Amount(domain.CurrencyUSD)
	if got.Name != "Holiday" || gotUSD != 10000 || !got.IncludeInTotal {
		t.Fatalf("persisted %+v", got)
	}

	total, err := banks.TotalIncluded(ctx, 1)
	if err != nil {
		t.Fatalf("total: %v", err)
	}
	requireTotal(t, total, "USD", 10000)

	other, err := banks.List(ctx, 2)
	if err != nil {
		t.Fatalf("other list: %v", err)
	}
	if len(other) != 1 || other[0].Name != "Holiday" {
		t.Fatalf("other %+v", other)
	}
	otherUSD, _ := other[0].Amount(domain.CurrencyUSD)
	if otherUSD != 50 {
		t.Fatalf("other balance %d", otherUSD)
	}
	if _, err := banks.GetByID(ctx, 2, holiday.ID); !errors.Is(err, domain.ErrBankNotFound) {
		t.Fatalf("leaked after reopen: %v", err)
	}

	_, err = banks.Create(ctx, 1, domain.Bank{Name: "holiday", CreatedAt: now, UpdatedAt: now})
	if !errors.Is(err, domain.ErrBankNameTaken) {
		t.Fatalf("unique after reopen: %v", err)
	}
}

func TestBankRepositoryCRUD(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	now := time.Now().UTC().Truncate(time.Second)

	if _, err := users.Upsert(ctx, testUser(1, now)); err != nil {
		t.Fatalf("user: %v", err)
	}
	if _, err := users.Upsert(ctx, testUser(2, now)); err != nil {
		t.Fatalf("user2: %v", err)
	}

	created, err := banks.Create(ctx, 1, domain.Bank{
		Name:           "Live",
		IncludeInTotal: true,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 || created.UserID != 1 || created.Name != "Live" || len(created.Balances) != 0 {
		t.Fatalf("created %+v", created)
	}
	created, err = banks.UpsertBalance(ctx, 1, created.ID, domain.CurrencyUSD, 1250, now)
	if err != nil {
		t.Fatalf("balance: %v", err)
	}
	createdUSD, _ := created.Amount(domain.CurrencyUSD)
	if createdUSD != 1250 {
		t.Fatalf("stored balance %d", createdUSD)
	}

	byID, err := banks.GetByID(ctx, 1, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if byID.Name != "Live" {
		t.Fatalf("get %+v", byID)
	}

	byName, err := banks.GetByName(ctx, 1, "live")
	if err != nil {
		t.Fatalf("get by name: %v", err)
	}
	if byName.ID != created.ID {
		t.Fatalf("name lookup %+v", byName)
	}

	_, err = banks.Create(ctx, 1, domain.Bank{Name: "LIVE", CreatedAt: now, UpdatedAt: now})
	if !errors.Is(err, domain.ErrBankNameTaken) {
		t.Fatalf("duplicate: %v", err)
	}

	otherBank, err := banks.Create(ctx, 2, domain.Bank{
		Name:           "Live",
		IncludeInTotal: true,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		t.Fatalf("other user same name: %v", err)
	}
	if _, err := banks.UpsertBalance(ctx, 2, otherBank.ID, domain.CurrencyUSD, 50, now); err != nil {
		t.Fatalf("other balance: %v", err)
	}

	_, err = banks.GetByID(ctx, 2, created.ID)
	if !errors.Is(err, domain.ErrBankNotFound) {
		t.Fatalf("leaked bank: %v", err)
	}

	listed, err := banks.List(ctx, 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(listed) != 1 || listed[0].ID != created.ID {
		t.Fatalf("list %+v", listed)
	}

	created.IncludeInTotal = false
	created.UpdatedAt = now.Add(time.Minute)
	updated, err := banks.Update(ctx, 1, created)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	updatedUSD, _ := updated.Amount(domain.CurrencyUSD)
	if updatedUSD != 1250 || updated.IncludeInTotal {
		t.Fatalf("updated %+v", updated)
	}

	created.Name = "live"
	created.UpdatedAt = now.Add(2 * time.Minute)
	recased, err := banks.Update(ctx, 1, created)
	if err != nil {
		t.Fatalf("recase: %v", err)
	}
	if recased.Name != "live" {
		t.Fatalf("recase %+v", recased)
	}

	total, err := banks.TotalIncluded(ctx, 1)
	if err != nil {
		t.Fatalf("total: %v", err)
	}
	if len(total) != 0 {
		t.Fatalf("excluded total %+v", total)
	}
	otherTotal, err := banks.TotalIncluded(ctx, 2)
	if err != nil {
		t.Fatalf("other total: %v", err)
	}
	requireTotal(t, otherTotal, "USD", 50)

	if err := banks.Delete(ctx, 2, created.ID); !errors.Is(err, domain.ErrBankNotFound) {
		t.Fatalf("cross-delete: %v", err)
	}
	if _, err := banks.GetByID(ctx, 1, created.ID); err != nil {
		t.Fatalf("deleted by other user: %v", err)
	}

	if err := banks.Delete(ctx, 1, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := banks.GetByID(ctx, 1, created.ID); !errors.Is(err, domain.ErrBankNotFound) {
		t.Fatalf("after delete: %v", err)
	}

	empty, err := banks.TotalIncluded(ctx, 1)
	if err != nil {
		t.Fatalf("empty total: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty total %+v", empty)
	}
}

func TestTotalIncludedGroups(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	now := time.Now().UTC().Truncate(time.Second)
	upsertTestUser(t, users, 1, now)
	upsertTestUser(t, users, 2, now)

	createCurrencyBank(t, banks, 1, "Cash", "USD", 10000, true, now)
	createCurrencyBank(t, banks, 1, "Card", "USD", 2500, true, now)
	createCurrencyBank(t, banks, 1, "Hryvnia", "UAH", 2000, true, now)
	createCurrencyBank(t, banks, 1, "Gift", "EUR", 400, false, now)
	createCurrencyBank(t, banks, 1, "Tether", "USDT", 0, true, now)
	createCurrencyBank(t, banks, 2, "Other", "USD", 50, true, now)
	createCurrencyBank(t, banks, 2, "Other UAH", "UAH", 999, true, now)

	got, err := banks.TotalIncluded(ctx, 1)
	if err != nil {
		t.Fatalf("total: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("groups %+v", got)
	}
	sums := map[string]domain.Money{}
	for _, row := range got {
		sums[row.Currency] = row.Amount
	}
	if sums["USD"] != 12500 || sums["UAH"] != 2000 || sums["USDT"] != 0 {
		t.Fatalf("sums %+v", got)
	}
	if _, ok := sums["EUR"]; ok {
		t.Fatalf("excluded currency in %+v", got)
	}

	other, err := banks.TotalIncluded(ctx, 2)
	if err != nil {
		t.Fatalf("other: %v", err)
	}
	otherSums := map[string]domain.Money{}
	for _, row := range other {
		otherSums[row.Currency] = row.Amount
	}
	if len(otherSums) != 2 || otherSums["USD"] != 50 || otherSums["UAH"] != 999 {
		t.Fatalf("other user %+v", other)
	}
}

func createCurrencyBank(
	t *testing.T,
	banks *BankRepository,
	user domain.UserID,
	name, currency string,
	bal domain.Money,
	include bool,
	now time.Time,
) {
	t.Helper()
	created, err := banks.Create(context.Background(), user, domain.Bank{
		Name:           name,
		IncludeInTotal: include,
		CreatedAt:      now,
		UpdatedAt:      now,
	})
	if err != nil {
		t.Fatalf("create %q: %v", name, err)
	}
	if _, err := banks.UpsertBalance(context.Background(), user, created.ID, currency, bal, now); err != nil {
		t.Fatalf("balance %q: %v", name, err)
	}
}

func requireTotal(t *testing.T, got []domain.CurrencyTotal, code string, amount domain.Money) {
	t.Helper()
	if len(got) != 1 || got[0].Currency != code || got[0].Amount != amount {
		t.Fatalf("totals %+v, want %s %d", got, code, amount)
	}
}

func TestBankRepositoryUpdateNameTaken(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := users.Upsert(ctx, testUser(1, now)); err != nil {
		t.Fatalf("user: %v", err)
	}

	a, err := banks.Create(ctx, 1, domain.Bank{Name: "Live", CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatalf("a: %v", err)
	}
	if _, err := banks.Create(ctx, 1, domain.Bank{Name: "Gifts", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatalf("b: %v", err)
	}

	a.Name = "gifts"
	a.UpdatedAt = now.Add(time.Minute)
	_, err = banks.Update(ctx, 1, a)
	if !errors.Is(err, domain.ErrBankNameTaken) {
		t.Fatalf("got %v, want ErrBankNameTaken", err)
	}
}

func TestBankRepositoryEmptyList(t *testing.T) {
	db := mustOpenReset(t)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := NewUserRepository(db).Upsert(ctx, testUser(1, now)); err != nil {
		t.Fatalf("user: %v", err)
	}
	got, err := NewBankRepository(db).List(ctx, 1)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestConcurrentCreateSameName(t *testing.T) {
	db := mustOpenReset(t)
	now := time.Now().UTC().Truncate(time.Second)
	users := NewUserRepository(db)
	banks := NewBankRepository(db)
	upsertTestUser(t, users, 1, now)

	const n = 8
	errc := make(chan error, n)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			_, err := banks.Create(context.Background(), 1, domain.Bank{
				Name:      "Live",
				CreatedAt: now,
				UpdatedAt: now,
			})
			errc <- err
		})
	}
	wg.Wait()
	close(errc)

	var ok, taken int
	for err := range errc {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, domain.ErrBankNameTaken):
			taken++
		default:
			t.Fatalf("create: %v", err)
		}
	}
	if ok != 1 || taken != n-1 {
		t.Fatalf("ok=%d taken=%d, want 1 unique and %d taken", ok, taken, n-1)
	}
}
