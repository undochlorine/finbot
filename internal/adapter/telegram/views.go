package telegram

import (
	"context"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"finbot/internal/domain"
)

func (h *Bot) handleBank(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandBank)
	from := sender(update)
	if from == nil || update == nil || update.Message == nil {
		return
	}
	chatID := messageChatID(update)
	userID := domain.UserID(from.ID)
	h.replacePending(ctx, b, chatID, userID)
	h.progressBank(ctx, b, chatID, userID, fsmState{}, commandPayload(update.Message.Text), false)
}

func (h *Bot) handleBanks(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandBanks)
	from := sender(update)
	if from == nil {
		return
	}
	h.replyBanks(ctx, b, messageChatID(update), domain.UserID(from.ID))
}

func (h *Bot) handleTotal(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandTotal)
	from := sender(update)
	if from == nil {
		return
	}
	h.replyTotal(ctx, b, messageChatID(update), domain.UserID(from.ID))
}

func (h *Bot) handleAll(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandAll)
	from := sender(update)
	if from == nil {
		return
	}
	h.replyAll(ctx, b, messageChatID(update), domain.UserID(from.ID))
}

func (h *Bot) continueBank(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	if st.Step != stepBank {
		return
	}
	h.progressBank(ctx, b, chatID, userID, st, raw, true)
}

func (h *Bot) progressBank(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	payload string,
	fromFSM bool,
) {
	name := strings.TrimSpace(payload)
	if name == "" {
		h.offerBanks(ctx, b, chatID, userID, st, domain.CommandBank)
		return
	}
	bank, ok := h.bankByName(ctx, b, chatID, userID, st, name)
	if !ok {
		return
	}
	h.replyBankCard(ctx, b, chatID, userID, st, bank, fromFSM)
}

func (h *Bot) replyBankCard(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	bank domain.Bank,
	clear bool,
) {
	if clear {
		h.done(ctx, b, chatID, userID, st, bankCard(ctx, bank))
		return
	}
	reply(ctx, b, chatID, bankCard(ctx, bank), nil)
}

func (h *Bot) replyBanks(ctx context.Context, b *bot.Bot, chatID int64, userID domain.UserID) {
	banks, ok := h.loadBanks(ctx, b, chatID, userID)
	if !ok {
		return
	}
	reply(ctx, b, chatID, formatBanks(ctx, banks), nil)
}

func (h *Bot) replyTotal(ctx context.Context, b *bot.Bot, chatID int64, userID domain.UserID) {
	total, err := h.svc.Total(ctx, userID)
	if err != nil {
		replyErr(ctx, b, chatID, "total", err)
		return
	}
	reply(ctx, b, chatID, copyFrom(ctx).Total(moneyLines(total)), nil)
}

func (h *Bot) replyAll(ctx context.Context, b *bot.Bot, chatID int64, userID domain.UserID) {
	banks, totals, err := h.svc.All(ctx, userID)
	if err != nil {
		replyErr(ctx, b, chatID, "all banks", err)
		return
	}
	if len(banks) == 0 {
		reply(ctx, b, chatID, copyFrom(ctx).NoBanks, nil)
		return
	}
	c := copyFrom(ctx)
	reply(ctx, b, chatID, c.All(formatBanks(ctx, banks), c.Total(moneyLines(totals))), nil)
}

func (h *Bot) handleBankCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandBank)
	if !h.beginCallback(ctx, b, update) {
		return
	}
	bankID, ok := parsePrefixedID(update.CallbackQuery.Data, callbackBankPrefix)
	if !ok {
		return
	}
	st, ok := h.callbackFSM(ctx, b, update, domain.CommandBank, stepBank)
	if !ok {
		return
	}
	userID := domain.UserID(update.CallbackQuery.From.ID)
	chatID := callbackChatID(update)
	bank, ok := h.bankByID(ctx, b, chatID, userID, bankID)
	if !ok {
		return
	}
	h.replyBankCard(ctx, b, chatID, userID, st, bank, true)
}

func formatBanks(ctx context.Context, banks []domain.Bank) string {
	lines := make([]string, 0, len(banks))
	for _, bank := range banks {
		lines = append(lines, bankCard(ctx, bank))
	}
	return strings.Join(lines, "\n")
}

func bankCard(ctx context.Context, bank domain.Bank) string {
	header := copyFrom(ctx).BankHeader(bank.Name, bank.IncludeInTotal)
	if len(bank.Balances) == 0 {
		return header
	}
	var b strings.Builder
	b.WriteString(header)
	for _, bal := range bank.Balances {
		b.WriteString("\n• ")
		b.WriteString(domain.FormatMoney(bal.Amount, bal.Currency))
	}
	return b.String()
}

func formatBalanceList(bank domain.Bank) string {
	parts := make([]string, len(bank.Balances))
	for i, bal := range bank.Balances {
		parts[i] = domain.FormatMoney(bal.Amount, bal.Currency)
	}
	return strings.Join(parts, ", ")
}

func moneyLines(totals []domain.CurrencyTotal) []string {
	lines := make([]string, len(totals))
	for i, total := range totals {
		lines[i] = domain.FormatMoney(total.Amount, total.Currency)
	}
	return lines
}
