package telegram

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"finbot/internal/domain"
)

func splitBankAmount(payload string) (name, amount string) {
	payload = strings.TrimSpace(payload)
	if payload == "" {
		return "", ""
	}
	i := strings.LastIndex(payload, " ")
	if i < 0 {
		return payload, ""
	}
	head := strings.TrimSpace(payload[:i])
	last := strings.TrimSpace(payload[i+1:])
	if head == "" {
		return payload, ""
	}
	if _, err := domain.ParseMoney(last); err != nil {
		return payload, ""
	}
	return head, last
}

func (h *Bot) handleAdd(ctx context.Context, b *bot.Bot, update *models.Update) {
	h.startMoney(ctx, b, update, domain.CommandAdd)
}

func (h *Bot) handleSpend(ctx context.Context, b *bot.Bot, update *models.Update) {
	h.startMoney(ctx, b, update, domain.CommandSpend)
}

func (h *Bot) handleSet(ctx context.Context, b *bot.Bot, update *models.Update) {
	h.startMoney(ctx, b, update, domain.CommandSet)
}

func (h *Bot) startMoney(ctx context.Context, b *bot.Bot, update *models.Update, flow string) {
	ctx = withCommand(ctx, flow)
	from := sender(update)
	if from == nil || update == nil || update.Message == nil {
		return
	}
	chatID := messageChatID(update)
	userID := domain.UserID(from.ID)
	h.replacePending(ctx, b, chatID, userID)
	h.progressMoney(ctx, b, chatID, userID, fsmState{Flow: flow}, commandPayload(update.Message.Text))
}

func (h *Bot) continueMoney(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	switch st.Step {
	case stepBank:
		h.progressMoney(ctx, b, chatID, userID, st, raw)
	case stepCurrency:
		h.chooseMoneyCurrency(ctx, b, chatID, userID, st, raw)
	case stepAmount:
		h.applyMoney(ctx, b, chatID, userID, st, raw)
	}
}

func (h *Bot) progressMoney(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	payload string,
) {
	payload = strings.TrimSpace(payload)
	if payload == "" {
		h.offerBanks(ctx, b, chatID, userID, st, st.Flow)
		return
	}
	bank, err := h.svc.GetByName(ctx, userID, payload)
	switch {
	case err == nil:
		h.afterMoneyBank(ctx, b, chatID, userID, st, bank, "")
	case !errors.Is(err, domain.ErrBankNotFound):
		replyErr(ctx, b, chatID, "get bank by name", err)
	case h.applyMoneyShortcut(ctx, b, chatID, userID, st, payload):
		return
	default:
		name, _ := splitBankAmount(payload)
		h.unknownBank(ctx, b, chatID, userID, st, name)
	}
}

func (h *Bot) afterMoneyBank(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	bank domain.Bank,
	amountRaw string,
) {
	if amountRaw == "" && st.Flow == domain.CommandSpend && len(bank.Balances) == 1 {
		st.Currency = bank.Balances[0].Currency
		h.prompt(
			ctx, b, chatID, userID, st.withAmount(st.Flow, bank),
			askAmountText(ctx, st.Flow, bank.Name, st.Currency), nil,
		)
		return
	}
	st.Amount = amountRaw
	h.askMoneyCurrency(ctx, b, chatID, userID, st, bank, false)
}

const (
	shortcutWithAmount   = 2
	shortcutWithCurrency = 3
	balanceButtonRows    = 2
)

func (h *Bot) applyMoneyShortcut(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	payload string,
) bool {
	fields := strings.Fields(payload)
	if len(fields) < shortcutWithAmount {
		return false
	}
	last := fields[len(fields)-1]
	prev := fields[len(fields)-2]
	if _, err := domain.ParseMoney(prev); err == nil {
		if _, err := domain.ParseCurrency(last); err != nil {
			h.done(ctx, b, chatID, userID, st, copyFrom(ctx).InvalidCurrency)
			return true
		}
		if len(fields) < shortcutWithCurrency {
			return false
		}
		bank, err := h.svc.GetByName(ctx, userID, strings.Join(fields[:len(fields)-2], " "))
		if errors.Is(err, domain.ErrBankNotFound) {
			return false
		}
		if err != nil {
			replyErr(ctx, b, chatID, "get bank by name", err)
			return true
		}
		code, err := domain.ParseCurrency(last)
		if err != nil {
			h.done(ctx, b, chatID, userID, st, copyFrom(ctx).InvalidCurrency)
			return true
		}
		st.Name = bank.Name
		st.BankID = bank.ID
		st.Currency = code
		if st.Flow == domain.CommandSpend {
			if _, ok := bank.Amount(code); !ok {
				h.missingCurrency(ctx, b, chatID, userID, st, bank, code)
				return true
			}
		}
		h.applyMoney(ctx, b, chatID, userID, st, prev)
		return true
	}
	if _, err := domain.ParseMoney(last); err != nil {
		return false
	}
	bank, err := h.svc.GetByName(ctx, userID, strings.Join(fields[:len(fields)-1], " "))
	if errors.Is(err, domain.ErrBankNotFound) {
		return false
	}
	if err != nil {
		replyErr(ctx, b, chatID, "get bank by name", err)
		return true
	}
	if len(bank.Balances) == 1 {
		st.Name = bank.Name
		st.BankID = bank.ID
		st.Currency = bank.Balances[0].Currency
		h.applyMoney(ctx, b, chatID, userID, st, last)
		return true
	}
	st.Amount = last
	h.askMoneyCurrency(ctx, b, chatID, userID, st, bank, false)
	return true
}

