package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-telegram/bot/models"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/telegram/mocks"
	"finbot/internal/domain"
)

const (
	telegramUserID    int64 = 42
	testBankID        int64 = 7
	testPromptID            = 1
	testUserMsgID           = 99
	getMeOKBody             = `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"finbot"}}`
	sendMessageOKBody       = `{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":42,"type":"private"}}}`
	apiOKBody               = `{"ok":true,"result":true}`
)

var anyCtx = mock.Anything

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(bytes.NewReader([]byte(body))),
		Header:     make(http.Header),
	}
}

func expectGetMe(t *testing.T, status int, body string) *mocks.MockHTTPClient {
	t.Helper()
	resp := jsonResponse(status, body)
	t.Cleanup(func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close getMe body: %v", err)
		}
	})

	client := mocks.NewMockHTTPClient(t)
	client.EXPECT().
		Do(mock.MatchedBy(func(req *http.Request) bool {
			return strings.Contains(req.URL.Path, "getMe")
		})).
		Return(resp, nil).
		Once()
	return client
}

func expectSetMyCommands(t *testing.T, client *mocks.MockHTTPClient, body *string) {
	t.Helper()
	expectAPI(t, client, "setMyCommands", apiOKBody, body)
}

func expectSendMessage(t *testing.T, client *mocks.MockHTTPClient, sent *string) {
	t.Helper()
	expectAPI(t, client, "sendMessage", sendMessageOKBody, sent)
}

func expectSendMessageCapture(
	t *testing.T,
	client *mocks.MockHTTPClient,
	mu *sync.Mutex,
	sent *[]string,
	started, release chan struct{},
) {
	t.Helper()
	resp := jsonResponse(http.StatusOK, sendMessageOKBody)
	t.Cleanup(func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close sendMessage body: %v", err)
		}
	})
	client.EXPECT().
		Do(mock.MatchedBy(func(req *http.Request) bool {
			return strings.Contains(req.URL.Path, "sendMessage")
		})).
		Run(func(req *http.Request) {
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			mu.Lock()
			*sent = append(*sent, string(body))
			mu.Unlock()
			if started != nil {
				close(started)
			}
			if release != nil {
				<-release
			}
		}).
		Return(resp, nil).
		Once()
}

func expectEditMessage(t *testing.T, client *mocks.MockHTTPClient, sent *string) {
	t.Helper()
	expectAPI(t, client, "editMessageText", sendMessageOKBody, sent)
}

func expectDeleteMessages(t *testing.T, client *mocks.MockHTTPClient) {
	t.Helper()
	expectAPI(t, client, "deleteMessage", apiOKBody, nil)
}

func expectAPI(t *testing.T, client *mocks.MockHTTPClient, path, respBody string, captured *string) {
	t.Helper()
	resp := jsonResponse(http.StatusOK, respBody)
	t.Cleanup(func() {
		if err := resp.Body.Close(); err != nil {
			t.Errorf("close %s body: %v", path, err)
		}
	})

	exp := client.EXPECT().
		Do(mock.MatchedBy(func(req *http.Request) bool {
			return strings.Contains(req.URL.Path, path)
		}))
	if captured != nil {
		exp.Run(func(req *http.Request) {
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			*captured = string(body)
		})
	}
	exp.Return(resp, nil).Once()
}

func expectAnswerCallbackQuery(t *testing.T, client *mocks.MockHTTPClient) {
	t.Helper()
	expectAPI(t, client, "answerCallbackQuery", apiOKBody, nil)
}

