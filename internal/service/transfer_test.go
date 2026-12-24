package service

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"finbot/internal/domain"
	"finbot/internal/service/mocks"
)

func TestTransferSameCurrencyDoesNotQuote(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	from := sampleBank(userA, 1, "Holiday", 10000, true)
	to := sampleBank(userA, 2, "Gifts", 2500, false)
	svc, banks, ops, clock, users, rates := newFXSvc(t)
	allowAccess(users, clock, userA)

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

	gotFrom, gotTo, err := svc.Transfer(ctx, userA, from.ID, to.ID, domain.CurrencyUSD, domain.CurrencyUSD, 2500, 0)
	require.NoError(t, err)
	require.Equal(t, domain.Money(7500), usdAmount(gotFrom))
	require.Equal(t, domain.Money(5000), usdAmount(gotTo))
	rates.AssertNotCalled(t, "Quote")
}

func TestTransferFX(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	from := sampleBank(userA, 1, "Holiday", 10000, true)
	to := sampleBank(userA, 2, "Gifts", 0, false)
	to.Balances = []domain.Balance{{Currency: domain.CurrencyEUR, Amount: 0}}
	rate30 := big.NewRat(30, 1)

	t.Run("two banks", func(t *testing.T) {
		svc, banks, ops, clock, users, rates := newFXSvc(t)
		allowAccess(users, clock, userA)
		rates.EXPECT().Quote(ctx, domain.CurrencyUSD, "UAH").Return(domain.RateQuote{
			From: domain.CurrencyUSD, To: "UAH", DestPerSource: rate30,
		}, nil).Once()
		banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
		banks.EXPECT().GetByID(ctx, userA, to.ID).Return(to, nil)
		clock.EXPECT().Now().Return(now)
		debited := withUSD(from, 9900)
		debited.UpdatedAt = now
		credited := to
		credited.Balances = []domain.Balance{
			{Currency: domain.CurrencyEUR, Amount: 0},
			{Currency: "UAH", Amount: 3000},
		}
		credited.UpdatedAt = now
		banks.EXPECT().UpsertBalance(ctx, userA, from.ID, domain.CurrencyUSD, domain.Money(9900), now).Return(debited, nil)
		banks.EXPECT().UpsertBalance(ctx, userA, to.ID, "UAH", domain.Money(3000), now).Return(credited, nil)
		users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)
		after := domain.Money(9900)
		dest := domain.Money(3000)
		ops.EXPECT().Append(ctx, matchFXOp(from.ID, "2", domain.CurrencyUSD, "UAH", 100, &after, &dest, "30", now)).Return(nil)

		gotFrom, gotTo, err := svc.Transfer(ctx, userA, from.ID, to.ID, domain.CurrencyUSD, "UAH", 100, 3000)
		require.NoError(t, err)
		require.Equal(t, domain.Money(9900), usdAmount(gotFrom))
		got, ok := gotTo.Amount("UAH")
		require.True(t, ok)
		require.Equal(t, domain.Money(3000), got)
	})

	t.Run("same bank", func(t *testing.T) {
		svc, banks, ops, clock, users, rates := newFXSvc(t)
		allowAccess(users, clock, userA)
		rates.EXPECT().Quote(ctx, domain.CurrencyUSD, "PLN").Return(domain.RateQuote{
			From: domain.CurrencyUSD, To: "PLN", DestPerSource: big.NewRat(4, 1),
		}, nil).Once()
		banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil).Once()
		clock.EXPECT().Now().Return(now)
		debited := withUSD(from, 9900)
		debited.UpdatedAt = now
		credited := from
		credited.Balances = []domain.Balance{
			{Currency: domain.CurrencyUSD, Amount: 9900},
			{Currency: "PLN", Amount: 400},
		}
		credited.UpdatedAt = now
		banks.EXPECT().UpsertBalance(ctx, userA, from.ID, domain.CurrencyUSD, domain.Money(9900), now).Return(debited, nil)
		banks.EXPECT().UpsertBalance(ctx, userA, from.ID, "PLN", domain.Money(400), now).Return(credited, nil)
		users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)
		after := domain.Money(9900)
		dest := domain.Money(400)
		ops.EXPECT().Append(ctx, matchFXOp(from.ID, "1", domain.CurrencyUSD, "PLN", 100, &after, &dest, "4", now)).Return(nil)

		gotFrom, gotTo, err := svc.Transfer(ctx, userA, from.ID, from.ID, domain.CurrencyUSD, "PLN", 100, 400)
		require.NoError(t, err)
		require.Equal(t, from.ID, gotFrom.ID)
		require.Equal(t, from.ID, gotTo.ID)
		pln, ok := gotTo.Amount("PLN")
		require.True(t, ok)
		require.Equal(t, domain.Money(400), pln)
	})

	t.Run("same bank and currency", func(t *testing.T) {
		svc, banks, _, clock, users, rates := newFXSvc(t)
		allowAccess(users, clock, userA)
		_, _, err := svc.Transfer(ctx, userA, from.ID, from.ID, domain.CurrencyUSD, domain.CurrencyUSD, 100, 0)
		require.ErrorIs(t, err, domain.ErrSameBank)
		banks.AssertNotCalled(t, "UpsertBalance")
		rates.AssertNotCalled(t, "Quote")
	})

	t.Run("provider error leaves balances", func(t *testing.T) {
		svc, banks, ops, clock, users, rates := newFXSvc(t)
		allowAccess(users, clock, userA)
		banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
		banks.EXPECT().GetByID(ctx, userA, to.ID).Return(to, nil)
		rates.EXPECT().Quote(ctx, domain.CurrencyUSD, "UAH").Return(domain.RateQuote{}, ErrRateUnavailable)
		_, _, err := svc.Transfer(ctx, userA, from.ID, to.ID, domain.CurrencyUSD, "UAH", 100, 3000)
		require.ErrorIs(t, err, ErrRateUnavailable)
		banks.AssertNotCalled(t, "UpsertBalance")
		ops.AssertNotCalled(t, "Append")
	})

	t.Run("quote moved does not write", func(t *testing.T) {
		svc, banks, ops, clock, users, rates := newFXSvc(t)
		allowAccess(users, clock, userA)
		banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
		banks.EXPECT().GetByID(ctx, userA, to.ID).Return(to, nil)
		rates.EXPECT().Quote(ctx, domain.CurrencyUSD, "UAH").Return(domain.RateQuote{
			From: domain.CurrencyUSD, To: "UAH", DestPerSource: rate30,
		}, nil).Once()
		_, _, err := svc.Transfer(ctx, userA, from.ID, to.ID, domain.CurrencyUSD, "UAH", 100, 1)
		var moved *domain.QuoteMovedError
		require.ErrorAs(t, err, &moved)
		require.Equal(t, domain.Money(3000), moved.DestCents)
		require.Equal(t, "30", moved.RateLabel)
		banks.AssertNotCalled(t, "UpsertBalance")
		ops.AssertNotCalled(t, "Append")
	})

	t.Run("zero dest writes nothing", func(t *testing.T) {
		svc, banks, ops, clock, users, rates := newFXSvc(t)
		allowAccess(users, clock, userA)
		banks.EXPECT().GetByID(ctx, userA, from.ID).Return(from, nil)
		banks.EXPECT().GetByID(ctx, userA, to.ID).Return(to, nil)
		rates.EXPECT().Quote(ctx, domain.CurrencyUSD, "UAH").Return(domain.RateQuote{
			From: domain.CurrencyUSD, To: "UAH", DestPerSource: big.NewRat(1, 1000),
		}, nil)
		_, _, err := svc.Transfer(ctx, userA, from.ID, to.ID, domain.CurrencyUSD, "UAH", 1, 0)
		require.ErrorIs(t, err, domain.ErrConvertedAmountZero)
		banks.AssertNotCalled(t, "UpsertBalance")
		ops.AssertNotCalled(t, "Append")
	})
}

