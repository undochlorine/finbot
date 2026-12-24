package domain

import "testing"

func TestCurrentlyPaying(t *testing.T) {
	tests := []struct {
		name string
		plan string
		want bool
	}{
		{name: "paid plan", plan: PlanPaid, want: true},
		{name: "trial", plan: PlanTrial, want: false},
		{name: "free", plan: PlanFree, want: false},
		{name: "empty", plan: "", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := User{Plan: tt.plan}.CurrentlyPaying()
			if got != tt.want {
				t.Fatalf("CurrentlyPaying()=%v, want %v", got, tt.want)
			}
		})
	}
}

func TestKnownLocale(t *testing.T) {
	tests := []struct {
		locale string
		want   bool
	}{
		{locale: LocaleEN, want: true},
		{locale: LocaleRU, want: true},
		{locale: LocaleUK, want: true},
		{locale: LocaleMD, want: true},
		{locale: "", want: false},
		{locale: "fr", want: false},
	}
	for _, tt := range tests {
		t.Run(tt.locale, func(t *testing.T) {
			if got := KnownLocale(tt.locale); got != tt.want {
				t.Fatalf("KnownLocale(%q)=%v, want %v", tt.locale, got, tt.want)
			}
		})
	}
}
