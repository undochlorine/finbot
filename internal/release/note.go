package release

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"strings"

	"finbot/internal/domain"
)

//go:embed note.md
var noteFile string

// Note is the release text embedded from note.md.
func Note() string { return noteFile }

func parseNote(raw string) (map[string]string, bool) {
	if wholeFileSkips(raw) {
		return nil, false
	}
	sections := map[string]string{}
	var locale string
	var buf strings.Builder
	flush := func() {
		if locale == "" {
			return
		}
		sections[locale] = strings.TrimSpace(buf.String())
		buf.Reset()
	}
	for _, line := range strings.Split(raw, "\n") {
		if loc, ok := localeHeader(line); ok {
			flush()
			locale = loc
			continue
		}
		if locale == "" {
			continue
		}
		buf.WriteString(line)
		buf.WriteByte('\n')
	}
	flush()
	if len(sections) == 0 {
		return map[string]string{domain.LocaleEN: strings.TrimSpace(raw)}, true
	}
	if sections[domain.LocaleEN] == "" {
		return nil, false
	}
	return sections, true
}

func wholeFileSkips(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "ignore", "off":
		return true
	default:
		return false
	}
}

func localeHeader(line string) (string, bool) {
	switch strings.TrimSpace(line) {
	case "en:", "ru:", "uk:", "md:":
		return strings.TrimSuffix(strings.TrimSpace(line), ":"), true
	default:
		return "", false
	}
}

func textFor(sections map[string]string, locale string) string {
	if msg := sections[locale]; msg != "" {
		return msg
	}
	return sections[domain.LocaleEN]
}

func fingerprint(note string) string {
	sum := sha256.Sum256([]byte(note))
	return hex.EncodeToString(sum[:])
}
