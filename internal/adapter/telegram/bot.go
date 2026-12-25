package telegram

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"finbot/internal/domain"
)

const pollTimeout = time.Minute

type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

type Notifier interface {
	Notify(ctx context.Context, userID domain.UserID, message string) error
}

type Service interface {
	UpsertUser(ctx context.Context, userID domain.UserID, username string) (domain.User, error)
	SetReferredByIfEmpty(ctx context.Context, userID, referredBy domain.UserID) error
	SetLocale(ctx context.Context, userID domain.UserID, locale string) error
	GetByName(ctx context.Context, userID domain.UserID, name string) (domain.Bank, error)
	Get(ctx context.Context, userID domain.UserID, bankID int64) (domain.Bank, error)
	List(ctx context.Context, userID domain.UserID) ([]domain.Bank, error)
	CreateBank(
		ctx context.Context,
		userID domain.UserID,
		name string,
		includeInTotal bool,
		currency string,
	) (domain.Bank, error)
	LastCurrency(ctx context.Context, userID domain.UserID) (string, error)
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
	All(ctx context.Context, userID domain.UserID) ([]domain.Bank, []domain.CurrencyTotal, error)
	Toggle(ctx context.Context, userID domain.UserID, bankID int64) (domain.Bank, error)
	Rename(ctx context.Context, userID domain.UserID, bankID int64, newName string) (domain.Bank, error)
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
	GetAutomationByName(ctx context.Context, userID domain.UserID, name string) (domain.Automation, error)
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

var _ HTTPClient = (*http.Client)(nil)
var _ Notifier = (*Bot)(nil)

type Bot struct {
	inner   *bot.Bot
	svc     Service
	cache   Cache
	notify  Notifier
	adminID domain.UserID
	pending *PendingCommands
	fsmTTL  time.Duration
	webURL  string
}

func New(cfg Config, svc Service, cache Cache, client HTTPClient, opts ...bot.Option) (*Bot, error) {
	if err := cfg.ValidateWithContext(context.Background()); err != nil {
		return nil, err
	}
	cfg.Token = strings.TrimSpace(cfg.Token)
	if svc == nil {
		return nil, fmt.Errorf("service is required")
	}
	if cache == nil {
		return nil, fmt.Errorf("cache is required")
	}
	if client == nil {
		return nil, fmt.Errorf("http client is required")
	}

	ttl, err := cfg.SessionTTL()
	if err != nil {
		return nil, fmt.Errorf("bot ttl: %w", err)
	}

	h := &Bot{svc: svc, cache: cache, pending: newPendingCommands(), fsmTTL: ttl, webURL: cfg.WebURL}
	defaults := []bot.Option{
		bot.WithErrorsHandler(func(err error) {
			slog.Error("telegram", slog.Any("err", err))
		}),
		bot.WithHTTPClient(pollTimeout, client),
		bot.WithMiddlewares(h.pending.middleware(), activityMiddleware(svc)),
		bot.WithDefaultHandler(h.handlePendingInput),
		bot.WithWorkers(1),
		bot.WithNotAsyncHandlers(), // enqueue stays on the poll worker; drain still runs per-user FIFO
	}
	inner, err := bot.New(cfg.Token, append(defaults, opts...)...)
	if err != nil {
		return nil, fmt.Errorf("init telegram bot: %w", err)
	}
	h.inner = inner
	h.registerHandlers()
	if err := h.registerMenuCommands(context.Background()); err != nil {
		return nil, fmt.Errorf("register telegram commands: %w", err)
	}
	h.setDefaultMenuButton(context.Background())
	return h, nil
}

func (b *Bot) Start(ctx context.Context) {
	slog.Info("telegram long polling started")
	b.inner.Start(ctx)
	slog.Info("telegram long polling stopped")
}

func (b *Bot) ProcessUpdate(ctx context.Context, update *models.Update) {
	b.inner.ProcessUpdate(ctx, update)
	from := sender(update)
	if from == nil || from.IsBot || from.ID == 0 {
		return
	}
	b.pending.wait(from.ID)
}

func (b *Bot) SetAdmin(id domain.UserID, n Notifier) {
	b.adminID = id
	b.notify = n
}

func (b *Bot) Notify(ctx context.Context, userID domain.UserID, message string) error {
	_, err := b.inner.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: int64(userID),
		Text:   message,
	})
	if err != nil {
		return fmt.Errorf("notify telegram user: %w", err)
	}
	return nil
}
