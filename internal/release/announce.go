package release

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"finbot/internal/domain"
)

const (
	skipOff    = "off"
	skipIgnore = "ignore"
)

type Users interface {
	ReleaseRecipients(ctx context.Context) ([]domain.ReleaseRecipient, error)
	ClaimRelease(ctx context.Context, bodySHA string, at time.Time) (bool, error)
}

type Sender interface {
	Notify(ctx context.Context, userID domain.UserID, message string) error
}

// Mode accepts a blank value, which sends the note, or off / ignore, which skips it.
func Mode(raw string) (string, error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	switch raw {
	case "", skipOff, skipIgnore:
		return raw, nil
	default:
		return "", fmt.Errorf("RELEASE_NOTE must be empty, off, or ignore")
	}
}

// Broadcast sends the embedded note and logs a failure to load users or claim the text.
func Broadcast(ctx context.Context, users Users, send Sender, mode string) {
	if err := Announce(ctx, users, send, mode, noteFile); err != nil {
		slog.Error("release note", slog.Any("err", err))
	}
}

// Announce sends note to every user in one pass.
// A failed send is logged and is not retried. The same note text is not sent again.
func Announce(ctx context.Context, users Users, send Sender, mode, note string) error {
	mode, err := Mode(mode)
	if err != nil {
		return err
	}
	if mode == skipOff || mode == skipIgnore {
		return nil
	}
	sections, ok := parseNote(note)
	if !ok {
		return nil
	}
	recipients, err := users.ReleaseRecipients(ctx)
	if err != nil {
		return fmt.Errorf("release recipients: %w", err)
	}
	claimed, err := users.ClaimRelease(ctx, fingerprint(note), time.Now().UTC())
	if err != nil {
		return fmt.Errorf("claim release: %w", err)
	}
	if !claimed {
		return nil
	}
	for _, user := range recipients {
		if err := ctx.Err(); err != nil {
			slog.Error("release note stopped", slog.Any("err", err))
			return nil
		}
		if err := send.Notify(ctx, user.ID, textFor(sections, user.Locale)); err != nil {
			slog.Error("release note", slog.Int64("user", int64(user.ID)), slog.Any("err", err))
		}
	}
	return nil
}