func newFXSvc(t *testing.T) (
	*Service,
	*mocks.MockBankRepository,
	*mocks.MockOperationRepository,
	*mocks.MockClock,
	*mocks.MockUserRepository,
	*mocks.MockRateProvider,
) {
	t.Helper()
	banks := mocks.NewMockBankRepository(t)
	users := mocks.NewMockUserRepository(t)
	ops := mocks.NewMockOperationRepository(t)
	clock := mocks.NewMockClock(t)
	rates := mocks.NewMockRateProvider(t)
	svc := New(
		banks, mocks.NewMockAutomationRepository(t), users, ops, passthroughTx(t), clock,
		testCfg(168*time.Hour, domain.CurrencyUSD), rates,
	)
	return svc, banks, ops, clock, users, rates
}

func matchFXOp(
	bankID int64,
	meta, source, dest string,
	amount domain.Money,
	after, destAmount *domain.Money,
	fxRate string,
	at time.Time,
) any {
	return mock.MatchedBy(func(op domain.Operation) bool {
		if op.Type != domain.OperationTransfer || op.Amount != amount || op.Currency != source || op.Meta != meta {
			return false
		}
		if op.BankID == nil || *op.BankID != bankID || !op.CreatedAt.Equal(at) {
			return false
		}
		if op.DestCurrency != dest || op.FXRate != fxRate {
			return false
		}
		if after == nil || op.BalanceAfter == nil || *op.BalanceAfter != *after {
			return false
		}
		return destAmount != nil && op.DestAmount != nil && *op.DestAmount == *destAmount
	})
}
