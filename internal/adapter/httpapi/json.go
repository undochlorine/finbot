package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"finbot/internal/domain"
)

type errorBody struct {
	Code      string        `json:"code"`
	DestCents *domain.Money `json:"dest_cents,omitempty"`
	RateLabel string        `json:"rate_label,omitempty"`
}

type meBody struct {
	Locale          string        `json:"locale"`
	LastCurrency    string        `json:"last_currency"`
	Plan            string        `json:"plan"`
	TrialEndsAt     time.Time     `json:"trial_ends_at"`
	DiscountPercent *int          `json:"discount_percent"`
	Access          domain.Access `json:"access"`
}

type totalsBody struct {
	Totals []totalBody `json:"totals"`
}

type totalBody struct {
	Currency    string       `json:"currency"`
	AmountCents domain.Money `json:"amount_cents"`
}

type banksBody struct {
	Banks []bankBody `json:"banks"`
}

type bankBody struct {
	ID             int64         `json:"id"`
	Name           string        `json:"name"`
	IncludeInTotal bool          `json:"include_in_total"`
	Balances       []balanceBody `json:"balances"`
}

type balanceBody struct {
	Currency    string       `json:"currency"`
	AmountCents domain.Money `json:"amount_cents"`
}

type createBankBody struct {
	Name           string `json:"name"`
	IncludeInTotal bool   `json:"include_in_total"`
	Currency       string `json:"currency"`
}

type patchBankBody struct {
	Name           *string `json:"name"`
	IncludeInTotal *bool   `json:"include_in_total"`
}

type moneyBody struct {
	Currency    string       `json:"currency"`
	AmountCents domain.Money `json:"amount_cents"`
}

type localeBody struct {
	Locale string `json:"locale"`
}

type transferBody struct {
	FromBankID         int64         `json:"from_bank_id"`
	FromCurrency       string        `json:"from_currency"`
	ToBankID           int64         `json:"to_bank_id"`
	ToCurrency         string        `json:"to_currency"`
	AmountCents        domain.Money  `json:"amount_cents"`
	ConfirmedDestCents *domain.Money `json:"confirmed_dest_cents"`
}

type quoteBody struct {
	DestCents domain.Money `json:"dest_cents"`
	RateLabel string       `json:"rate_label"`
}

type transferResultBody struct {
	From bankBody `json:"from"`
	To   bankBody `json:"to"`
}

type automationsBody struct {
	Automations []automationBody `json:"automations"`
}

type automationBody struct {
	ID    int64                `json:"id"`
	Name  string               `json:"name"`
	Steps []automationStepBody `json:"steps"`
}

type automationStepBody struct {
	Position    int          `json:"position"`
	Kind        string       `json:"kind"`
	BankID      int64        `json:"bank_id"`
	Currency    string       `json:"currency"`
	AmountCents domain.Money `json:"amount_cents"`
}

type createAutomationBody struct {
	Name  string               `json:"name"`
	Steps []automationStepBody `json:"steps"`
}

type resetAutomationBody struct {
	Steps []automationStepBody `json:"steps"`
}

type previewBody struct {
	ID    int64             `json:"id"`
	Name  string            `json:"name"`
	Lines []previewLineBody `json:"lines"`
}

type previewLineBody struct {
	Kind           string        `json:"kind"`
	BankID         int64         `json:"bank_id"`
	BankName       string        `json:"bank_name"`
	MissingBank    bool          `json:"missing_bank"`
	Currency       string        `json:"currency"`
	AmountCents    domain.Money  `json:"amount_cents"`
	BalanceCents   domain.Money  `json:"balance_cents"`
	ShortfallCents *domain.Money `json:"shortfall_cents,omitempty"`
}

type runBody struct {
	Automation automationBody  `json:"automation"`
	Results    []runResultBody `json:"results"`
}

type runResultBody struct {
	Kind        string       `json:"kind"`
	BankName    string       `json:"bank_name"`
	Currency    string       `json:"currency"`
	AmountCents domain.Money `json:"amount_cents"`
	BeforeCents domain.Money `json:"before_cents"`
	AfterCents  domain.Money `json:"after_cents"`
}

type feedbackBody struct {
	Body string `json:"body"`
}

func bankJSON(bank domain.Bank) bankBody {
	balances := make([]balanceBody, 0, len(bank.Balances))
	for _, row := range bank.Balances {
		balances = append(balances, balanceBody{Currency: row.Currency, AmountCents: row.Amount})
	}
	return bankBody{
		ID:             bank.ID,
		Name:           bank.Name,
		IncludeInTotal: bank.IncludeInTotal,
		Balances:       balances,
	}
}

func automationJSON(automation domain.Automation) automationBody {
	steps := make([]automationStepBody, 0, len(automation.Steps))
	for _, step := range automation.Steps {
		steps = append(steps, automationStepBody{
			Position:    step.Position,
			Kind:        step.Kind,
			BankID:      step.BankID,
			Currency:    step.Currency,
			AmountCents: step.AmountCents,
		})
	}
	return automationBody{ID: automation.ID, Name: automation.Name, Steps: steps}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write json", slog.Any("err", err))
	}
}

func writeAPIError(w http.ResponseWriter, err apiError) {
	body := errorBody{Code: err.Code}
	if err.Extra != nil {
		if cents, ok := err.Extra["dest_cents"].(domain.Money); ok {
			body.DestCents = &cents
		}
		if label, ok := err.Extra["rate_label"].(string); ok {
			body.RateLabel = label
		}
	}
	writeJSON(w, err.Status, body)
}

func writeMappedError(w http.ResponseWriter, err error) {
	writeAPIError(w, mapError(err))
}