func expectFSMSet(t *testing.T, cache *mocks.MockCache, _ context.Context, key string, want fsmState) {
	t.Helper()
	cache.EXPECT().
		Set(anyCtx, key, mock.MatchedBy(func(v []byte) bool {
			var got fsmState
			if json.Unmarshal(v, &got) != nil {
				return false
			}
			if got.Flow != want.Flow || got.Step != want.Step || got.Name != want.Name || got.BankID != want.BankID {
				return false
			}
			if got.ToName != want.ToName || got.ToBankID != want.ToBankID {
				return false
			}
			if got.Include != want.Include || got.Currency != want.Currency || got.Amount != want.Amount {
				return false
			}
			if got.ToCurrency != want.ToCurrency || got.Rate != want.Rate {
				return false
			}
			if got.SourceCents != want.SourceCents || got.DestCents != want.DestCents {
				return false
			}
			if got.AutomationID != want.AutomationID || got.Kind != want.Kind {
				return false
			}
			if want.Steps != nil && !equalDraftSteps(got.Steps, want.Steps) {
				return false
			}
			if want.PromptID != 0 && got.PromptID != want.PromptID {
				return false
			}
			if want.SweepIDs != nil && !equalInts(got.SweepIDs, want.SweepIDs) {
				return false
			}
			return true
		}), time.Hour).
		Return(nil)
}

func equalDraftSteps(a, b []fsmDraftStep) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func expectNameAvailable(svc *mocks.MockService, _ context.Context, userID domain.UserID, name string) {
	svc.EXPECT().GetByName(anyCtx, userID, name).Return(domain.Bank{}, domain.ErrBankNotFound)
}

func newTestBot(
	t *testing.T,
	ctx context.Context,
	setup func(*mocks.MockService, *mocks.MockCache, *mocks.MockHTTPClient),
) *Bot {
	t.Helper()
	return newTestBotUser(t, ctx, domain.User{
		TelegramID: domain.UserID(telegramUserID),
		Username:   "alice",
		Locale:     domain.LocaleEN,
	}, setup)
}

func newTestBotUser(
	t *testing.T,
	ctx context.Context,
	user domain.User,
	setup func(*mocks.MockService, *mocks.MockCache, *mocks.MockHTTPClient),
) *Bot {
	t.Helper()

	svc := mocks.NewMockService(t)
	cache := mocks.NewMockCache(t)
	client := expectGetMe(t, http.StatusOK, getMeOKBody)
	expectSetMyCommands(t, client, nil)
	setup(svc, cache, client)

	svc.EXPECT().
		UpsertUser(ctx, domain.UserID(telegramUserID), "alice").
		Return(user, nil).
		Maybe()
	cache.EXPECT().Get(mock.Anything, mock.Anything).Return(nil, false, nil).Maybe()

	b, err := New(testCfg("123:token"), svc, cache, client)
	require.NoError(t, err)
	return b
}

func newCommandBot(t *testing.T, ctx context.Context, wantSend bool, sent *string) *Bot {
	t.Helper()
	return newTestBot(t, ctx, func(_ *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
		if wantSend {
			expectSendMessage(t, client, sent)
		}
	})
}

func commandUpdate(text string) *models.Update {
	return commandUpdateID(text, 0)
}

func commandUpdateID(text string, msgID int) *models.Update {
	return &models.Update{Message: &models.Message{
		ID:   msgID,
		From: &models.User{ID: telegramUserID, Username: "alice"},
		Chat: models.Chat{ID: telegramUserID, Type: "private"},
		Text: text,
	}}
}

func callbackUpdate(data string) *models.Update {
	return &models.Update{CallbackQuery: &models.CallbackQuery{
		ID:   "cb1",
		From: models.User{ID: telegramUserID, Username: "alice"},
		Data: data,
		Message: models.MaybeInaccessibleMessage{
			Type: models.MaybeInaccessibleMessageTypeMessage,
			Message: &models.Message{
				ID:   testPromptID,
				Chat: models.Chat{ID: telegramUserID, Type: "private"},
			},
		},
	}}
}

func mustFSM(t *testing.T, st fsmState) []byte {
	t.Helper()
	raw, err := json.Marshal(st)
	require.NoError(t, err)
	return raw
}

func testCfg(token string) Config {
	return Config{Token: token, TTL: "1h"}
}
