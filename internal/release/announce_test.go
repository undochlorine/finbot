package release

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"finbot/internal/domain"
	"finbot/internal/release/mocks"
)

func TestAnnounceSkips(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		noteID string
		mode   string
	}{
		{name: "blank mode still needs an id", noteID: "", mode: ""},
		{name: "off", noteID: CurrentID, mode: "off"},
		{name: "off with spaces", noteID: CurrentID, mode: " OFF "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := mocks.NewMockUsers(t)
			send := mocks.NewMockSender(t)
			err := Announce(ctx, users, send, tt.noteID, tt.mode, func(string) string { return "note" })
			require.NoError(t, err)
			users.AssertNotCalled(t, "PendingReleaseNotes")
			send.AssertNotCalled(t, "Notify")
		})
	}
}

func TestAnnounceSendsOncePerPendingUser(t *testing.T) {
	ctx := context.Background()
	users := mocks.NewMockUsers(t)
	send := mocks.NewMockSender(t)
	pending := []domain.ReleaseRecipient{
		{ID: 1, Locale: domain.LocaleEN},
		{ID: 2, Locale: domain.LocaleRU},
	}
	users.EXPECT().PendingReleaseNotes(ctx, CurrentID).Return(pending, nil)
	send.EXPECT().Notify(ctx, domain.UserID(1), "en").Return(nil)
	users.EXPECT().MarkReleaseNote(ctx, domain.UserID(1), CurrentID, mock.Anything).Return(nil)
	send.EXPECT().Notify(ctx, domain.UserID(2), "ru").Return(nil)
	users.EXPECT().MarkReleaseNote(ctx, domain.UserID(2), CurrentID, mock.Anything).Return(nil)

	err := Announce(ctx, users, send, CurrentID, "", func(locale string) string {
		if locale == domain.LocaleRU {
			return "ru"
		}
		return "en"
	})
	require.NoError(t, err)
}

func TestAnnounceLeavesFailedSendUnmarked(t *testing.T) {
	ctx := context.Background()
	users := mocks.NewMockUsers(t)
	send := mocks.NewMockSender(t)
	pending := []domain.ReleaseRecipient{
		{ID: 1, Locale: domain.LocaleEN},
		{ID: 2, Locale: domain.LocaleEN},
	}
	users.EXPECT().PendingReleaseNotes(ctx, CurrentID).Return(pending, nil)
	send.EXPECT().Notify(ctx, domain.UserID(1), "note").Return(errors.New("blocked"))
	send.EXPECT().Notify(ctx, domain.UserID(2), "note").Return(nil)
	users.EXPECT().MarkReleaseNote(ctx, domain.UserID(2), CurrentID, mock.Anything).Return(nil)

	err := Announce(ctx, users, send, CurrentID, "", func(string) string { return "note" })
	require.Error(t, err)
}

func TestMode(t *testing.T) {
	got, err := Mode("  ")
	require.NoError(t, err)
	require.Empty(t, got)
	got, err = Mode("Off")
	require.NoError(t, err)
	require.Equal(t, "off", got)
	_, err = Mode("later")
	require.Error(t, err)
}
