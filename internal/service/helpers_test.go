package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"finbot/internal/domain"
	"finbot/internal/service/mocks"
)

const (
	userA domain.UserID = 1
	userB domain.UserID = 2
)

var usdZero = []domain.CurrencyTotal{{Currency: domain.CurrencyUSD, Amount: 0}}

func fixedNow() time.Time {
	return time.Date(2026, time.September, 6, 12, 0, 0, 0, time.UTC)
}

func allowAccess(users *mocks.MockUserRepository, clock *mocks.MockClock, userID domain.UserID) {
	users.EXPECT().Get(mock.Anything, userID).Return(domain.User{
		TelegramID:   userID,
		Plan:         domain.PlanTrial,
		TrialEndsAt:  fixedNow().Add(168 * time.Hour),
		Locale:       domain.LocaleEN,
		LastCurrency: domain.CurrencyUSD,
	}, nil)
	clock.EXPECT().Now().Return(fixedNow())
}

func newBankSvc(t *testing.T) (*Service, *mocks.MockBankRepository, *mocks.MockOperationRepository, *mocks.MockClock, *mocks.MockUserRepository) {
	t.Helper()
	banks := mocks.NewMockBankRepository(t)
	users := mocks.NewMockUserRepository(t)
	ops := mocks.NewMockOperationRepository(t)
	clock := mocks.NewMockClock(t)
	automations := mocks.NewMockAutomationRepository(t)
	return New(
		banks, automations, users, ops, passthroughTx(t), clock, testCfg(168*time.Hour, "USD"), nil,
	), banks, ops, clock, users
}

func testCfg(trial time.Duration, currency string) Config {
	return Config{
		Trial:   TrialConfig{Duration: trial.String()},
		Default: DefaultConfig{Currency: currency},
	}
}

func passthroughTx(t *testing.T) *mocks.MockTransactor {
	t.Helper()
	tx := mocks.NewMockTransactor(t)
	tx.EXPECT().InTx(mock.Anything, mock.Anything).RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
		return fn(ctx)
	}).Maybe()
	return tx
}

func sampleBank(user domain.UserID, id int64, name string, bal domain.Money, include bool) domain.Bank {
	now := fixedNow()
	return domain.Bank{
		ID:             id,
		UserID:         user,
		Name:           name,
		Balances:       []domain.Balance{{Currency: domain.CurrencyUSD, Amount: bal}},
		IncludeInTotal: include,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func bareBank(user domain.UserID, id int64, name string, include bool) domain.Bank {
	now := fixedNow()
	return domain.Bank{
		ID:             id,
		UserID:         user,
		Name:           name,
		IncludeInTotal: include,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func withUSD(bank domain.Bank, amount domain.Money) domain.Bank {
	bank.Balances = []domain.Balance{{Currency: domain.CurrencyUSD, Amount: amount}}
	return bank
}

func usdAmount(bank domain.Bank) domain.Money {
	amount, _ := bank.Amount(domain.CurrencyUSD)
	return amount
}

func matchOp(
	user domain.UserID,
	typ domain.OperationType,
	amount domain.Money,
	bankID int64,
	after *domain.Money,
	currency string,
	meta string,
	at time.Time,
) any {
	return mock.MatchedBy(func(op domain.Operation) bool {
		if op.UserID != user || op.Type != typ || op.Amount != amount || op.Currency != currency || op.Meta != meta || !op.CreatedAt.Equal(at) {
			return false
		}
		if op.DestCurrency != "" || op.DestAmount != nil || op.FXRate != "" {
			return false
		}
		if op.BankID == nil || *op.BankID != bankID {
			return false
		}
		if after == nil {
			return op.BalanceAfter == nil
		}
		return op.BalanceAfter != nil && *op.BalanceAfter == *after
	})
}
