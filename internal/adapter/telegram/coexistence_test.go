package telegram

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/telegram/mocks"
	"finbot/internal/domain"
	"finbot/internal/text"
)

const testWebURL = "https://finbot-staging.up.railway.app"

func TestStartAndHelpOfferOpenApp(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		text   string
		locale string
	}{
		{name: "start english", text: "/start", locale: domain.LocaleEN},
		{name: "help english", text: "/help", locale: domain.LocaleEN},
		{name: "start russian", text: "/start", locale: domain.LocaleRU},
		{name: "help russian", text: "/help", locale: domain.LocaleRU},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent string
			copy := text.For(tt.locale)
			b := newTestBotUserWeb(t, ctx, domain.User{
				TelegramID: domain.UserID(telegramUserID),
				Username:   "alice",
				Locale:     tt.locale,
			}, testWebURL, func(_ *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
				expectSetChatMenuButton(t, client, nil)
				expectSendMessage(t, client, &sent)
			})
			b.ProcessUpdate(ctx, commandUpdate(tt.text))
			require.Contains(t, sent, copy.OpenApp)
			require.Contains(t, sent, `"web_app"`)
			require.Contains(t, sent, testWebURL)
			if strings.HasPrefix(tt.text, "/help") {
				require.Contains(t, sent, "/add")
				require.Contains(t, sent, "/bank")
			}
		})
	}
}

func TestStartAndHelpSkipOpenAppWithoutURL(t *testing.T) {
	ctx := context.Background()
	var sent string
	b := newCommandBot(t, ctx, true, &sent)
	b.ProcessUpdate(ctx, commandUpdate("/start"))
	require.Contains(t, sent, text.Start)
	require.NotContains(t, sent, `"web_app"`)
}

func TestNewSetsDefaultMenuButton(t *testing.T) {
	var body string
	client := expectGetMe(t, http.StatusOK, getMeOKBody)
	expectSetMyCommands(t, client, nil)
	expectSetChatMenuButton(t, client, &body)

	cfg := testCfg("123:token")
	cfg.WebURL = testWebURL
	_, err := New(cfg, mocks.NewMockService(t), mocks.NewMockCache(t), client)
	require.NoError(t, err)
	require.Contains(t, body, `"type":"web_app"`)
	require.Contains(t, body, `"text":"`+text.OpenApp+`"`)
	require.Contains(t, body, testWebURL)
}

func TestNewSkipsMenuButtonWithoutURL(t *testing.T) {
	client := expectGetMe(t, http.StatusOK, getMeOKBody)
	expectSetMyCommands(t, client, nil)
	_, err := New(testCfg("123:token"), mocks.NewMockService(t), mocks.NewMockCache(t), client)
	require.NoError(t, err)
}

func TestStartSetsLocaleMenuButton(t *testing.T) {
	ctx := context.Background()
	var menu string
	var sent string
	b := newTestBotUserWeb(t, ctx, domain.User{
		TelegramID: domain.UserID(telegramUserID),
		Username:   "alice",
		Locale:     domain.LocaleRU,
	}, testWebURL, func(_ *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
		expectSetChatMenuButton(t, client, &menu)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/start"))
	require.Contains(t, menu, `name="chat_id"`)
	require.Contains(t, menu, "42")
	require.Contains(t, menu, text.For(domain.LocaleRU).OpenApp)
	require.Contains(t, menu, testWebURL)
	require.Contains(t, sent, text.For(domain.LocaleRU).Start)
}

func TestDistinctWebURLsStayOnMenuButton(t *testing.T) {
	urls := []string{
		"https://finbot-staging.up.railway.app",
		"https://finbot-production.up.railway.app",
	}
	for _, webURL := range urls {
		t.Run(webURL, func(t *testing.T) {
			var body string
			client := expectGetMe(t, http.StatusOK, getMeOKBody)
			expectSetMyCommands(t, client, nil)
			expectSetChatMenuButton(t, client, &body)
			cfg := testCfg("123:token")
			cfg.WebURL = webURL
			_, err := New(cfg, mocks.NewMockService(t), mocks.NewMockCache(t), client)
			require.NoError(t, err)
			require.Contains(t, body, webURL)
			for _, other := range urls {
				if other != webURL {
					require.NotContains(t, body, other)
				}
			}
		})
	}
}

func newTestBotUserWeb(
	t *testing.T,
	ctx context.Context,
	user domain.User,
	webURL string,
	setup func(*mocks.MockService, *mocks.MockCache, *mocks.MockHTTPClient),
) *Bot {
	t.Helper()

	svc := mocks.NewMockService(t)
	cache := mocks.NewMockCache(t)
	client := expectGetMe(t, http.StatusOK, getMeOKBody)
	expectSetMyCommands(t, client, nil)
	if webURL != "" {
		expectSetChatMenuButton(t, client, nil)
	}
	setup(svc, cache, client)

	svc.EXPECT().
		UpsertUser(ctx, domain.UserID(telegramUserID), "alice").
		Return(user, nil).
		Maybe()
	cache.EXPECT().Get(mock.Anything, mock.Anything).Return(nil, false, nil).Maybe()

	cfg := testCfg("123:token")
	cfg.WebURL = webURL
	b, err := New(cfg, svc, cache, client)
	require.NoError(t, err)
	return b
}

func expectSetChatMenuButton(t *testing.T, client *mocks.MockHTTPClient, body *string) {
	t.Helper()
	expectAPI(t, client, "setChatMenuButton", apiOKBody, body)
}
