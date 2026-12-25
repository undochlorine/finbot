package service

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"finbot/internal/domain"
	"finbot/internal/service/mocks"
)

func TestCreateBank(t *testing.T) {
	now := fixedNow()
	ctx := context.Background()

	tests := []struct {
		name     string
		bank     string
		include  bool
		currency string
		setup    func(*mocks.MockBankRepository, *mocks.MockUserRepository, *mocks.MockClock)
		want     domain.Bank
		wantErr  error
	}{
		{
			name:     "stores typed casing and chosen code",
			bank:     "Holiday",
			include:  true,
			currency: "usd",
			setup: func(banks *mocks.MockBankRepository, users *mocks.MockUserRepository, clock *mocks.MockClock) {
				in := bareBank(userA, 0, "Holiday", true)
				created := bareBank(userA, 1, "Holiday", true)
				out := sampleBank(userA, 1, "Holiday", 0, true)
				banks.EXPECT().GetByName(ctx, userA, "Holiday").Return(domain.Bank{}, domain.ErrBankNotFound)
				clock.EXPECT().Now().Return(now)
				banks.EXPECT().Create(ctx, userA, in).Return(created, nil)
				banks.EXPECT().UpsertBalance(ctx, userA, int64(1), domain.CurrencyUSD, domain.Money(0), now).Return(out, nil)
				users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)
			},
			want: sampleBank(userA, 1, "Holiday", 0, true),
		},
		{
			name:     "unicode name",
			bank:     "Подарки",
			include:  false,
			currency: domain.CurrencyEUR,
			setup: func(banks *mocks.MockBankRepository, users *mocks.MockUserRepository, clock *mocks.MockClock) {
				in := bareBank(userA, 0, "Подарки", false)
				created := bareBank(userA, 1, "Подарки", false)
				out := sampleBank(userA, 1, "Подарки", 0, false)
				out.Balances = []domain.Balance{{Currency: domain.CurrencyEUR, Amount: 0}}
				banks.EXPECT().GetByName(ctx, userA, "Подарки").Return(domain.Bank{}, domain.ErrBankNotFound)
				clock.EXPECT().Now().Return(now)
				banks.EXPECT().Create(ctx, userA, in).Return(created, nil)
				banks.EXPECT().UpsertBalance(ctx, userA, int64(1), domain.CurrencyEUR, domain.Money(0), now).Return(out, nil)
				users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyEUR, now).Return(nil)
			},
			want: func() domain.Bank {
				bank := sampleBank(userA, 1, "Подарки", 0, false)
				bank.Balances = []domain.Balance{{Currency: domain.CurrencyEUR, Amount: 0}}
				return bank
			}(),
		},
		{
			name:     "empty name",
			bank:     "",
			currency: domain.CurrencyUSD,
			wantErr:  domain.ErrInvalidBankName,
		},
		{
			name:     "whitespace name",
			bank:     "   ",
			currency: domain.CurrencyUSD,
			wantErr:  domain.ErrInvalidBankName,
		},
		{
			name:     "invalid currency",
			bank:     "Holiday",
			currency: "BTC",
			wantErr:  domain.ErrInvalidCurrency,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, banks, ops, clock, users := newBankSvc(t)
			if tt.setup != nil {
				allowAccess(users, clock, userA)
				tt.setup(banks, users, clock)
			}

			got, err := svc.CreateBank(ctx, userA, tt.bank, tt.include, tt.currency)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.True(t, banks.AssertNotCalled(t, "Create"))
				require.True(t, users.AssertNotCalled(t, "SetLastCurrency"))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.True(t, ops.AssertNotCalled(t, "Append"))
		})
	}
}

func TestCreateBankDuplicate(t *testing.T) {
	ctx := context.Background()
	existing := sampleBank(userA, 1, "Holiday", 10000, true)

	tests := []struct {
		name string
		dup  string
	}{
		{name: "same spelling", dup: "Holiday"},
		{name: "different case", dup: "holiday"},
		{name: "unicode case", dup: "подарки"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, banks, _, clock, users := newBankSvc(t)
			found := existing
			if tt.dup == "подарки" {
				found = sampleBank(userA, 1, "Подарки", 10000, true)
			}
			allowAccess(users, clock, userA)
			banks.EXPECT().GetByName(ctx, userA, tt.dup).Return(found, nil)

			_, err := svc.CreateBank(ctx, userA, tt.dup, false, domain.CurrencyUSD)
			require.ErrorIs(t, err, domain.ErrBankNameTaken)
			require.True(t, banks.AssertNotCalled(t, "Create"))
			require.True(t, banks.AssertNotCalled(t, "Update"))
			require.True(t, users.AssertNotCalled(t, "SetLastCurrency"))
		})
	}
}

