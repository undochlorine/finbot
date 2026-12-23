package service

import (
	"context"
	"time"

	"finbot/internal/domain"
)

type Service struct {
	banks         BankRepository
	automations   AutomationRepository
	users         UserRepository
	ops           OperationRepository
	tx            Transactor
	clock         Clock
	rates         RateProvider
	trialDuration time.Duration
}

func New(
	banks BankRepository,
	automations AutomationRepository,
	users UserRepository,
	ops OperationRepository,
	tx Transactor,
	clock Clock,
	cfg Config,
	rates RateProvider,
) *Service {
	trial, err := cfg.Trial.Parsed()
	if err != nil {
		trial = 0
	}
	return &Service{
		banks:         banks,
		automations:   automations,
		users:         users,
		ops:           ops,
		tx:            tx,
		clock:         clock,
		rates:         rates,
		trialDuration: trial,
	}
}

type OperationRepository interface {
	Append(ctx context.Context, op domain.Operation) error
}

type Transactor interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}
