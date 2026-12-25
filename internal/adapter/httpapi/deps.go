package httpapi

import (
	"context"
	"time"

	"finbot/internal/domain"
)

type Service interface {
	UpsertUser(ctx context.Context, userID domain.UserID, username string) (domain.User, error)
	Profile(ctx context.Context, userID domain.UserID) (domain.Profile, error)
	SetLocale(ctx context.Context, userID domain.UserID, locale string) error
	Get(ctx context.Context, userID domain.UserID, bankID int64) (domain.Bank, error)
	List(ctx context.Context, userID domain.UserID) ([]domain.Bank, error)
	CreateBank(
		ctx context.Context,
		userID domain.UserID,
		name string,
		includeInTotal bool,
		currency string,
	) (domain.Bank, error)
	Add(
		ctx context.Context, userID domain.UserID, bankID int64, currency string, amount domain.Money,
	) (domain.Bank, error)
	Spend(
		ctx context.Context, userID domain.UserID, bankID int64, currency string, amount domain.Money,
	) (domain.Bank, error)
	Set(
		ctx context.Context, userID domain.UserID, bankID int64, currency string, amount domain.Money,
	) (domain.Bank, error)
	Delete(ctx context.Context, userID domain.UserID, bankID int64) error
	Total(ctx context.Context, userID domain.UserID) ([]domain.CurrencyTotal, error)
	Toggle(ctx context.Context, userID domain.UserID, bankID int64) (domain.Bank, error)
	Rename(ctx context.Context, userID domain.UserID, bankID int64, newName string) (domain.Bank, error)
	UpdateBank(
		ctx context.Context,
		userID domain.UserID,
		bankID int64,
		name *string,
		includeInTotal *bool,
	) (domain.Bank, error)
	Convert(
		ctx context.Context, sourceCurrency, destCurrency string, amount domain.Money,
	) (domain.Money, string, error)
	Transfer(
		ctx context.Context,
		userID domain.UserID,
		fromID, toID int64,
		sourceCurrency, destCurrency string,
		amount, confirmedDest domain.Money,
	) (domain.Bank, domain.Bank, error)
	CreateAutomation(
		ctx context.Context,
		userID domain.UserID,
		name string,
		steps []domain.AutomationStep,
	) (domain.Automation, error)
	ResetAutomation(
		ctx context.Context,
		userID domain.UserID,
		automationID int64,
		steps []domain.AutomationStep,
	) (domain.Automation, error)
	DeleteAutomation(ctx context.Context, userID domain.UserID, automationID int64) error
	GetAutomation(ctx context.Context, userID domain.UserID, automationID int64) (domain.Automation, error)
	ListAutomations(ctx context.Context, userID domain.UserID) ([]domain.Automation, error)
	Run(
		ctx context.Context,
		userID domain.UserID,
		automationID int64,
	) (domain.Automation, []domain.AutomationResult, error)
	PreviewFill(
		ctx context.Context,
		userID domain.UserID,
		bankID int64,
		currency string,
		cap domain.Money,
	) (domain.Money, domain.Money, error)
}

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	SetNX(ctx context.Context, key string, value []byte, ttl time.Duration) (bool, error)
}

type Clock interface {
	Now() time.Time
}

type Notifier interface {
	Notify(ctx context.Context, userID domain.UserID, message string) error
}