func TestCreateBankUsesArgumentNotConfig(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	banks := mocks.NewMockBankRepository(t)
	users := mocks.NewMockUserRepository(t)
	clock := mocks.NewMockClock(t)
	svc := New(
		banks, mocks.NewMockAutomationRepository(t), users, mocks.NewMockOperationRepository(t),
		passthroughTx(t), clock, testCfg(time.Hour, "EUR"), nil,
	)

	in := bareBank(userA, 0, "Holiday", true)
	created := bareBank(userA, 1, "Holiday", true)
	out := sampleBank(userA, 1, "Holiday", 0, true)
	out.Balances = []domain.Balance{{Currency: "UAH", Amount: 0}}
	allowAccess(users, clock, userA)
	banks.EXPECT().GetByName(ctx, userA, "Holiday").Return(domain.Bank{}, domain.ErrBankNotFound)
	clock.EXPECT().Now().Return(now)
	banks.EXPECT().Create(ctx, userA, in).Return(created, nil)
	banks.EXPECT().UpsertBalance(ctx, userA, int64(1), "UAH", domain.Money(0), now).Return(out, nil)
	users.EXPECT().SetLastCurrency(ctx, userA, "UAH", now).Return(nil)

	got, err := svc.CreateBank(ctx, userA, "Holiday", true, "uah")
	require.NoError(t, err)
	amount, ok := got.Amount("UAH")
	require.True(t, ok)
	require.Equal(t, domain.Money(0), amount)
}

func TestMultiCurrencyBalances(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	usd := sampleBank(userA, 1, "Holiday", 10000, true)

	t.Run("add creates PLN beside USD", func(t *testing.T) {
		svc, banks, ops, clock, users := newBankSvc(t)
		updated := usd
		updated.Balances = []domain.Balance{
			{Currency: domain.CurrencyUSD, Amount: 10000},
			{Currency: "PLN", Amount: 2500},
		}
		updated.UpdatedAt = now
		banks.EXPECT().GetByID(ctx, userA, usd.ID).Return(usd, nil)
		clock.EXPECT().Now().Return(now)
		banks.EXPECT().UpsertBalance(ctx, userA, usd.ID, "PLN", domain.Money(2500), now).Return(updated, nil)
		users.EXPECT().SetLastCurrency(ctx, userA, "PLN", now).Return(nil)
		after := domain.Money(2500)
		ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationAdd, 2500, usd.ID, &after, "PLN", usd.Name, now)).Return(nil)

		got, err := svc.Add(ctx, userA, usd.ID, "pln", 2500)
		require.NoError(t, err)
		require.Equal(t, updated.Balances, got.Balances)
	})

	t.Run("spend of missing PLN leaves no row", func(t *testing.T) {
		svc, banks, ops, _, users := newBankSvc(t)
		banks.EXPECT().GetByID(ctx, userA, usd.ID).Return(usd, nil)

		_, err := svc.Spend(ctx, userA, usd.ID, "PLN", 100)
		require.ErrorIs(t, err, domain.ErrCurrencyNotInBank)
		require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
		require.True(t, ops.AssertNotCalled(t, "Append"))
		require.True(t, users.AssertNotCalled(t, "SetLastCurrency"))
	})

	t.Run("set creates a missing currency including a negative amount", func(t *testing.T) {
		svc, banks, ops, clock, users := newBankSvc(t)
		updated := usd
		updated.Balances = []domain.Balance{
			{Currency: domain.CurrencyUSD, Amount: 10000},
			{Currency: "PLN", Amount: -500},
		}
		updated.UpdatedAt = now
		banks.EXPECT().GetByID(ctx, userA, usd.ID).Return(usd, nil)
		clock.EXPECT().Now().Return(now)
		banks.EXPECT().UpsertBalance(ctx, userA, usd.ID, "PLN", domain.Money(-500), now).Return(updated, nil)
		users.EXPECT().SetLastCurrency(ctx, userA, "PLN", now).Return(nil)
		after := domain.Money(-500)
		ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationSet, -500, usd.ID, &after, "PLN", usd.Name, now)).Return(nil)

		got, err := svc.Set(ctx, userA, usd.ID, "PLN", -500)
		require.NoError(t, err)
		amount, ok := got.Amount("PLN")
		require.True(t, ok)
		require.Equal(t, domain.Money(-500), amount)
		require.Equal(t, domain.Money(10000), usdAmount(got))
	})

	t.Run("another user's bank is unchanged", func(t *testing.T) {
		svc, banks, ops, _, _ := newBankSvc(t)
		banks.EXPECT().GetByID(ctx, userB, usd.ID).Return(domain.Bank{}, domain.ErrBankNotFound)

		_, err := svc.Add(ctx, userB, usd.ID, domain.CurrencyUSD, 1)
		require.ErrorIs(t, err, domain.ErrBankNotFound)
		require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
		require.True(t, ops.AssertNotCalled(t, "Append"))
	})
}