func (h *Bot) askMoneyCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	bank domain.Bank,
	invalid bool,
) {
	allowNew := st.Flow != domain.CommandSpend
	last := ""
	if allowNew {
		var err error
		last, err = h.svc.LastCurrency(ctx, userID)
		if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
			replyErr(ctx, b, chatID, "last currency", err)
			return
		}
	}
	st.Step = stepCurrency
	st.Name = bank.Name
	st.BankID = bank.ID
	msg := askCurrencyText(ctx, st.Flow, bank.Name)
	if invalid {
		msg = copyFrom(ctx).InvalidCurrency
	}
	h.prompt(ctx, b, chatID, userID, st, msg, balanceKeyboard(bank, last, allowNew))
}

func (h *Bot) chooseMoneyCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	code, err := domain.ParseCurrency(raw)
	if err != nil {
		bank, ok := h.bankByID(ctx, b, chatID, userID, st.BankID)
		if !ok {
			return
		}
		h.askMoneyCurrency(ctx, b, chatID, userID, st, bank, true)
		return
	}
	bank, ok := h.bankByID(ctx, b, chatID, userID, st.BankID)
	if !ok {
		return
	}
	if st.Flow == domain.CommandSpend {
		if _, found := bank.Amount(code); !found {
			h.missingCurrency(ctx, b, chatID, userID, st, bank, code)
			return
		}
	}
	st.Currency = code
	if st.Amount != "" {
		h.applyMoney(ctx, b, chatID, userID, st, st.Amount)
		return
	}
	h.prompt(ctx, b, chatID, userID, st.withAmount(st.Flow, bank), askAmountText(ctx, st.Flow, bank.Name, code), nil)
}

func (h *Bot) applyMoney(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	amountRaw string,
) {
	amount, err := domain.ParseMoney(amountRaw)
	if err != nil {
		h.repromptAmount(ctx, b, chatID, userID, st)
		return
	}
	bank, err := h.changeBalance(ctx, userID, st.Flow, st.BankID, st.Currency, amount)
	if errors.Is(err, domain.ErrInvalidAmount) {
		h.repromptAmount(ctx, b, chatID, userID, st)
		return
	}
	if errors.Is(err, domain.ErrCurrencyNotInBank) {
		known := domain.Bank{ID: st.BankID, Name: st.Name}
		h.missingCurrency(ctx, b, chatID, userID, st, known, st.Currency)
		return
	}
	if errors.Is(err, domain.ErrBankNotFound) {
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).UnknownBank(st.Name))
		return
	}
	if err != nil {
		logHandlerErr(userID, st.Flow, "change balance", err)
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).SomethingWentWrong)
		return
	}
	h.done(ctx, b, chatID, userID, st, successText(ctx, st.Flow, bank, st.Currency, amount))
}

func (h *Bot) repromptAmount(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
) {
	bank := domain.Bank{ID: st.BankID, Name: st.Name}
	h.prompt(ctx, b, chatID, userID, st.withAmount(st.Flow, bank), copyFrom(ctx).InvalidAmount, nil)
}

func (h *Bot) changeBalance(
	ctx context.Context,
	userID domain.UserID,
	flow string,
	bankID int64,
	currency string,
	amount domain.Money,
) (domain.Bank, error) {
	var (
		bank domain.Bank
		err  error
	)
	switch flow {
	case domain.CommandAdd:
		bank, err = h.svc.Add(ctx, userID, bankID, currency, amount)
	case domain.CommandSpend:
		bank, err = h.svc.Spend(ctx, userID, bankID, currency, amount)
	default:
		bank, err = h.svc.Set(ctx, userID, bankID, currency, amount)
	}
	if err != nil {
		return domain.Bank{}, fmt.Errorf("change balance: %w", err)
	}
	return bank, nil
}

