package telegram

import (
	"context"
	"errors"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"finbot/internal/domain"
	"finbot/internal/service"
)

func (st fsmState) withTransferFrom(bank domain.Bank) fsmState {
	st.Flow = domain.CommandTransfer
	st.Step = stepTo
	st.Name = bank.Name
	st.BankID = bank.ID
	if len(bank.Balances) == 1 {
		st.Currency = bank.Balances[0].Currency
	}
	st.ToName = ""
	st.ToBankID = 0
	st.ToCurrency = ""
	st.SourceCents = 0
	st.DestCents = 0
	st.Rate = ""
	return st
}

func (st fsmState) withTransferTo(bank domain.Bank) fsmState {
	st.Flow = domain.CommandTransfer
	st.Step = stepAmount
	st.ToName = bank.Name
	st.ToBankID = bank.ID
	return st
}

func parseTransferTriple(payload string) (from, to, amount string, ok bool) {
	const parts = 3
	fields := strings.Fields(payload)
	if len(fields) != parts {
		return "", "", "", false
	}
	if _, err := domain.ParseMoney(fields[2]); err != nil {
		return "", "", "", false
	}
	return fields[0], fields[1], fields[2], true
}

func (h *Bot) handleTransfer(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandTransfer)
	from := sender(update)
	if from == nil || update == nil || update.Message == nil {
		return
	}
	chatID := messageChatID(update)
	userID := domain.UserID(from.ID)
	h.replacePending(ctx, b, chatID, userID)
	banks, err := h.svc.List(ctx, userID)
	if err != nil {
		replyErr(ctx, b, chatID, "list banks", err)
		return
	}
	if len(banks) == 0 {
		reply(ctx, b, chatID, copyFrom(ctx).NoBanks, nil)
		return
	}
	payload := commandPayload(update.Message.Text)
	if h.tryTransferShortcut(ctx, b, chatID, userID, payload) {
		return
	}
	if len(banks) == 1 && len(banks[0].Balances) < 2 {
		reply(ctx, b, chatID, copyFrom(ctx).NeedCurrencyOrBank, nil)
		return
	}
	h.openTransferWizard(ctx, b, chatID, userID, banks, payload)
}

func (h *Bot) continueTransfer(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	switch st.Step {
	case stepBank:
		h.progressTransfer(ctx, b, chatID, userID, st, raw)
	case stepCurrency:
		h.chooseTransferCurrency(ctx, b, chatID, userID, st, raw)
	case stepTo:
		h.applyTransferToName(ctx, b, chatID, userID, st, raw)
	case stepToCurrency:
		h.chooseDestCurrency(ctx, b, chatID, userID, st, raw)
	case stepAmount:
		h.applyTransfer(ctx, b, chatID, userID, st, raw)
	case stepConfirm:
		h.answerTransferConfirm(ctx, b, chatID, userID, st, raw)
	}
}

func (h *Bot) openTransferWizard(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	banks []domain.Bank,
	payload string,
) {
	name := strings.TrimSpace(payload)
	solo := len(banks) == 1
	if name == "" {
		if solo {
			h.beginSoloTransfer(ctx, b, chatID, userID, banks[0])
			return
		}
		h.offerTransferFrom(ctx, b, chatID, userID, fsmState{})
		return
	}
	bank, ok := h.bankByName(ctx, b, chatID, userID, fsmState{}, name)
	if !ok {
		return
	}
	if solo {
		h.beginSoloTransfer(ctx, b, chatID, userID, bank)
		return
	}
	h.beginTransferFrom(ctx, b, chatID, userID, fsmState{}, bank)
}

func (h *Bot) progressTransfer(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	payload string,
) {
	if h.tryTransferShortcut(ctx, b, chatID, userID, payload) {
		return
	}
	name := strings.TrimSpace(payload)
	if name == "" {
		h.offerTransferFrom(ctx, b, chatID, userID, st)
		return
	}
	bank, ok := h.bankByName(ctx, b, chatID, userID, st, name)
	if !ok {
		return
	}
	h.beginTransferFrom(ctx, b, chatID, userID, st, bank)
}