func TestAddSpendSet(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()

	tests := []struct {
		name    string
		start   domain.Money
		op      string
		amount  domain.Money
		unknown bool
		noIO    bool
		want    domain.Money
		wantErr error
	}{
		{name: "add increases", start: 10000, op: domain.CommandAdd, amount: 2500, want: 12500},
		{name: "spend decreases", start: 10000, op: domain.CommandSpend, amount: 2500, want: 7500},
		{name: "spend below zero allowed", start: 100, op: domain.CommandSpend, amount: 250, want: -150},
		{name: "set replaces", start: 10000, op: domain.CommandSet, amount: 0, want: 0},
		{name: "set negative allowed", start: 10000, op: domain.CommandSet, amount: -500, want: -500},
		{name: "add negative is invalid", start: 10000, op: domain.CommandAdd, amount: -1, noIO: true, wantErr: domain.ErrInvalidAmount},
		{name: "spend negative is invalid", start: 10000, op: domain.CommandSpend, amount: -1, noIO: true, wantErr: domain.ErrInvalidAmount},
		{name: "add overflow rejected", start: math.MaxInt64, op: domain.CommandAdd, amount: 1, wantErr: domain.ErrInvalidAmount},
		{name: "spend underflow rejected", start: math.MinInt64, op: domain.CommandSpend, amount: 1, wantErr: domain.ErrInvalidAmount},
		{name: "add unknown bank", op: domain.CommandAdd, amount: 100, unknown: true, wantErr: domain.ErrBankNotFound},
		{name: "spend unknown bank", op: domain.CommandSpend, amount: 100, unknown: true, wantErr: domain.ErrBankNotFound},
		{name: "set unknown bank", op: domain.CommandSet, amount: 100, unknown: true, wantErr: domain.ErrBankNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, banks, ops, clock, users := newBankSvc(t)
			start := sampleBank(userA, 1, "Live", tt.start, true)
			id := start.ID
			if !tt.noIO {
				switch {
				case tt.unknown:
					id = 99
					banks.EXPECT().GetByID(ctx, userA, id).Return(domain.Bank{}, domain.ErrBankNotFound)
				case tt.wantErr == domain.ErrInvalidAmount:
					banks.EXPECT().GetByID(ctx, userA, id).Return(start, nil)
				default:
					banks.EXPECT().GetByID(ctx, userA, id).Return(start, nil)
					clock.EXPECT().Now().Return(now)
					updated := withUSD(start, tt.want)
					updated.UpdatedAt = now
					banks.EXPECT().UpsertBalance(ctx, userA, id, domain.CurrencyUSD, tt.want, now).Return(updated, nil)
					users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)
					after := tt.want
					ops.EXPECT().Append(ctx, matchOp(
						userA, moneyOpType(tt.op), tt.amount, id, &after, domain.CurrencyUSD, start.Name, now,
					)).Return(nil)
				}
			}

			got, err := applyMoneyOp(ctx, svc, userA, id, tt.op, domain.CurrencyUSD, tt.amount)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
				require.True(t, ops.AssertNotCalled(t, "Append"))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, usdAmount(got))
		})
	}
}

func TestDelete(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	bank := sampleBank(userA, 1, "Live", 10000, true)

	t.Run("removes bank and appends delete", func(t *testing.T) {
		svc, banks, ops, clock, users := newBankSvc(t)
		allowAccess(users, clock, userA)
		banks.EXPECT().GetByID(ctx, userA, bank.ID).Return(bank, nil)
		clock.EXPECT().Now().Return(now)
		ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationDelete, 0, bank.ID, nil, "", bank.Name, now)).Return(nil)
		banks.EXPECT().Delete(ctx, userA, bank.ID).Return(nil)

		require.NoError(t, svc.Delete(ctx, userA, bank.ID))
	})

	t.Run("unknown bank does not append", func(t *testing.T) {
		svc, banks, ops, clock, users := newBankSvc(t)
		allowAccess(users, clock, userA)
		banks.EXPECT().GetByID(ctx, userA, int64(99)).Return(domain.Bank{}, domain.ErrBankNotFound)

		err := svc.Delete(ctx, userA, 99)
		require.ErrorIs(t, err, domain.ErrBankNotFound)
		require.True(t, ops.AssertNotCalled(t, "Append"))
		require.True(t, banks.AssertNotCalled(t, "Delete"))
	})
}

func TestTotalToggleAndEmptyList(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	included := sampleBank(userA, 1, "Live", 10000, true)
	excluded := sampleBank(userA, 2, "Gifts", 2500, false)

	t.Run("empty list and total", func(t *testing.T) {
		svc, banks, _, _, _ := newBankSvc(t)
		banks.EXPECT().List(ctx, userA).Return([]domain.Bank{}, nil).Twice()
		banks.EXPECT().TotalIncluded(ctx, userA).Return(nil, nil).Twice()

		list, err := svc.List(ctx, userA)
		require.NoError(t, err)
		require.Empty(t, list)

		total, err := svc.Total(ctx, userA)
		require.NoError(t, err)
		require.Equal(t, usdZero, total)

		all, allTotal, err := svc.All(ctx, userA)
		require.NoError(t, err)
		require.Empty(t, all)
		require.Equal(t, usdZero, allTotal)
	})

	t.Run("excluded omitted from total", func(t *testing.T) {
		svc, banks, _, _, _ := newBankSvc(t)
		list := []domain.Bank{included, excluded}
		includedOnly := []domain.CurrencyTotal{{Currency: domain.CurrencyUSD, Amount: usdAmount(included)}}
		banks.EXPECT().List(ctx, userA).Return(list, nil)
		banks.EXPECT().TotalIncluded(ctx, userA).Return(includedOnly, nil)

		all, total, err := svc.All(ctx, userA)
		require.NoError(t, err)
		require.Equal(t, list, all)
		require.Equal(t, includedOnly, total)
	})

	t.Run("only excluded is usd zero", func(t *testing.T) {
		svc, banks, _, _, _ := newBankSvc(t)
		banks.EXPECT().TotalIncluded(ctx, userA).Return(nil, nil)

		total, err := svc.Total(ctx, userA)
		require.NoError(t, err)
		require.Equal(t, usdZero, total)
	})

	t.Run("toggle excluded into total without changing balance", func(t *testing.T) {
		svc, banks, ops, clock, users := newBankSvc(t)
		allowAccess(users, clock, userA)
		banks.EXPECT().GetByID(ctx, userA, excluded.ID).Return(excluded, nil)
		clock.EXPECT().Now().Return(now)
		updated := excluded
		updated.IncludeInTotal = true
		updated.UpdatedAt = now
		banks.EXPECT().Update(ctx, userA, updated).Return(updated, nil)

		got, err := svc.Toggle(ctx, userA, excluded.ID)
		require.NoError(t, err)
		require.True(t, got.IncludeInTotal)
		require.Equal(t, usdAmount(excluded), usdAmount(got))
		require.True(t, ops.AssertNotCalled(t, "Append"))
	})

	t.Run("toggle included out of total without changing balance", func(t *testing.T) {
		svc, banks, ops, clock, users := newBankSvc(t)
		allowAccess(users, clock, userA)
		banks.EXPECT().GetByID(ctx, userA, included.ID).Return(included, nil)
		clock.EXPECT().Now().Return(now)
		updated := included
		updated.IncludeInTotal = false
		updated.UpdatedAt = now
		banks.EXPECT().Update(ctx, userA, updated).Return(updated, nil)

		got, err := svc.Toggle(ctx, userA, included.ID)
		require.NoError(t, err)
		require.False(t, got.IncludeInTotal)
		require.Equal(t, usdAmount(included), usdAmount(got))
		require.True(t, ops.AssertNotCalled(t, "Append"))
	})
}

