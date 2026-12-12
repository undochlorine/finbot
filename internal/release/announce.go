package release

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"finbot/internal/domain"
)

const (
	CurrentID = "4.14"
	skipNote  = "off"
)

type Users interface {
	PendingReleaseNotes(ctx context.Context, noteID string) ([]domain.ReleaseRecipient, error)
	MarkReleaseNote(ctx context.Context, userID domain.UserID, noteID string, at time.Time) error
}

type Sender interface {
	Notify(ctx context.Context, userID domain.UserID, message string) error
}

// Mode accepts a blank value, which sends the compiled note, or off, which skips it.
func Mode(raw string) (string, error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	switch raw {
	case "", skipNote:
		return raw, nil
	default:
		return "", fmt.Errorf("RELEASE_NOTE must be empty or off")
	}
}

// Announce sends noteID once to every user who has not received it.
// A failed send stays unmarked so the next start retries that user.
func Announce(
	ctx context.Context,
	users Users,
	send Sender,
	noteID, mode string,
	message func(locale string) string,
) error {
	mode, err := Mode(mode)
	if err != nil {
		return err
	}
	if strings.TrimSpace(noteID) == "" || mode == skipNote {
		return nil
	}
	pending, err := users.PendingReleaseNotes(ctx, noteID)
	if err != nil {
		return fmt.Errorf("pending release notes: %w", err)
	}
	var errs []error
	for _, user := range pending {
		if err := ctx.Err(); err != nil {
			errs = append(errs, err)
			break
		}
		if err := send.Notify(ctx, user.ID, message(user.Locale)); err != nil {
			errs = append(errs, fmt.Errorf("notify %d: %w", user.ID, err))
			continue
		}
		if err := users.MarkReleaseNote(ctx, user.ID, noteID, time.Now().UTC()); err != nil {
			errs = append(errs, fmt.Errorf("mark %d: %w", user.ID, err))
		}
	}
	return errors.Join(errs...)
}