func (h *Bot) offerTransferFrom(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
) {
	banks, ok := h.loadBanks(ctx, b, chatID, userID)
	if !ok {
		return
	}
	st.Flow = domain.CommandTransfer
	st.Step = stepBank
	st.Name = ""
	st.BankID = 0
	st.Currency = ""
	st.Amount = ""
	st.ToName = ""
	st.ToBankID = 0
	st.ToCurrency = ""
	st.SourceCents = 0
	st.DestCents = 0
	st.Rate = ""
	h.prompt(ctx, b, chatID, userID, st, copyFrom(ctx).AskTransferFrom, idKeyboard(callbackTransferFromPrefix, banks))
}

func (h *Bot) beginSoloTransfer(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	bank domain.Bank,
) {
	st := fsmState{
		Name:     bank.Name,
		BankID:   bank.ID,
		ToName:   bank.Name,
		ToBankID: bank.ID,
	}
	h.askTransferCurrency(ctx, b, chatID, userID, st, bank, false)
}

func (h *Bot) beginTransferFrom(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	from domain.Bank,
) {
	st.Name = from.Name
	st.BankID = from.ID
	if len(from.Balances) == 1 {
		st.Currency = from.Balances[0].Currency
		h.askTransferTo(ctx, b, chatID, userID, st, from)
		return
	}
	st.Currency = ""
	h.askTransferCurrency(ctx, b, chatID, userID, st, from, false)
}

func (h *Bot) askTransferCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	from domain.Bank,
	invalid bool,
) {
	st.Flow = domain.CommandTransfer
	st.Step = stepCurrency
	st.Name = from.Name
	st.BankID = from.ID
	msg := askCurrencyText(ctx, domain.CommandTransfer, from.Name)
	if invalid {
		msg = copyFrom(ctx).InvalidCurrency
	}
	h.prompt(ctx, b, chatID, userID, st, msg, balanceKeyboard(from, "", false))
}

func (h *Bot) chooseTransferCurrency(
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
		h.askTransferCurrency(ctx, b, chatID, userID, st, bank, true)
		return
	}
	bank, ok := h.bankByID(ctx, b, chatID, userID, st.BankID)
	if !ok {
		return
	}
	if _, found := bank.Amount(code); !found {
		h.missingCurrency(ctx, b, chatID, userID, st, bank, code)
		return
	}
	st.Currency = code
	if st.ToBankID == 0 {
		h.askTransferTo(ctx, b, chatID, userID, st, bank)
		return
	}
	to, ok := h.bankByID(ctx, b, chatID, userID, st.ToBankID)
	if !ok {
		return
	}
	h.afterDestinationBank(ctx, b, chatID, userID, st, to)
}

func (h *Bot) askTransferTo(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	from domain.Bank,
) {
	banks, ok := h.transferBanks(ctx, b, chatID, userID, st)
	if !ok {
		return
	}
	h.prompt(
		ctx, b, chatID, userID, st.withTransferFrom(from),
		copyFrom(ctx).AskTransferTo(from.Name),
		idKeyboard(callbackTransferToPrefix, banks),
	)
}

func (h *Bot) transferBanks(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
) ([]domain.Bank, bool) {
	banks, err := h.svc.List(ctx, userID)
	if err != nil {
		replyErr(ctx, b, chatID, "list banks", err)
		return nil, false
	}
	if len(banks) == 0 {
		h.finishOrReply(ctx, b, chatID, userID, st, copyFrom(ctx).NoBanks)
		return nil, false
	}
	return banks, true
}

func (h *Bot) applyTransferToName(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	name := strings.TrimSpace(raw)
	if name == "" {
		h.askTransferTo(ctx, b, chatID, userID, st, domain.Bank{ID: st.BankID, Name: st.Name})
		return
	}
	bank, err := h.svc.GetByName(ctx, userID, name)
	if errors.Is(err, domain.ErrBankNotFound) {
		h.rejectTo(ctx, b, chatID, userID, st, copyFrom(ctx).UnknownBank(name))
		return
	}
	if err != nil {
		replyErr(ctx, b, chatID, "get bank by name", err)
		return
	}
	h.afterDestinationBank(ctx, b, chatID, userID, st, bank)
}