func TestRename(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	holiday := sampleBank(userA, 1, "Holiday", 10000, true)
	gifts := sampleBank(userA, 2, "Gifts", 2500, false)

	tests := []struct {
		name    string
		bankID  int64
		newName string
		setup   func(*mocks.MockBankRepository, *mocks.MockOperationRepository, *mocks.MockClock)
		want    string
		wantErr error
	}{
		{
			name:    "persists typed spelling",
			bankID:  holiday.ID,
			newName: "Trips",
			setup: func(banks *mocks.MockBankRepository, ops *mocks.MockOperationRepository, clock *mocks.MockClock) {
				banks.EXPECT().GetByID(ctx, userA, holiday.ID).Return(holiday, nil)
				banks.EXPECT().GetByName(ctx, userA, "Trips").Return(domain.Bank{}, domain.ErrBankNotFound)
				clock.EXPECT().Now().Return(now)
				updated := holiday
				updated.Name = "Trips"
				updated.UpdatedAt = now
				banks.EXPECT().Update(ctx, userA, updated).Return(updated, nil)
				ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationRename, 0, holiday.ID, nil, "", "Holiday -> Trips", now)).Return(nil)
			},
			want: "Trips",
		},
		{
			name:    "recases the same bank",
			bankID:  holiday.ID,
			newName: "holiday",
			setup: func(banks *mocks.MockBankRepository, ops *mocks.MockOperationRepository, clock *mocks.MockClock) {
				banks.EXPECT().GetByID(ctx, userA, holiday.ID).Return(holiday, nil)
				banks.EXPECT().GetByName(ctx, userA, "holiday").Return(holiday, nil)
				clock.EXPECT().Now().Return(now)
				updated := holiday
				updated.Name = "holiday"
				updated.UpdatedAt = now
				banks.EXPECT().Update(ctx, userA, updated).Return(updated, nil)
				ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationRename, 0, holiday.ID, nil, "", "Holiday -> holiday", now)).Return(nil)
			},
			want: "holiday",
		},
		{
			name:    "name taken by another bank",
			bankID:  holiday.ID,
			newName: "gifts",
			setup: func(banks *mocks.MockBankRepository, ops *mocks.MockOperationRepository, _ *mocks.MockClock) {
				banks.EXPECT().GetByID(ctx, userA, holiday.ID).Return(holiday, nil)
				banks.EXPECT().GetByName(ctx, userA, "gifts").Return(gifts, nil)
			},
			wantErr: domain.ErrBankNameTaken,
		},
		{
			name:    "unknown bank",
			bankID:  99,
			newName: "Trips",
			setup: func(banks *mocks.MockBankRepository, ops *mocks.MockOperationRepository, _ *mocks.MockClock) {
				banks.EXPECT().GetByID(ctx, userA, int64(99)).Return(domain.Bank{}, domain.ErrBankNotFound)
			},
			wantErr: domain.ErrBankNotFound,
		},
		{
			name:    "empty name",
			bankID:  holiday.ID,
			newName: "",
			wantErr: domain.ErrInvalidBankName,
		},
		{
			name:    "whitespace name",
			bankID:  holiday.ID,
			newName: "   ",
			wantErr: domain.ErrInvalidBankName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, banks, ops, clock, users := newBankSvc(t)
			if tt.setup != nil {
				allowAccess(users, clock, userA)
				tt.setup(banks, ops, clock)
			}

			got, err := svc.Rename(ctx, userA, tt.bankID, tt.newName)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.True(t, banks.AssertNotCalled(t, "Update"))
				require.True(t, ops.AssertNotCalled(t, "Append"))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got.Name)
			require.Equal(t, usdAmount(holiday), usdAmount(got))
		})
	}
}

