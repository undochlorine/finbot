package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"finbot/internal/domain"
)

const telegramAPI = "https://api.telegram.org"
const notifyTimeout = 15 * time.Second

type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

type BotNotifier struct {
	token  string
	client HTTPClient
	api    string
}

func NewBotNotifier(token string, client HTTPClient) *BotNotifier {
	if client == nil {
		client = &http.Client{Timeout: notifyTimeout}
	}
	return &BotNotifier{token: strings.TrimSpace(token), client: client, api: telegramAPI}
}

func (n *BotNotifier) Notify(ctx context.Context, userID domain.UserID, message string) error {
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", n.api, n.token)
	form := url.Values{}
	form.Set("chat_id", fmt.Sprintf("%d", userID))
	form.Set("text", message)
	req, err := http.NewRequestWithContext( //nolint:gosec // G704: URL host is api.telegram.org
		ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()),
	)
	if err != nil {
		return fmt.Errorf("notify request: %s", redactSecret(err.Error(), n.token))
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("notify telegram user: %s", redactSecret(err.Error(), n.token))
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			slog.Error("notify body close", slog.Any("err", cerr))
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("notify telegram user: %s", resp.Status)
	}
	var payload struct {
		OK bool `json:"ok"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return fmt.Errorf("notify decode: %w", err)
	}
	if !payload.OK {
		return fmt.Errorf("notify telegram user: not ok")
	}
	return nil
}

func redactSecret(msg, secret string) string {
	if secret == "" {
		return msg
	}
	return strings.ReplaceAll(msg, secret, "REDACTED")
}
