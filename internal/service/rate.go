package service

import (
	"context"
	"errors"

	"finbot/internal/domain"
)

// ErrRateUnavailable is a missing, non-positive, or unparsable rate, or a fetch with no cached table.
var ErrRateUnavailable = errors.New("exchange rate unavailable")

type RateProvider interface {
	Quote(ctx context.Context, from, to string) (domain.RateQuote, error)
}
