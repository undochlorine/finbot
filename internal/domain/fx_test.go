package domain

import (
	"math"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConvertCents(t *testing.T) {
	tests := []struct {
		name    string
		cents   int64
		rate    *big.Rat
		want    int64
		wantErr error
	}{
		{name: "hundred cents at thirty", cents: 100, rate: big.NewRat(30, 1), want: 3000},
		{name: "one cent at three halves", cents: 1, rate: big.NewRat(3, 2), want: 2},
		{name: "one cent at one thousandth", cents: 1, rate: big.NewRat(1, 1000), wantErr: ErrConvertedAmountZero},
		{name: "negative half away", cents: -1, rate: big.NewRat(3, 2), want: -2},
		{name: "overflow", cents: math.MaxInt64, rate: big.NewRat(2, 1), wantErr: ErrInvalidAmount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ConvertCents(tt.cents, tt.rate)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFormatRate(t *testing.T) {
	tests := []struct {
		name string
		rate *big.Rat
		want string
	}{
		{name: "whole", rate: big.NewRat(30, 1), want: "30"},
		{name: "eight places", rate: big.NewRat(45286607, 1000000), want: "45.286607"},
		{name: "leading fractional zeros", rate: big.NewRat(22039, 1000000), want: "0.022039"},
		{name: "trim trailing zeros", rate: big.NewRat(3, 2), want: "1.5"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, FormatRate(tt.rate))
		})
	}
}

func TestRateDecimalKeepsTheQuoteRatio(t *testing.T) {
	rate := big.NewRat(1, 3)
	require.Equal(t, "0.33333333", FormatRate(rate))
	require.NotEqual(t, FormatRate(rate), RateDecimal(rate))
	require.Equal(t, "30", RateDecimal(big.NewRat(30, 1)))
	require.Equal(t, "1.5", RateDecimal(big.NewRat(3, 2)))
}
