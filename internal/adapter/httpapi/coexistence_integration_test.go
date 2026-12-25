//go:build integration

package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/go-telegram/bot/models"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/telegram"
	telegrammocks "finbot/internal/adapter/telegram/mocks"
	"finbot/internal/domain"
)

func TestDualClientBalancesMatch(t *testing.T) {
	api := startAPI(t)
	created := api.do(t, http.MethodPost, "/v1/banks", userA, "dual-create", map[string]any{
		"name":             "Holiday",
		"include_in_total": true,
		"currency":         "USD",
	})
	require.Equal(t, http.StatusCreated, created.Status)
	var bank bankBody
	require.NoError(t, json.Unmarshal(created.Body, &bank))

	added := api.do(t, http.MethodPost, fmt.Sprintf("/v1/banks/%d/add", bank.ID), userA, "dual-add", map[string]any{
		"currency":     "USD",
		"amount_cents": 1500,
	})
	require.Equal(t, http.StatusOK, added.Status)

	chat := startChatBot(t, api)
	bankReply := chat.command(t, "/bank Holiday")
	require.Contains(t, bankReply, "$15.00")

	addReply := chat.command(t, "/add Holiday 10")
	require.Contains(t, addReply, "$25.00")

	listed := api.do(t, http.MethodGet, "/v1/banks", userA, "", nil)
	require.Equal(t, http.StatusOK, listed.Status)
	var banks banksBody
	require.NoError(t, json.Unmarshal(listed.Body, &banks))
	require.Len(t, banks.Banks, 1)
	require.Equal(t, domain.Money(2500), amountOf(t, banks.Banks[0], "USD"))

	totals := api.do(t, http.MethodGet, "/v1/totals", userA, "", nil)
	require.Equal(t, http.StatusOK, totals.Status)
	require.JSONEq(t, `{"totals":[{"currency":"USD","amount_cents":2500}]}`, string(totals.Body))
}

type chatHarness struct {
	bot  *telegram.Bot
	sent *string
}

func startChatBot(t *testing.T, api *apiHarness) *chatHarness {
	t.Helper()
	sent := new(string)
	client := telegrammocks.NewMockHTTPClient(t)
	getMe := telegramJSON(http.StatusOK, `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"finbot"}}`)
	commands := telegramJSON(http.StatusOK, `{"ok":true,"result":true}`)
	t.Cleanup(func() {
		if err := getMe.Body.Close(); err != nil {
			t.Errorf("close getMe body: %v", err)
		}
		if err := commands.Body.Close(); err != nil {
			t.Errorf("close setMyCommands body: %v", err)
		}
	})
	client.EXPECT().
		Do(mock.MatchedBy(func(req *http.Request) bool {
			return strings.Contains(req.URL.Path, "getMe")
		})).
		Return(getMe, nil).
		Once()
	client.EXPECT().
		Do(mock.MatchedBy(func(req *http.Request) bool {
			return strings.Contains(req.URL.Path, "setMyCommands")
		})).
		Return(commands, nil).
		Once()
	client.EXPECT().
		Do(mock.MatchedBy(func(req *http.Request) bool {
			return strings.Contains(req.URL.Path, "sendMessage")
		})).
		RunAndReturn(func(req *http.Request) (*http.Response, error) {
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			*sent = string(body)
			resp := telegramJSON(http.StatusOK, `{"ok":true,"result":{"message_id":1,"date":1,"chat":{"id":42,"type":"private"}}}`)
			t.Cleanup(func() {
				if err := resp.Body.Close(); err != nil {
					t.Errorf("close sendMessage body: %v", err)
				}
			})
			return resp, nil
		})

	b, err := telegram.New(telegram.Config{Token: testBotToken, TTL: "1h"}, api.svc, api.cache, client)
	require.NoError(t, err)
	return &chatHarness{bot: b, sent: sent}
}

func (c *chatHarness) command(t *testing.T, text string) string {
	t.Helper()
	*c.sent = ""
	c.bot.ProcessUpdate(context.Background(), &models.Update{Message: &models.Message{
		From: &models.User{ID: int64(userA), Username: "u42"},
		Chat: models.Chat{ID: int64(userA), Type: "private"},
		Text: text,
	}})
	require.NotEmpty(t, *c.sent)
	return *c.sent
}

func telegramJSON(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(bytes.NewReader([]byte(body))),
		Header:     make(http.Header),
	}
}