func (h *Bot) askTransferAmount(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	to domain.Bank,
) {
	st = st.withTransferTo(to)
	unit := domain.CurrencyUnit(st.Currency)
	h.prompt(ctx, b, chatID, userID, st, copyFrom(ctx).AskTransferAmount(st.Name, to.Name, unit), nil)
}

func (h *Bot) transferFailed(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	err error,
) {
	c := copyFrom(ctx)
	switch {
	case errors.Is(err, domain.ErrConvertedAmountZero):
		st.Step = stepAmount
		st.DestCents = 0
		st.Rate = ""
		h.prompt(ctx, b, chatID, userID, st, c.AmountTooSmall, nil)
	case errors.Is(err, domain.ErrInvalidAmount):
		if st.PromptID != 0 && st.Step == stepAmount {
			h.prompt(ctx, b, chatID, userID, st, c.InvalidAmount, nil)
			return
		}
		h.finishOrReply(ctx, b, chatID, userID, st, c.InvalidAmount)
	case errors.Is(err, domain.ErrSameBank):
		h.rejectTo(ctx, b, chatID, userID, st, c.SameBank)
	case errors.Is(err, domain.ErrCurrencyNotInBank):
		h.finishOrReply(ctx, b, chatID, userID, st, c.CurrencyNotInBank(st.Name, st.Currency))
	case errors.Is(err, domain.ErrBanksChanged):
		h.finishOrReply(ctx, b, chatID, userID, st, c.BanksChanged)
	case errors.Is(err, service.ErrRateUnavailable):
		h.finishOrReply(ctx, b, chatID, userID, st, c.RateUnavailable)
	case errors.Is(err, domain.ErrBankNotFound):
		h.finishOrReply(ctx, b, chatID, userID, st, c.UnknownBank(st.Name))
	default:
		logHandlerErr(userID, domain.CommandTransfer, "transfer", err)
		h.finishOrReply(ctx, b, chatID, userID, st, c.SomethingWentWrong)
	}
}

func (h *Bot) rejectTo(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	message string,
) {
	if st.PromptID == 0 && st.Step != stepTo {
		reply(ctx, b, chatID, message, nil)
		return
	}
	banks, ok := h.transferBanks(ctx, b, chatID, userID, st)
	if !ok {
		return
	}
	st.Step = stepTo
	st.ToName = ""
	st.ToBankID = 0
	h.prompt(ctx, b, chatID, userID, st, message, idKeyboard(callbackTransferToPrefix, banks))
}

func (h *Bot) finishOrReply(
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

func (h *Bot) handleTransferCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandTransfer)
	if !h.beginCallback(ctx, b, update) {
		return
	}
	data := update.CallbackQuery.Data
	if data == callbackTransferFXOK || data == callbackTransferFXNo {
		h.handleTransferFXCallback(ctx, b, update, data)
		return
	}
	fromID, isFrom := parsePrefixedID(data, callbackTransferFromPrefix)
	toID, isTo := parsePrefixedID(data, callbackTransferToPrefix)
	if !isFrom && !isTo {
		return
	}
	step := stepBank
	if isTo {
		step = stepTo
	}
	st, ok := h.callbackFSM(ctx, b, update, domain.CommandTransfer, step)
	if !ok {
		return
	}
	userID := domain.UserID(update.CallbackQuery.From.ID)
	chatID := callbackChatID(update)
	if isFrom {
		bank, found := h.bankByID(ctx, b, chatID, userID, fromID)
		if !found {
			return
		}
		h.beginTransferFrom(ctx, b, chatID, userID, st, bank)
		return
	}
	bank, found := h.bankByID(ctx, b, chatID, userID, toID)
	if !found {
		return
	}
	h.afterDestinationBank(ctx, b, chatID, userID, st, bank)
}
