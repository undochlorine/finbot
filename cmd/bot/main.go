package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"finbot/internal/adapter/clock"
	"finbot/internal/adapter/fx"
	"finbot/internal/adapter/postgres"
	"finbot/internal/adapter/rediscache"
	"finbot/internal/adapter/telegram"
	"finbot/internal/config"
	"finbot/internal/domain"
	"finbot/internal/inactivity"
	"finbot/internal/release"
	"finbot/internal/service"
)

const telegramHTTPTimeout = time.Minute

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
	users := postgres.NewUserRepository(db)
	rates, err := fx.New(cfg.FX, cache, &http.Client{})
	if err != nil {
		return fmt.Errorf("fx: %w", err)
	}
	svc := service.New(
		postgres.NewBankRepository(db),
		postgres.NewAutomationRepository(db),
		users,
		postgres.NewOperationRepository(db),
		postgres.NewTransactor(db),
		clk,
		cfg.Service,
		rates,
	)

	botCfg := cfg.Bot
	botCfg.WebURL = cfg.Web.URL
	b, err := telegram.New(
		botCfg,
		svc,
		cache,
		&http.Client{Timeout: telegramHTTPTimeout},
	)
	if err != nil {
		return fmt.Errorf("telegram: %w", err)
	}
	if cfg.Admin.ID != 0 {
		b.SetAdmin(domain.UserID(cfg.Admin.ID), b)
	}
	go release.Broadcast(ctx, users, b, cfg.Release.Note)

	ttl, err := cfg.Inactivity.Parsed()
	if err != nil {
		return fmt.Errorf("inactivity ttl: %w", err)
	}
	every, err := cfg.Inactivity.ParsedInterval()
	if err != nil {
		return fmt.Errorf("inactivity interval: %w", err)
	}
	go inactivity.New(users, cache, b, clk, ttl).Start(ctx, every)

	b.Start(ctx)
	return nil
}
