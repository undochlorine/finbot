package service

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"finbot/internal/domain"
)

// ErrRateUnavailable is a missing, non-positive, or unparsable rate, or a fetch with no cached table.
var ErrRateUnavailable = errors.New("exchange rate unavailable")

type RateProvider interface {
	Quote(ctx context.Context, from, to string) (domain.RateQuote, error)
}

func (s *Service) quoteRate(ctx context.Context, source, dest string) (*big.Rat, error) {
	if s.rates == nil {
		return nil, fmt.Errorf("quote: %w", ErrRateUnavailable)
	}
	got, err := s.rates.Quote(ctx, source, dest)
	if err != nil {
		if errors.Is(err, ErrRateUnavailable) {
			return nil, fmt.Errorf("quote: %w", err)
		}
		return nil, fmt.Errorf("quote: %w", errors.Join(ErrRateUnavailable, err))
	}
	if got.DestPerSource == nil || got.DestPerSource.Sign() <= 0 {
		return nil, fmt.Errorf("quote: %w", ErrRateUnavailable)
	}
	return got.DestPerSource, nil
}
