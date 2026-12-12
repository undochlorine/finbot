package release

import (
	"testing"

	"github.com/stretchr/testify/require"

	"finbot/internal/domain"
)

func TestParseNote(t *testing.T) {
	tests := []struct {
		name   string
		raw    string
		ok     bool
		locale string
		want   string
	}{
		{name: "ignore", raw: "ignore", ok: false},
		{name: "plain text", raw: "  one language  ", ok: true, locale: domain.LocaleRU, want: "one language"},
		{
			name:   "locales",
			raw:    "en:\nhello\n\nru:\nпривет\n",
			ok:     true,
			locale: domain.LocaleRU,
			want:   "привет",
		},
		{
			name:   "missing locale uses english",
			raw:    "en:\nhello\n\nru:\n",
			ok:     true,
			locale: domain.LocaleUK,
			want:   "hello",
		},
		{name: "english section required", raw: "ru:\nтолько русский\n", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sections, ok := parseNote(tt.raw)
			require.Equal(t, tt.ok, ok)
			if !ok {
				return
			}
			require.Equal(t, tt.want, textFor(sections, tt.locale))
		})
	}
}
