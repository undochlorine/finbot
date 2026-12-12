package domain

import (
	"strings"
	"time"
)

type Balance struct {
	Currency string
	Amount   Money
}

type Bank struct {
	ID             int64
	UserID         UserID
	Name           string
	Balances       []Balance
	IncludeInTotal bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (b Bank) Amount(code string) (Money, bool) {
	for _, row := range b.Balances {
		if row.Currency == code {
			return row.Amount, true
		}
	}
	return 0, false
}

func NormalizeBankName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", ErrInvalidBankName
	}
	return strings.ToLower(trimmed), nil
}
