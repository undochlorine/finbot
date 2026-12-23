package domain

import "errors"

var (
	ErrBankNotFound              = errors.New("bank not found")
	ErrBankNameTaken             = errors.New("bank name already exists")
	ErrInvalidAmount             = errors.New("invalid amount")
	ErrInvalidBankName           = errors.New("invalid bank name")
	ErrSameBank                  = errors.New("same bank")
	ErrCurrencyNotInBank         = errors.New("currency not in bank")
	ErrUserNotFound              = errors.New("user not found")
	ErrUnknownLocale             = errors.New("unknown locale")
	ErrInvalidCurrency           = errors.New("invalid currency")
	ErrConvertedAmountZero       = errors.New("converted amount is zero")
	ErrBanksChanged              = errors.New("banks changed")
	ErrAutomationNotFound        = errors.New("automation not found")
	ErrAutomationNameTaken       = errors.New("automation name already exists")
	ErrInvalidAutomationName     = errors.New("invalid automation name")
	ErrEmptyAutomationSteps      = errors.New("automation has no steps")
	ErrInvalidAutomationStep     = errors.New("invalid automation step")
	ErrAutomationFillUnavailable = errors.New("automation fill is not available")
)

// QuoteMovedError is a cross-currency confirm whose dest cents no longer match the quote.
type QuoteMovedError struct {
	DestCents Money
	RateLabel string
}

func (e *QuoteMovedError) Error() string {
	return "exchange rate changed"
}