func (h *Bot) missingCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	bank domain.Bank,
	code string,
) {
	msg := copyFrom(ctx).CurrencyNotInBank(bank.Name, code)
	if st.PromptID == 0 {
		reply(ctx, b, chatID, msg, nil)
		return
	}
	st.Step = stepCurrency
	st.Name = bank.Name
	st.BankID = bank.ID
	h.prompt(ctx, b, chatID, userID, st, msg, balanceKeyboard(bank, "", false))
}

func (h *Bot) finishMoney(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	message string,
) {
	if st.PromptID == 0 {
		reply(ctx, b, chatID, message, nil)
		return
	}
	h.done(ctx, b, chatID, userID, st, message)
}

func (h *Bot) handleMoneyCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update == nil || update.CallbackQuery == nil {
		return
	}
	flow, bankID, ok := parseMoneyCallback(update.CallbackQuery.Data)
	if ok {
		ctx = withCommand(ctx, flow)
	}
	if !h.beginCallback(ctx, b, update) {
		return
	}
	if !ok {
		return
	}
	st, ok := h.callbackFSM(ctx, b, update, flow, stepBank)
	if !ok {
		return
	}
	userID := domain.UserID(update.CallbackQuery.From.ID)
	chatID := callbackChatID(update)
	bank, ok := h.bankByID(ctx, b, chatID, userID, bankID)
	if !ok {
		return
	}
	h.afterMoneyBank(ctx, b, chatID, userID, st, bank, "")
}

func parseMoneyCallback(data string) (flow string, bankID int64, ok bool) {
	for _, p := range []struct {
		prefix string
		flow   string
	}{
		{callbackAddPrefix, domain.CommandAdd},
		{callbackSpendPrefix, domain.CommandSpend},
		{callbackSetPrefix, domain.CommandSet},
	} {
		id, found := parsePrefixedID(data, p.prefix)
		if !found {
			continue
		}
		return p.flow, id, true
	}
	return "", 0, false
}

func balanceKeyboard(bank domain.Bank, last string, allowNew bool) *models.InlineKeyboardMarkup {
	rows := make([][]models.InlineKeyboardButton, 0, balanceButtonRows)
	if len(bank.Balances) > 0 {
		codes := make([]string, len(bank.Balances))
		for i, bal := range bank.Balances {
			codes[i] = bal.Currency
		}
		rows = append(rows, currencyButtons(codes))
	}
	if allowNew {
		shown := make(map[string]struct{}, len(bank.Balances))
		for _, bal := range bank.Balances {
			shown[bal.Currency] = struct{}{}
		}
		extra := make([]string, 0, len(currencyChoices(last)))
		for _, code := range currencyChoices(last) {
			if _, ok := shown[code]; ok {
				continue
			}
			extra = append(extra, code)
		}
		if len(extra) > 0 {
			rows = append(rows, currencyButtons(extra))
		}
	}
	if len(rows) == 0 {
		return nil
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func currencyButtons(codes []string) []models.InlineKeyboardButton {
	row := make([]models.InlineKeyboardButton, 0, len(codes))
	for _, code := range codes {
		row = append(row, models.InlineKeyboardButton{
			Text:         domain.CurrencyUnit(code),
			CallbackData: callbackCCYPrefix + code,
		})
	}
	return row
}

func askCurrencyText(ctx context.Context, flow, name string) string {
	c := copyFrom(ctx)
	switch flow {
	case domain.CommandAdd:
		return c.AskAddCurrency(name)
	case domain.CommandSpend:
		return c.AskSpendCurrency(name)
	case domain.AutomationKindFill:
		return c.AskFillCurrency(name)
	case domain.CommandTransfer:
		return c.AskTransferCurrency(name)
	default:
		return c.AskSetCurrency(name)
	}
}

func askAmountText(ctx context.Context, flow, name, code string) string {
	c := copyFrom(ctx)
	unit := domain.CurrencyUnit(code)
	switch flow {
	case domain.CommandAdd:
		return c.AskAddAmount(name, unit)
	case domain.CommandSpend:
		return c.AskSpendAmount(name, unit)
	case domain.AutomationKindFill:
		return c.AskFillAmount(name, unit)
	default:
		return c.AskSetAmount(name, unit)
	}
}

func successText(ctx context.Context, flow string, bank domain.Bank, code string, amount domain.Money) string {
	c := copyFrom(ctx)
	after, _ := bank.Amount(code)
	balance := domain.FormatMoney(after, code)
	switch flow {
	case domain.CommandAdd:
		return c.Added(bank.Name, domain.FormatMoney(amount, code), balance)
	case domain.CommandSpend:
		return c.Spent(bank.Name, domain.FormatMoney(amount, code), balance)
	default:
		return c.SetTo(bank.Name, balance)
	}
}
