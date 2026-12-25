package httpapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/httpapi/mocks"
	"finbot/internal/domain"
)

func TestNotifyRedactsBotTokenOnTransportError(t *testing.T) {
	client := mocks.NewMockHTTPClient(t)
	client.EXPECT().Do(mock.Anything).Return(
		nil,
		errors.New(`Post "https://api.telegram.org/bot`+testBotToken+`/sendMessage": dial failed`),
	)

	notifier := NewBotNotifier(testBotToken, client)
	err := notifier.Notify(context.Background(), domain.UserID(99), "hello")
	require.Error(t, err)
	require.NotContains(t, err.Error(), testBotToken)
	require.Contains(t, err.Error(), "REDACTED")
}

func TestNotifyOK(t *testing.T) {
	client := mocks.NewMockHTTPClient(t)
	client.EXPECT().Do(mock.Anything).RunAndReturn(func(req *http.Request) (*http.Response, error) {
		require.Equal(t, http.MethodPost, req.Method)
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
			Header:     make(http.Header),
		}, nil
	})

	notifier := NewBotNotifier(testBotToken, client)
	require.NoError(t, notifier.Notify(context.Background(), domain.UserID(99), "hello"))
}