func TestTransfer(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	from := sampleBank(userA, 1, "Holiday", 10000, true)
	to := sampleBank(userA, 2, "Gifts", 2500, false)
	eurOnly := to
	eurOnly.Balances = []domain.Balance{{Currency: domain.CurrencyEUR, Amount: 2500}}

	tests := []struct {
		name     string
		fromID   int64
		toID     int64
		currency string
		amount   domain.Money
		setup    func(*mocks.MockBankRepository, *mocks.MockOperationRepository, *mocks.MockClock, *mocks.MockUserRepository)
		wantFrom domain.Money
		wantTo   domain.Money
		wantErr  error
	}{
		{
			name:     "moves money and writes one transfer row",
			fromID:   from.ID,
			toID:     to.ID,
			currency: domain.CurrencyUSD,
			amount:   2500,
			setup: func(banks *mocks.MockBankRepository, ops *mocks.MockOperationRepository, clock *mocks.MockClock, users *mocks.MockUserRepository) {
				banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
				banks.EXPECT().GetByID(ctx, userA, to.ID).Return(to, nil)
				clock.EXPECT().Now().Return(now)
				debited := withUSD(from, 7500)
				debited.UpdatedAt = now
				credited := withUSD(to, 5000)
				credited.UpdatedAt = now
				banks.EXPECT().UpsertBalance(ctx, userA, from.ID, domain.CurrencyUSD, domain.Money(7500), now).Return(debited, nil)
				banks.EXPECT().UpsertBalance(ctx, userA, to.ID, domain.CurrencyUSD, domain.Money(5000), now).Return(credited, nil)
				users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)
				after := domain.Money(7500)
				ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationTransfer, 2500, from.ID, &after, domain.CurrencyUSD, "2", now)).Return(nil)
			},
			wantFrom: 7500,
			wantTo:   5000,
		},
		{
			name:     "overdraft allowed",
			fromID:   from.ID,
			toID:     to.ID,
			currency: domain.CurrencyUSD,
			amount:   12500,
			setup: func(banks *mocks.MockBankRepository, ops *mocks.MockOperationRepository, clock *mocks.MockClock, users *mocks.MockUserRepository) {
				banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
				banks.EXPECT().GetByID(ctx, userA, to.ID).Return(to, nil)
				clock.EXPECT().Now().Return(now)
				debited := withUSD(from, -2500)
				debited.UpdatedAt = now
				credited := withUSD(to, 15000)
				credited.UpdatedAt = now
				banks.EXPECT().UpsertBalance(ctx, userA, from.ID, domain.CurrencyUSD, domain.Money(-2500), now).Return(debited, nil)
				banks.EXPECT().UpsertBalance(ctx, userA, to.ID, domain.CurrencyUSD, domain.Money(15000), now).Return(credited, nil)
				users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)
				after := domain.Money(-2500)
				ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationTransfer, 12500, from.ID, &after, domain.CurrencyUSD, "2", now)).Return(nil)
			},
			wantFrom: -2500,
			wantTo:   15000,
		},
		{
			name:     "credits a missing destination currency",
			fromID:   from.ID,
			toID:     to.ID,
			currency: domain.CurrencyUSD,
			amount:   100,
			setup: func(banks *mocks.MockBankRepository, ops *mocks.MockOperationRepository, clock *mocks.MockClock, users *mocks.MockUserRepository) {
				banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
				banks.EXPECT().GetByID(ctx, userA, to.ID).Return(eurOnly, nil)
				clock.EXPECT().Now().Return(now)
				debited := withUSD(from, 9900)
				debited.UpdatedAt = now
				credited := eurOnly
				credited.Balances = []domain.Balance{
					{Currency: domain.CurrencyUSD, Amount: 100},
					{Currency: domain.CurrencyEUR, Amount: 2500},
				}
				credited.UpdatedAt = now
				banks.EXPECT().UpsertBalance(ctx, userA, from.ID, domain.CurrencyUSD, domain.Money(9900), now).Return(debited, nil)
				banks.EXPECT().UpsertBalance(ctx, userA, to.ID, domain.CurrencyUSD, domain.Money(100), now).Return(credited, nil)
				users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)
				after := domain.Money(9900)
				ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationTransfer, 100, from.ID, &after, domain.CurrencyUSD, "2", now)).Return(nil)
			},
			wantFrom: 9900,
			wantTo:   100,
		},
		{
			name:     "missing source currency does not write",
			fromID:   from.ID,
			toID:     to.ID,
			currency: "PLN",
			amount:   100,
			setup: func(banks *mocks.MockBankRepository, _ *mocks.MockOperationRepository, _ *mocks.MockClock, _ *mocks.MockUserRepository) {
				banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
				banks.EXPECT().GetByID(ctx, userA, to.ID).Return(to, nil)
			},
			wantErr: domain.ErrCurrencyNotInBank,
		},
		{
			name:     "same bank",
			fromID:   from.ID,
			toID:     from.ID,
			currency: domain.CurrencyUSD,
			amount:   100,
			wantErr:  domain.ErrSameBank,
		},
		{
			name:     "zero amount",
			fromID:   from.ID,
			toID:     to.ID,
			currency: domain.CurrencyUSD,
			amount:   0,
			wantErr:  domain.ErrInvalidAmount,
		},
		{
			name:     "negative amount",
			fromID:   from.ID,
			toID:     to.ID,
			currency: domain.CurrencyUSD,
			amount:   -1,
			wantErr:  domain.ErrInvalidAmount,
		},
		{
			name:     "unknown from bank",
			fromID:   99,
			toID:     to.ID,
			currency: domain.CurrencyUSD,
			amount:   100,
			setup: func(banks *mocks.MockBankRepository, _ *mocks.MockOperationRepository, _ *mocks.MockClock, _ *mocks.MockUserRepository) {
				banks.EXPECT().GetByID(ctx, userA, to.ID).Return(to, nil)
				banks.EXPECT().GetByID(ctx, userA, int64(99)).Return(domain.Bank{}, domain.ErrBankNotFound)
			},
			wantErr: domain.ErrBankNotFound,
		},
		{
			name:     "unknown to bank",
			fromID:   from.ID,
			toID:     99,
			currency: domain.CurrencyUSD,
			amount:   100,
			setup: func(banks *mocks.MockBankRepository, _ *mocks.MockOperationRepository, _ *mocks.MockClock, _ *mocks.MockUserRepository) {
				banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
				banks.EXPECT().GetByID(ctx, userA, int64(99)).Return(domain.Bank{}, domain.ErrBankNotFound)
			},
			wantErr: domain.ErrBankNotFound,
		},
		{
			name:     "debit overflow rejected",
			fromID:   from.ID,
			toID:     to.ID,
			currency: domain.CurrencyUSD,
			amount:   1,
			setup: func(banks *mocks.MockBankRepository, _ *mocks.MockOperationRepository, _ *mocks.MockClock, _ *mocks.MockUserRepository) {
				start := withUSD(from, math.MinInt64)
				banks.EXPECT().GetByID(ctx, userA, from.ID).Return(start, nil)
				banks.EXPECT().GetByID(ctx, userA, to.ID).Return(to, nil)
			},
			wantErr: domain.ErrInvalidAmount,
		},
		{
			name:     "credit overflow rejected",
			fromID:   from.ID,
			toID:     to.ID,
			currency: domain.CurrencyUSD,
			amount:   1,
			setup: func(banks *mocks.MockBankRepository, _ *mocks.MockOperationRepository, _ *mocks.MockClock, _ *mocks.MockUserRepository) {
				start := withUSD(to, math.MaxInt64)
				banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
				banks.EXPECT().GetByID(ctx, userA, to.ID).Return(start, nil)
			},
			wantErr: domain.ErrInvalidAmount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, banks, ops, clock, users := newBankSvc(t)
			if tt.amount > 0 {
				allowAccess(users, clock, userA)
			}
			if tt.setup != nil {
				tt.setup(banks, ops, clock, users)
			}

			gotFrom, gotTo, err := svc.Transfer(ctx, userA, tt.fromID, tt.toID, tt.currency, tt.currency, tt.amount, 0)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
				require.True(t, ops.AssertNotCalled(t, "Append"))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantFrom, usdAmount(gotFrom))
			require.Equal(t, tt.wantTo, usdAmount(gotTo))
		})
	}
}

