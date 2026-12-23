package domain

import "time"

const (
	AutomationKindAdd   = "add"
	AutomationKindSpend = "spend"
	AutomationKindFill  = "fill"
)

type Automation struct {
	ID        int64
	UserID    UserID
	Name      string
	Steps     []AutomationStep
	CreatedAt time.Time
	UpdatedAt time.Time
}

type AutomationStep struct {
	Position    int
	Kind        string
	BankID      int64
	Currency    string
	AmountCents Money
}

func ValidAutomationKind(kind string) bool {
	switch kind {
	case AutomationKindAdd, AutomationKindSpend, AutomationKindFill:
		return true
	default:
		return false
	}
}
