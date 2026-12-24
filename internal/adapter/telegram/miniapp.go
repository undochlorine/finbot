package telegram

import (
	"context"
	"log/slog"
	"net/url"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"finbot/internal/text"
)

func miniAppHTTPS(raw string) string {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return ""
	}
	return raw
}

func (h *Bot) miniAppURL() string {
	if h == nil {
		return ""
	}
	return miniAppHTTPS(h.webURL)
}

func (h *Bot) openAppKeyboard(ctx context.Context) models.ReplyMarkup {
	webURL := h.miniAppURL()
	if webURL == "" {
		return nil
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{{{
		Text:   copyFrom(ctx).OpenApp,
		WebApp: &models.WebAppInfo{URL: webURL},
	}}}}
}

func (h *Bot) setDefaultMenuButton(ctx context.Context) {
	webURL := h.miniAppURL()
	if webURL == "" {
		return
	}
	h.setMenuButton(ctx, nil, text.OpenApp, webURL)
}

func (h *Bot) setChatMenuButton(ctx context.Context, chatID int64) {
	webURL := h.miniAppURL()
	if webURL == "" || chatID == 0 {
		return
	}
	h.setMenuButton(ctx, chatID, copyFrom(ctx).OpenApp, webURL)
}

func (h *Bot) setMenuButton(ctx context.Context, chatID any, label, webURL string) {
	if h == nil || h.inner == nil {
		return
	}
	ok, err := h.inner.SetChatMenuButton(ctx, &bot.SetChatMenuButtonParams{
		ChatID: chatID,
		MenuButton: models.MenuButtonWebApp{
			Type:   models.MenuButtonTypeWebApp,
			Text:   label,
			WebApp: models.WebAppInfo{URL: webURL},
		},
	})
	if err != nil {
		slog.Error("set chat menu button", logAttrs(ctx, slog.Any("err", err))...)
		return
	}
	if !ok {
		slog.Error("set chat menu button returned false", logAttrs(ctx)...)
	}
}
