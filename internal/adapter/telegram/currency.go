package telegram

import (
	"context"
	"errors"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"finbot/internal/domain"
)

func currencyChoices(last string) []string {
	codes := []string{domain.CurrencyEUR, domain.CurrencyUSD, domain.CurrencyUSDT}
	code, err := domain.ParseCurrency(last)
	if err != nil {
		return codes
	}
	switch code {
	case domain.CurrencyEUR, domain.CurrencyUSD, domain.CurrencyUSDT:
		return codes
	default:
		return append(codes, code)
	}
}

func currencyKeyboard(last string) *models.InlineKeyboardMarkup {
	return &models.InlineKeyboardMarkup{InlineKeyboard: [][]models.InlineKeyboardButton{
		currencyButtons(currencyChoices(last)),
	}}
}

func parseCCYCallback(data string) (string, bool) {
	raw, ok := strings.CutPrefix(data, callbackCCYPrefix)
	if !ok || raw == "" {
		return "", false
	}
	code, err := domain.ParseCurrency(raw)
	if err != nil || code != raw {
		return "", false
	}
	return code, true
}

func (h *Bot) askNewBankCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	include bool,
) {
	st.Flow = domain.CommandNewBank
	st.Step = stepCurrency
	st.Include = include
	h.promptCurrency(ctx, b, chatID, userID, st, false)
}

func (h *Bot) promptCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	invalid bool,
) {
	last, err := h.svc.LastCurrency(ctx, userID)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		replyErr(ctx, b, chatID, "last currency", err)
		return
	}
	msg := copyFrom(ctx).AskCurrency
	if invalid {
		msg = copyFrom(ctx).InvalidCurrency
	}
	h.prompt(ctx, b, chatID, userID, st, msg, currencyKeyboard(last))
}

func (h *Bot) applyCurrencyCode(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
	stay bool,
) {
	code, err := domain.ParseCurrency(raw)
	if err != nil {
		if stay {
			h.promptCurrency(ctx, b, chatID, userID, st, true)
			return
		}
		h.finishMoney(ctx, b, chatID, userID, st, copyFrom(ctx).InvalidCurrency)
		return
	}
	if st.Flow == domain.CommandNewBank {
		h.createBankAndReply(ctx, b, chatID, userID, st, code)
	}
}

func (h *Bot) handleCCYCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	if !h.beginCallback(ctx, b, update) {
		return
	}
	code, ok := parseCCYCallback(update.CallbackQuery.Data)
	if !ok {
		return
	}
	st, ok := h.loadCallbackFSM(ctx, b, update)
	if !ok {
		return
	}
	if st.Step != stepCurrency && (st.Flow != domain.CommandTransfer || st.Step != stepToCurrency) {
		h.stripStale(ctx, b, update, st)
		return
	}
	ctx = withCommand(ctx, st.Flow)
	userID := domain.UserID(update.CallbackQuery.From.ID)
	chatID := callbackChatID(update)
	switch st.Flow {
	case domain.CommandNewBank:
		if st.Name == "" {
			h.stripStale(ctx, b, update, st)
			return
		}
		h.applyCurrencyCode(ctx, b, chatID, userID, st, code, true)
	case domain.CommandAdd, domain.CommandSpend, domain.CommandSet:
		h.chooseMoneyCurrency(ctx, b, chatID, userID, st, code)
	case domain.CommandNewAutomation, domain.CommandResetAutomation:
		h.chooseAutomationCurrency(ctx, b, chatID, userID, st, code)
	case domain.CommandTransfer:
		if st.Step == stepToCurrency {
			h.chooseDestCurrency(ctx, b, chatID, userID, st, code)
			return
		}
		h.chooseTransferCurrency(ctx, b, chatID, userID, st, code)
	default:
		h.stripStale(ctx, b, update, st)
	}
}