func TestTransferLocksBanksByAscendingID(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	low := sampleBank(userA, 1, "Holiday", 10000, true)
	high := sampleBank(userA, 2, "Gifts", 2500, false)
	svc, banks, ops, clock, users := newBankSvc(t)
	allowAccess(users, clock, userA)

	var gotIDs []int64
	banks.EXPECT().GetByID(ctx, userA, low.ID).RunAndReturn(
		func(_ context.Context, _ domain.UserID, id int64) (domain.Bank, error) {
			gotIDs = append(gotIDs, id)
			return low, nil
		})
	banks.EXPECT().GetByID(ctx, userA, high.ID).RunAndReturn(
		func(_ context.Context, _ domain.UserID, id int64) (domain.Bank, error) {
			gotIDs = append(gotIDs, id)
			return high, nil
		})
	clock.EXPECT().Now().Return(now)
	debited := withUSD(high, 0)
	debited.UpdatedAt = now
	credited := withUSD(low, 12500)
	credited.UpdatedAt = now
	banks.EXPECT().UpsertBalance(ctx, userA, high.ID, domain.CurrencyUSD, domain.Money(0), now).Return(debited, nil)
	banks.EXPECT().UpsertBalance(ctx, userA, low.ID, domain.CurrencyUSD, domain.Money(12500), now).Return(credited, nil)
	users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)
	after := domain.Money(0)
	ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationTransfer, 2500, high.ID, &after, domain.CurrencyUSD, "1", now)).Return(nil)

	gotFrom, gotTo, err := svc.Transfer(ctx, userA, high.ID, low.ID, domain.CurrencyUSD, domain.CurrencyUSD, 2500, 0)
	require.NoError(t, err)
	require.Equal(t, []int64{low.ID, high.ID}, gotIDs)
	require.Equal(t, domain.Money(0), usdAmount(gotFrom))
	require.Equal(t, domain.Money(12500), usdAmount(gotTo))
}

