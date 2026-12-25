package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"finbot/internal/adapter/clock"
	"finbot/internal/adapter/fx"
	"finbot/internal/adapter/httpapi"
	"finbot/internal/adapter/postgres"
	"finbot/internal/adapter/rediscache"
	"finbot/internal/config"
	"finbot/internal/domain"
	"finbot/internal/service"
)

const (
	shutdownTimeout   = 10 * time.Second
	notifyHTTPTimeout = 15 * time.Second
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 60 * time.Second
	idleTimeout       = 90 * time.Second
)

func main() {
	os.Exit(runMain())
}

func runMain() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		return 1
	}
	return 0
}

func run(ctx context.Context) error {
	cfg, err := config.ParseConfig(ctx)
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.Log.SlogLevel()})))

	db, err := postgres.Open(ctx, cfg.Postgres.URL)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer func() {
		if cerr := db.Close(); cerr != nil {
			slog.Error("close postgres", slog.Any("err", cerr))
		}
	}()

	cache, err := rediscache.Open(ctx, cfg.Redis.URL, "")
	if err != nil {
		return fmt.Errorf("redis: %w", err)
	}
	defer func() {
		if cerr := cache.Close(); cerr != nil {
			slog.Error("close redis", slog.Any("err", cerr))
		}
	}()

	clk := clock.New()
	rates, err := fx.New(cfg.FX, cache, &http.Client{})
	if err != nil {
		return fmt.Errorf("fx: %w", err)
	}
	svc := service.New(
		postgres.NewBankRepository(db),
		postgres.NewAutomationRepository(db),
		postgres.NewUserRepository(db),
		postgres.NewOperationRepository(db),
		postgres.NewTransactor(db),
		clk,
		cfg.Service,
		rates,
	)

	authTTL, err := cfg.WebApp.ParsedAuthTTL()
	if err != nil {
		return fmt.Errorf("webapp auth ttl: %w", err)
	}
	idemTTL, err := cfg.WebApp.ParsedIdempotencyTTL()
	if err != nil {
		return fmt.Errorf("webapp idempotency ttl: %w", err)
	}

	var notify httpapi.Notifier
	if cfg.Admin.ID != 0 {
		notify = httpapi.NewBotNotifier(cfg.Bot.Token, &http.Client{Timeout: notifyHTTPTimeout})
	}

	api, err := httpapi.New(httpapi.Options{
		Token:          cfg.Bot.Token,
		AuthTTL:        authTTL,
		IdempotencyTTL: idemTTL,
		AdminID:        domain.UserID(cfg.Admin.ID),
		Service:        svc,
		Cache:          cache,
		Clock:          clk,
		Notifier:       notify,
	})
	if err != nil {
		return fmt.Errorf("http api: %w", err)
	}

	addr := cfg.HTTP.BindAddr(os.Getenv("PORT"))
	srv := &http.Server{
		Addr:              addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("http listen", slog.String("addr", addr), slog.String("public_url", cfg.Web.URL))
		if serveErr := srv.ListenAndServe(); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("http shutdown: %w", err)
		}
		return nil
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("http serve: %w", err)
		}
		return nil
	}
}
