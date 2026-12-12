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
		name string
		mode string
		note string
	}{
		{name: "off", mode: "off", note: "en:\nhello"},
		{name: "off with spaces", mode: " OFF ", note: "en:\nhello"},
		{name: "ignore", mode: "ignore", note: "en:\nhello"},
		{name: "ignore file", mode: "", note: "ignore"},
		{name: "off file", mode: "", note: " off "},
		{name: "empty file", mode: "", note: "  "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			users := mocks.NewMockUsers(t)
			send := mocks.NewMockSender(t)
			err := Announce(ctx, users, send, tt.mode, tt.note)
			require.NoError(t, err)
			users.AssertNotCalled(t, "ReleaseRecipients")
			users.AssertNotCalled(t, "ClaimRelease")
			send.AssertNotCalled(t, "Notify")
		})
	}
}

func TestAnnounceSendsEveryUser(t *testing.T) {
	ctx := context.Background()
	users := mocks.NewMockUsers(t)
	send := mocks.NewMockSender(t)
	note := "en:\nhello\n\nru:\nпривет"
	recipients := []domain.ReleaseRecipient{
		{ID: 1, Locale: domain.LocaleEN},
		{ID: 2, Locale: domain.LocaleRU},
	}
	users.EXPECT().ReleaseRecipients(ctx).Return(recipients, nil)
	users.EXPECT().ClaimRelease(ctx, fingerprint(note), mock.Anything).Return(true, nil)
	send.EXPECT().Notify(ctx, domain.UserID(1), "hello").Return(nil)
	send.EXPECT().Notify(ctx, domain.UserID(2), "привет").Return(nil)

	err := Announce(ctx, users, send, "", note)
	require.NoError(t, err)
}

func TestAnnounceContinuesAfterFailedSend(t *testing.T) {
	ctx := context.Background()
	users := mocks.NewMockUsers(t)
	send := mocks.NewMockSender(t)
	note := "hello"
	recipients := []domain.ReleaseRecipient{
		{ID: 1, Locale: domain.LocaleEN},
		{ID: 2, Locale: domain.LocaleEN},
	}
	users.EXPECT().ReleaseRecipients(ctx).Return(recipients, nil)
	users.EXPECT().ClaimRelease(ctx, fingerprint(note), mock.Anything).Return(true, nil)
	send.EXPECT().Notify(ctx, domain.UserID(1), "hello").Return(errors.New("blocked"))
	send.EXPECT().Notify(ctx, domain.UserID(2), "hello").Return(nil)

	err := Announce(ctx, users, send, "", note)
	require.NoError(t, err)
}

func TestAnnounceSkipsClaimedText(t *testing.T) {
	ctx := context.Background()
	users := mocks.NewMockUsers(t)
	send := mocks.NewMockSender(t)
	note := "en:\nhello"
	users.EXPECT().ReleaseRecipients(ctx).Return([]domain.ReleaseRecipient{{ID: 1}}, nil)
	users.EXPECT().ClaimRelease(ctx, fingerprint(note), mock.Anything).Return(false, nil)

	err := Announce(ctx, users, send, "", note)
	require.NoError(t, err)
	send.AssertNotCalled(t, "Notify")
}

func TestAnnounceStopsBeforeClaimWhenListingFails(t *testing.T) {
	ctx := context.Background()
	users := mocks.NewMockUsers(t)
	send := mocks.NewMockSender(t)
	users.EXPECT().ReleaseRecipients(ctx).Return(nil, errors.New("db"))

	err := Announce(ctx, users, send, "", "en:\nhello")
	require.Error(t, err)
	users.AssertNotCalled(t, "ClaimRelease")
	send.AssertNotCalled(t, "Notify")
}

func TestMode(t *testing.T) {
	got, err := Mode("  ")
	require.NoError(t, err)
	require.Empty(t, got)
	got, err = Mode("Off")
	require.NoError(t, err)
	require.Equal(t, "off", got)
	got, err = Mode("IGNORE")
	require.NoError(t, err)
	require.Equal(t, "ignore", got)
	_, err = Mode("later")
	require.Error(t, err)
}