func TestUpdateBank(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	holiday := sampleBank(userA, 1, "Holiday", 10000, true)
	gifts := sampleBank(userA, 2, "Gifts", 2500, false)
	name := "Trips"
	include := false

	tests := []struct {
		name    string
		bankID  int64
		newName *string
		include *bool
		setup   func(*mocks.MockBankRepository, *mocks.MockOperationRepository, *mocks.MockClock)
		want    domain.Bank
		wantErr error
	}{
		{
			name:    "renames and toggles in one write",
			bankID:  holiday.ID,
			newName: &name,
			include: &include,
			setup: func(banks *mocks.MockBankRepository, ops *mocks.MockOperationRepository, clock *mocks.MockClock) {
				banks.EXPECT().GetByID(ctx, userA, holiday.ID).Return(holiday, nil)
				banks.EXPECT().GetByName(ctx, userA, "Trips").Return(domain.Bank{}, domain.ErrBankNotFound)
				clock.EXPECT().Now().Return(now)
				updated := holiday
				updated.Name = "Trips"
				updated.IncludeInTotal = false
				updated.UpdatedAt = now
				banks.EXPECT().Update(ctx, userA, updated).Return(updated, nil)
				ops.EXPECT().Append(ctx, matchOp(userA, domain.OperationRename, 0, holiday.ID, nil, "", "Holiday -> Trips", now)).Return(nil)
			},
			want: func() domain.Bank {
				updated := holiday
				updated.Name = "Trips"
				updated.IncludeInTotal = false
				updated.UpdatedAt = now
				return updated
			}(),
		},
		{
			name:    "name taken by another bank",
			bankID:  holiday.ID,
			newName: ptrName("gifts"),
			include: &include,
			setup: func(banks *mocks.MockBankRepository, _ *mocks.MockOperationRepository, _ *mocks.MockClock) {
				banks.EXPECT().GetByID(ctx, userA, holiday.ID).Return(holiday, nil)
				banks.EXPECT().GetByName(ctx, userA, "gifts").Return(gifts, nil)
			},
			wantErr: domain.ErrBankNameTaken,
		},
		{
			name:    "unknown bank",
			bankID:  99,
			include: &include,
			setup: func(banks *mocks.MockBankRepository, _ *mocks.MockOperationRepository, _ *mocks.MockClock) {
				banks.EXPECT().GetByID(ctx, userA, int64(99)).Return(domain.Bank{}, domain.ErrBankNotFound)
			},
			wantErr: domain.ErrBankNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, banks, ops, clock, users := newBankSvc(t)
			allowAccess(users, clock, userA)
			tt.setup(banks, ops, clock)

			got, err := svc.UpdateBank(ctx, userA, tt.bankID, tt.newName, tt.include)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.True(t, banks.AssertNotCalled(t, "Update"))
				require.True(t, ops.AssertNotCalled(t, "Append"))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func ptrName(name string) *string {
	return &name
}

func TestToggleUnknownBank(t *testing.T) {
	svc, banks, _, clock, users := newBankSvc(t)
	ctx := context.Background()
	allowAccess(users, clock, userA)
	banks.EXPECT().GetByID(ctx, userA, int64(99)).Return(domain.Bank{}, domain.ErrBankNotFound)

	_, err := svc.Toggle(ctx, userA, 99)
	require.ErrorIs(t, err, domain.ErrBankNotFound)
	require.True(t, banks.AssertNotCalled(t, "Update"))
}

func TestBanksIsolatedByUser(t *testing.T) {
	ctx := context.Background()
	a := sampleBank(userA, 1, "Holiday", 10000, true)
	b := sampleBank(userB, 2, "Holiday", 2500, false)

	tests := []struct {
		name   string
		access bool
		setup  func(*mocks.MockBankRepository)
		run    func(*testing.T, *Service)
	}{
		{
			name: "list does not leak",
			setup: func(banks *mocks.MockBankRepository) {
				banks.EXPECT().List(ctx, userB).Return([]domain.Bank{b}, nil)
			},
			run: func(t *testing.T, svc *Service) {
				list, err := svc.List(ctx, userB)
				require.NoError(t, err)
				require.Equal(t, []domain.Bank{b}, list)
			},
		},
		{
			name: "cannot get other user's bank",
			setup: func(banks *mocks.MockBankRepository) {
				banks.EXPECT().GetByID(ctx, userB, a.ID).Return(domain.Bank{}, domain.ErrBankNotFound)
			},
			run: func(t *testing.T, svc *Service) {
				_, err := svc.Get(ctx, userB, a.ID)
				require.ErrorIs(t, err, domain.ErrBankNotFound)
			},
		},
		{
			name: "cannot add to other user's bank",
			setup: func(banks *mocks.MockBankRepository) {
				banks.EXPECT().GetByID(ctx, userB, a.ID).Return(domain.Bank{}, domain.ErrBankNotFound)
			},
			run: func(t *testing.T, svc *Service) {
				_, err := svc.Add(ctx, userB, a.ID, domain.CurrencyUSD, 1)
				require.ErrorIs(t, err, domain.ErrBankNotFound)
			},
		},
		{
			name:   "cannot delete other user's bank",
			access: true,
			setup: func(banks *mocks.MockBankRepository) {
				banks.EXPECT().GetByID(ctx, userB, a.ID).Return(domain.Bank{}, domain.ErrBankNotFound)
			},
			run: func(t *testing.T, svc *Service) {
				err := svc.Delete(ctx, userB, a.ID)
				require.ErrorIs(t, err, domain.ErrBankNotFound)
			},
		},
		{
			name:   "cannot rename other user's bank",
			access: true,
			setup: func(banks *mocks.MockBankRepository) {
				banks.EXPECT().GetByID(ctx, userB, a.ID).Return(domain.Bank{}, domain.ErrBankNotFound)
			},
			run: func(t *testing.T, svc *Service) {
				_, err := svc.Rename(ctx, userB, a.ID, "Trips")
				require.ErrorIs(t, err, domain.ErrBankNotFound)
			},
		},
		{
			name:   "cannot transfer other user's bank",
			access: true,
			setup: func(banks *mocks.MockBankRepository) {
				banks.EXPECT().GetByID(ctx, userB, a.ID).Return(domain.Bank{}, domain.ErrBankNotFound)
			},
			run: func(t *testing.T, svc *Service) {
				_, _, err := svc.Transfer(ctx, userB, a.ID, b.ID, domain.CurrencyUSD, domain.CurrencyUSD, 100, 0)
				require.ErrorIs(t, err, domain.ErrBankNotFound)
			},
		},
		{
			name: "totals are per user",
			setup: func(banks *mocks.MockBankRepository) {
				banks.EXPECT().TotalIncluded(ctx, userA).Return([]domain.CurrencyTotal{{
					Currency: domain.CurrencyUSD, Amount: usdAmount(a),
				}}, nil)
				banks.EXPECT().TotalIncluded(ctx, userB).Return(nil, nil)
			},
			run: func(t *testing.T, svc *Service) {
				totalA, err := svc.Total(ctx, userA)
				require.NoError(t, err)
				totalB, err := svc.Total(ctx, userB)
				require.NoError(t, err)
				require.Equal(t, []domain.CurrencyTotal{{Currency: domain.CurrencyUSD, Amount: usdAmount(a)}}, totalA)
				require.Equal(t, usdZero, totalB)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, banks, _, clock, users := newBankSvc(t)
			if tt.access {
				allowAccess(users, clock, userB)
			}
			tt.setup(banks)
			tt.run(t, svc)
		})
	}
}

func TestTotalGroupsByCurrency(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		rows []domain.CurrencyTotal
		want []domain.CurrencyTotal
	}{
		{
			name: "usd and uah sums stay per code",
			rows: []domain.CurrencyTotal{
				{Currency: "UAH", Amount: 2500},
				{Currency: domain.CurrencyUSD, Amount: 15000},
			},
			want: []domain.CurrencyTotal{
				{Currency: domain.CurrencyUSD, Amount: 15000},
				{Currency: "UAH", Amount: 2500},
			},
		},
		{
			name: "excluded banks are absent",
			rows: []domain.CurrencyTotal{{Currency: domain.CurrencyUSD, Amount: 10000}},
			want: []domain.CurrencyTotal{{Currency: domain.CurrencyUSD, Amount: 10000}},
		},
		{
			name: "zero sum still appears",
			rows: []domain.CurrencyTotal{{Currency: domain.CurrencyEUR, Amount: 0}},
			want: []domain.CurrencyTotal{{Currency: domain.CurrencyEUR, Amount: 0}},
		},
		{
			name: "no included banks",
			want: usdZero,
		},
		{
			name: "sort usd eur usdt then alpha",
			rows: []domain.CurrencyTotal{
				{Currency: "ZAR", Amount: 1},
				{Currency: domain.CurrencyUSDT, Amount: 2},
				{Currency: "GBP", Amount: 3},
				{Currency: domain.CurrencyEUR, Amount: 4},
				{Currency: domain.CurrencyUSD, Amount: 5},
			},
			want: []domain.CurrencyTotal{
				{Currency: domain.CurrencyUSD, Amount: 5},
				{Currency: domain.CurrencyEUR, Amount: 4},
				{Currency: domain.CurrencyUSDT, Amount: 2},
				{Currency: "GBP", Amount: 3},
				{Currency: "ZAR", Amount: 1},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, banks, _, _, _ := newBankSvc(t)
			banks.EXPECT().TotalIncluded(ctx, userA).Return(tt.rows, nil)
			got, err := svc.Total(ctx, userA)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func applyMoneyOp(
	ctx context.Context,
	svc *Service,
	user domain.UserID,
	id int64,
	op string,
	currency string,
	amount domain.Money,
) (domain.Bank, error) {
	switch op {
	case domain.CommandAdd:
		return svc.Add(ctx, user, id, currency, amount)
	case domain.CommandSpend:
		return svc.Spend(ctx, user, id, currency, amount)
	case domain.CommandSet:
		return svc.Set(ctx, user, id, currency, amount)
	default:
		return domain.Bank{}, errors.New("unknown op")
	}
}

func moneyOpType(op string) domain.OperationType {
	switch op {
	case domain.CommandAdd:
		return domain.OperationAdd
	case domain.CommandSpend:
		return domain.OperationSpend
	default:
		return domain.OperationSet
	}
}
