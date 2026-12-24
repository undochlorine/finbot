package httpapi

import (
	"errors"
	"net/http"

	"finbot/internal/domain"
	"finbot/internal/service"
)

type apiError struct {
	Status int
	Code   string
	Extra  map[string]any
}

func mapError(err error) apiError {
	var moved *domain.QuoteMovedError
	switch {
	case errors.As(err, &moved):
		return apiError{
			Status: http.StatusConflict,
			Code:   "quote_moved",
			Extra: map[string]any{
				"dest_cents": moved.DestCents,
				"rate_label": moved.RateLabel,
			},
		}
	case errors.Is(err, domain.ErrBankNotFound):
		return apiError{Status: http.StatusNotFound, Code: "bank_not_found"}
	case errors.Is(err, domain.ErrBankNameTaken):
		return apiError{Status: http.StatusConflict, Code: "bank_name_taken"}
	case errors.Is(err, domain.ErrInvalidAmount):
		return apiError{Status: http.StatusBadRequest, Code: "invalid_amount"}
	case errors.Is(err, domain.ErrInvalidCurrency):
		return apiError{Status: http.StatusBadRequest, Code: "invalid_currency"}
	case errors.Is(err, domain.ErrCurrencyNotInBank):
		return apiError{Status: http.StatusConflict, Code: "currency_not_in_bank"}
	case errors.Is(err, domain.ErrSameBank):
		return apiError{Status: http.StatusBadRequest, Code: "same_bank"}
	case errors.Is(err, service.ErrRateUnavailable):
		return apiError{Status: http.StatusServiceUnavailable, Code: "rate_unavailable"}
	case errors.Is(err, domain.ErrAutomationNotFound):
		return apiError{Status: http.StatusNotFound, Code: "automation_not_found"}
	case errors.Is(err, domain.ErrUnknownLocale):
		return apiError{Status: http.StatusBadRequest, Code: "unknown_locale"}
	case errors.Is(err, domain.ErrAccessDenied):
		return apiError{Status: http.StatusForbidden, Code: "access_denied"}
	case errors.Is(err, domain.ErrConvertedAmountZero):
		return apiError{Status: http.StatusBadRequest, Code: "converted_amount_zero"}
	case errors.Is(err, domain.ErrBanksChanged):
		return apiError{Status: http.StatusConflict, Code: "banks_changed"}
	case errors.Is(err, domain.ErrAutomationNameTaken):
		return apiError{Status: http.StatusConflict, Code: "automation_name_taken"}
	case errors.Is(err, domain.ErrInvalidBankName):
		return apiError{Status: http.StatusBadRequest, Code: "invalid_bank_name"}
	case errors.Is(err, domain.ErrInvalidAutomationName):
		return apiError{Status: http.StatusBadRequest, Code: "invalid_automation_name"}
	case errors.Is(err, domain.ErrEmptyAutomationSteps):
		return apiError{Status: http.StatusBadRequest, Code: "empty_automation_steps"}
	case errors.Is(err, domain.ErrInvalidAutomationStep):
		return apiError{Status: http.StatusBadRequest, Code: "invalid_automation_step"}
	case errors.Is(err, domain.ErrUserNotFound):
		return apiError{Status: http.StatusNotFound, Code: "user_not_found"}
	default:
		return apiError{Status: http.StatusInternalServerError, Code: "internal"}
	}
}
