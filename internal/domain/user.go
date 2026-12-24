package domain

import "time"

type UserID int64

const (
	PlanTrial = "trial"
	PlanFree  = "free"
	PlanPaid  = "paid"
	LocaleEN  = "en"
	LocaleRU  = "ru"
	LocaleUK  = "uk"
	LocaleMD  = "md"
)

func KnownLocale(locale string) bool {
	switch locale {
	case LocaleEN, LocaleRU, LocaleUK, LocaleMD:
		return true
	default:
		return false
	}
}

type ReleaseRecipient struct {
	ID     UserID
	Locale string
}

type User struct {
	TelegramID         UserID
	Username           string
	LastActivityAt     time.Time
	Plan               string
	TrialEndsAt        time.Time
	DiscountPercent    *int
	Locale             string
	ReferredBy         *UserID
	LastCurrency       string
	InactivityWarnedAt *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (u User) CurrentlyPaying() bool {
	return u.Plan == PlanPaid
}

type Profile struct {
	Locale          string
	LastCurrency    string
	Plan            string
	TrialEndsAt     time.Time
	DiscountPercent *int
	Access          Access
}
