package domain

import (
	"math/big"
	"strings"
)

const (
	rateScaleDigits = 8
	rateExactDigits = 16
	halfFactor      = 2
)

// RateQuote is destination units per one source unit.
type RateQuote struct {
	From          string
	To            string
	DestPerSource *big.Rat
}

// ConvertCents multiplies source minor units by dest-per-source and rounds half away from zero.
func ConvertCents(sourceCents int64, rate *big.Rat) (int64, error) {
	if rate == nil {
		return 0, ErrInvalidAmount
	}
	product := new(big.Rat).Mul(new(big.Rat).SetInt64(sourceCents), rate)
	rounded := roundHalfAway(product)
	if !rounded.IsInt64() {
		return 0, ErrInvalidAmount
	}
	out := rounded.Int64()
	if out == 0 {
		return 0, ErrConvertedAmountZero
	}
	return out, nil
}

// FormatRate is destination units per 1 source unit, at most 8 decimal places, trailing zeros removed.
func FormatRate(rate *big.Rat) string {
	if rate == nil || rate.Sign() == 0 {
		return "0"
	}
	scale := new(big.Int).Exp(big.NewInt(decimalBase), big.NewInt(rateScaleDigits), nil)
	scaled := new(big.Rat).Mul(new(big.Rat).Abs(rate), new(big.Rat).SetInt(scale))
	return formatScaled(roundHalfAway(scaled), rateScaleDigits, rate.Sign() < 0)
}

// RateDecimal is the quote ratio as a decimal string, not the 8-place display label.
func RateDecimal(rate *big.Rat) string {
	if rate == nil || rate.Sign() == 0 {
		return "0"
	}
	neg := rate.Sign() < 0
	abs := new(big.Rat).Abs(rate)
	num := new(big.Int).Set(abs.Num())
	den := new(big.Int).Set(abs.Denom())
	whole := new(big.Int).Quo(num, den)
	rem := new(big.Int).Rem(num, den)
	if rem.Sign() == 0 {
		return signed(whole.String(), neg)
	}

	frac := make([]byte, 0, rateExactDigits)
	seen := make(map[string]struct{}, rateExactDigits)
	for rem.Sign() != 0 && len(frac) < rateExactDigits {
		key := rem.String()
		if _, ok := seen[key]; ok {
			break
		}
		seen[key] = struct{}{}
		rem.Mul(rem, big.NewInt(decimalBase))
		digit := new(big.Int).Quo(rem, den)
		rem.Rem(rem, den)
		frac = append(frac, digit.String()...)
	}
	out := whole.String() + "." + strings.TrimRight(string(frac), "0")
	return signed(strings.TrimRight(out, "."), neg)
}

func roundHalfAway(r *big.Rat) *big.Int {
	neg := r.Sign() < 0
	abs := new(big.Rat).Abs(r)
	num := new(big.Int).Set(abs.Num())
	den := new(big.Int).Set(abs.Denom())
	quo, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	twice := new(big.Int).Mul(rem, big.NewInt(halfFactor))
	if twice.Cmp(den) >= 0 {
		quo.Add(quo, big.NewInt(1))
	}
	if neg {
		quo.Neg(quo)
	}
	return quo
}

func formatScaled(scaled *big.Int, digits int, neg bool) string {
	scale := new(big.Int).Exp(big.NewInt(decimalBase), big.NewInt(int64(digits)), nil)
	whole := new(big.Int).Quo(scaled, scale)
	frac := new(big.Int).Rem(scaled, scale)
	fracStr := frac.String()
	if len(fracStr) < digits {
		fracStr = strings.Repeat("0", digits-len(fracStr)) + fracStr
	}
	fracStr = strings.TrimRight(fracStr, "0")
	out := whole.String()
	if fracStr != "" {
		out += "." + fracStr
	}
	return signed(out, neg)
}

func signed(value string, neg bool) string {
	if neg && value != "0" {
		return "-" + value
	}
	return value
}
