package httpapi

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"finbot/internal/domain"
	"finbot/internal/service"
)

func TestMapError(t *testing.T) {
	moved := &domain.QuoteMovedError{DestCents: 3000, RateLabel: "30"}
	tests := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{name: "bank not found", err: domain.ErrBankNotFound, status: http.StatusNotFound, code: "bank_not_found"},
		{
			name:   "wrapped bank not found",
			err:    fmt.Errorf("get bank: %w", domain.ErrBankNotFound),
			status: http.StatusNotFound,
			code:   "bank_not_found",
		},
		{name: "bank name taken", err: domain.ErrBankNameTaken, status: http.StatusConflict, code: "bank_name_taken"},
		{name: "invalid amount", err: domain.ErrInvalidAmount, status: http.StatusBadRequest, code: "invalid_amount"},
		{name: "invalid currency", err: domain.ErrInvalidCurrency, status: http.StatusBadRequest, code: "invalid_currency"},
		{
			name:   "currency not in bank",
			err:    domain.ErrCurrencyNotInBank,
			status: http.StatusConflict,
			code:   "currency_not_in_bank",
		},
		{name: "same bank", err: domain.ErrSameBank, status: http.StatusBadRequest, code: "same_bank"},
		{name: "quote moved", err: moved, status: http.StatusConflict, code: "quote_moved"},
		{
			name:   "rate unavailable",
			err:    service.ErrRateUnavailable,
			status: http.StatusServiceUnavailable,
			code:   "rate_unavailable",
		},
		{
			name:   "automation not found",
			err:    domain.ErrAutomationNotFound,
			status: http.StatusNotFound,
			code:   "automation_not_found",
		},
		{name: "unknown locale", err: domain.ErrUnknownLocale, status: http.StatusBadRequest, code: "unknown_locale"},
		{name: "access denied", err: domain.ErrAccessDenied, status: http.StatusForbidden, code: "access_denied"},
		{
			name:   "converted zero",
			err:    domain.ErrConvertedAmountZero,
			status: http.StatusBadRequest,
			code:   "converted_amount_zero",
		},
		{name: "banks changed", err: domain.ErrBanksChanged, status: http.StatusConflict, code: "banks_changed"},
		{
			name:   "automation name taken",
			err:    domain.ErrAutomationNameTaken,
			status: http.StatusConflict,
			code:   "automation_name_taken",
		},
		{
			name:   "invalid bank name",
			err:    domain.ErrInvalidBankName,
			status: http.StatusBadRequest,
			code:   "invalid_bank_name",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mapError(tt.err)
			require.Equal(t, tt.status, got.Status)
			require.Equal(t, tt.code, got.Code)
			require.NotContains(t, got.Code, " ")
		})
	}

	got := mapError(moved)
	require.Equal(t, domain.Money(3000), got.Extra["dest_cents"])
	require.Equal(t, "30", got.Extra["rate_label"])
}
