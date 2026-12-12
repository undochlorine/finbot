package telegram

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"finbot/internal/domain"
)

const (
	shortcutTwoBanks    = 5
	shortcutSameBank    = 4
	shortcutBanksAmount = 3
	destKeyboardRows    = 2
)

func (h *Bot) tryTransferShortcut(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	payload string,
) bool {
	fields := strings.Fields(payload)
	switch len(fields) {
	case shortcutTwoBanks:
		return h.shortcutFive(ctx, b, chatID, userID, fields)
	case shortcutSameBank:
		return h.shortcutFour(ctx, b, chatID, userID, fields)
	case shortcutBanksAmount:
		return h.shortcutThree(ctx, b, chatID, userID, payload)
	default:
		return false
	}
}

func (h *Bot) shortcutFive(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	fields []string,
) bool {
	if _, err := domain.ParseMoney(fields[4]); err != nil {
		return false
	}
	fromCode, errFrom := domain.ParseCurrency(fields[1])
	toCode, errTo := domain.ParseCurrency(fields[3])
	if errFrom != nil || errTo != nil {
		return false
	}
	from, found, err := h.existingBank(ctx, userID, fields[0])
	if err != nil {
		replyErr(ctx, b, chatID, "get bank by name", err)
		return true
	}
	if !found {
		return false
	}
	to, found, err := h.existingBank(ctx, userID, fields[2])
	if err != nil {
		replyErr(ctx, b, chatID, "get bank by name", err)
		return true
	}
	if !found {
		return false
	}
	h.finishNamedTransfer(ctx, b, chatID, userID, from, to, fromCode, toCode, fields[4])
	return true
}

func (h *Bot) shortcutFour(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	fields []string,
) bool {
	if _, err := domain.ParseMoney(fields[3]); err != nil {
		return false
	}
	fromCode, errFrom := domain.ParseCurrency(fields[1])
	toCode, errTo := domain.ParseCurrency(fields[2])
	if errFrom != nil || errTo != nil {
		return false
	}
	if _, found, err := h.existingBank(ctx, userID, fields[2]); err != nil {
		replyErr(ctx, b, chatID, "get bank by name", err)
		return true
	} else if found {
		return false
	}
	from, found, err := h.existingBank(ctx, userID, fields[0])
	if err != nil {
		replyErr(ctx, b, chatID, "get bank by name", err)
		return true
	}
	if !found {
		return false
	}
	h.finishNamedTransfer(ctx, b, chatID, userID, from, from, fromCode, toCode, fields[3])
	return true
}

func (h *Bot) shortcutThree(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	payload string,
) bool {
	fromName, toName, amount, ok := parseTransferTriple(payload)
	if !ok {
		return false
	}
	from, found, err := h.existingBank(ctx, userID, fromName)
	if err != nil {
		replyErr(ctx, b, chatID, "get bank by name", err)
		return true
	}
	if !found {
		return false
	}
	to, found, err := h.existingBank(ctx, userID, toName)
	if err != nil {
		replyErr(ctx, b, chatID, "get bank by name", err)
		return true
	}
	if !found {
		return false
	}
	if len(from.Balances) == 1 && len(to.Balances) == 1 {
		h.finishNamedTransfer(
			ctx, b, chatID, userID, from, to,
			from.Balances[0].Currency, to.Balances[0].Currency, amount,
		)
		return true
	}
	st := fsmState{
		Flow:     domain.CommandTransfer,
		Name:     from.Name,
		BankID:   from.ID,
		ToName:   to.Name,
		ToBankID: to.ID,
		Amount:   amount,
	}
	if len(from.Balances) == 1 {
		st.Currency = from.Balances[0].Currency
		h.afterDestinationBank(ctx, b, chatID, userID, st, to)
		return true
	}
	h.askTransferCurrency(ctx, b, chatID, userID, st, from, false)
	return true
}

func (h *Bot) existingBank(
	ctx context.Context,
	userID domain.UserID,
	name string,
) (domain.Bank, bool, error) {
	bank, err := h.svc.GetByName(ctx, userID, name)
	if errors.Is(err, domain.ErrBankNotFound) {
		return domain.Bank{}, false, nil
	}
	if err != nil {
		return domain.Bank{}, false, fmt.Errorf("get bank by name: %w", err)
	}
	return bank, true, nil
}

func (h *Bot) finishNamedTransfer(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	from, to domain.Bank,
	fromCode, toCode, amount string,
) {
	if _, ok := from.Amount(fromCode); !ok {
		h.finishOrReply(ctx, b, chatID, userID, fsmState{}, copyFrom(ctx).CurrencyNotInBank(from.Name, fromCode))
		return
	}
	st := fsmState{
		Flow:       domain.CommandTransfer,
		Step:       stepAmount,
		Name:       from.Name,
		BankID:     from.ID,
		Currency:   fromCode,
		ToName:     to.Name,
		ToBankID:   to.ID,
		ToCurrency: toCode,
		Amount:     amount,
	}
	h.applyTransfer(ctx, b, chatID, userID, st, amount)
}

func (h *Bot) afterDestinationBank(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	to domain.Bank,
) {
	st.ToName = to.Name
	st.ToBankID = to.ID
	if to.ID == st.BankID {
		others := currenciesExcept(to, st.Currency)
		if len(others) == 1 {
			st.ToCurrency = others[0]
			h.askOrApplyAmount(ctx, b, chatID, userID, st, to)
			return
		}
		h.askDestCurrency(ctx, b, chatID, userID, st, to, "")
		return
	}
	if len(to.Balances) == 1 && to.Balances[0].Currency == st.Currency {
		h.askOrApplyAmount(ctx, b, chatID, userID, st, to)
		return
	}
	h.askDestCurrency(ctx, b, chatID, userID, st, to, "")
}

func (h *Bot) askOrApplyAmount(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	to domain.Bank,
) {
	if st.Amount != "" {
		h.applyTransfer(ctx, b, chatID, userID, st, st.Amount)
		return
	}
	h.askTransferAmount(ctx, b, chatID, userID, st, to)
}

func (h *Bot) askDestCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	to domain.Bank,
	msg string,
) {
	last, ok := h.lastCurrency(ctx, b, chatID, userID)
	if !ok {
		return
	}
	st.Flow = domain.CommandTransfer
	st.Step = stepToCurrency
	st.ToName = to.Name
	st.ToBankID = to.ID
	if msg == "" {
		msg = copyFrom(ctx).AskTransferDestCurrency(to.Name)
	}
	same := to.ID == st.BankID
	h.prompt(ctx, b, chatID, userID, st, msg, destCurrencyKeyboard(to, st.Currency, last, same))
}

func (h *Bot) chooseDestCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	to, ok := h.bankByID(ctx, b, chatID, userID, st.ToBankID)
	if !ok {
		return
	}
	code, err := domain.ParseCurrency(raw)
	if err != nil {
		h.askDestCurrency(ctx, b, chatID, userID, st, to, copyFrom(ctx).InvalidCurrency)
		return
	}
	if to.ID == st.BankID && code == st.Currency {
		h.askDestCurrency(ctx, b, chatID, userID, st, to, copyFrom(ctx).ChooseDifferentCurrency)
		return
	}
	st.ToCurrency = code
	h.askOrApplyAmount(ctx, b, chatID, userID, st, to)
}

func (h *Bot) lastCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
) (string, bool) {
	last, err := h.svc.LastCurrency(ctx, userID)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		replyErr(ctx, b, chatID, "last currency", err)
		return "", false
	}
	return last, true
}

func (h *Bot) applyTransfer(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	amountRaw string,
) {
	amount, err := domain.ParseMoney(amountRaw)
	if err != nil {
		h.transferFailed(ctx, b, chatID, userID, st, domain.ErrInvalidAmount)
		return
	}
	dest := st.ToCurrency
	if dest == "" {
		dest = st.Currency
	}
	st.ToCurrency = dest
	if dest == st.Currency {
		h.writeTransfer(ctx, b, chatID, userID, st, amount)
		return
	}
	destCents, rate, err := h.svc.Convert(ctx, st.Currency, dest, amount)
	if err != nil {
		h.transferFailed(ctx, b, chatID, userID, st, err)
		return
	}
	st.Amount = amountRaw
	st.SourceCents = int64(amount)
	st.DestCents = int64(destCents)
	st.Rate = rate
	st.Step = stepConfirm
	h.prompt(ctx, b, chatID, userID, st, confirmTransferText(ctx, st), fxConfirmKeyboard(ctx))
}

func (h *Bot) writeTransfer(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	amount domain.Money,
) {
	from, to, err := h.svc.Transfer(ctx, userID, st.BankID, st.ToBankID, st.Currency, st.Currency, amount, 0)
	if err != nil {
		h.transferFailed(ctx, b, chatID, userID, st, err)
		return
	}
	fromAfter, _ := from.Amount(st.Currency)
	toAfter, _ := to.Amount(st.Currency)
	h.done(ctx, b, chatID, userID, st, copyFrom(ctx).Transferred(
		from.Name,
		to.Name,
		domain.FormatMoney(amount, st.Currency),
		domain.FormatMoney(fromAfter, st.Currency),
		domain.FormatMoney(toAfter, st.Currency),
	))
}

func (h *Bot) answerTransferConfirm(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	yes, parsed := parseYesNo(ctx, raw)
	if !parsed {
		h.prompt(ctx, b, chatID, userID, st, confirmTransferText(ctx, st), fxConfirmKeyboard(ctx))
		return
	}
	if !yes {
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).TransferFXNotDone)
		return
	}
	h.commitTransferFX(ctx, b, chatID, userID, st)
}

func (h *Bot) handleTransferFXCallback(
	ctx context.Context,
	b *bot.Bot,
	update *models.Update,
	data string,
) {
	st, ok := h.callbackFSM(ctx, b, update, domain.CommandTransfer, stepConfirm)
	if !ok {
		return
	}
	userID := domain.UserID(update.CallbackQuery.From.ID)
	chatID := callbackChatID(update)
	if data == callbackTransferFXNo {
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).TransferFXNotDone)
		return
	}
	h.commitTransferFX(ctx, b, chatID, userID, st)
}

func (h *Bot) commitTransferFX(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
) {
	from, to, err := h.svc.Transfer(
		ctx, userID, st.BankID, st.ToBankID, st.Currency, st.ToCurrency,
		domain.Money(st.SourceCents), domain.Money(st.DestCents),
	)
	var moved *domain.QuoteMovedError
	if errors.As(err, &moved) {
		st.DestCents = int64(moved.DestCents)
		st.Rate = moved.RateLabel
		st.Step = stepConfirm
		h.prompt(ctx, b, chatID, userID, st, confirmTransferText(ctx, st), fxConfirmKeyboard(ctx))
		return
	}
	if err != nil {
		h.transferFailed(ctx, b, chatID, userID, st, err)
		return
	}
	h.done(ctx, b, chatID, userID, st, transferFXSuccess(ctx, st, from, to))
}

func confirmTransferText(ctx context.Context, st fsmState) string {
	c := copyFrom(ctx)
	source := domain.FormatMoney(domain.Money(st.SourceCents), st.Currency)
	dest := domain.FormatMoney(domain.Money(st.DestCents), st.ToCurrency)
	if st.BankID == st.ToBankID {
		return c.ConfirmConvert(source, st.Name, dest, st.Rate)
	}
	return c.ConfirmTransfer(source, st.Name, st.ToName, dest, st.Rate)
}

func transferFXSuccess(ctx context.Context, st fsmState, from, to domain.Bank) string {
	c := copyFrom(ctx)
	sourceBank := from
	if from.ID == to.ID {
		sourceBank = to
	}
	sourceAfter, _ := sourceBank.Amount(st.Currency)
	destAfter, _ := to.Amount(st.ToCurrency)
	sourceAmt := domain.FormatMoney(domain.Money(st.SourceCents), st.Currency)
	destAmt := domain.FormatMoney(domain.Money(st.DestCents), st.ToCurrency)
	sourceBal := domain.FormatMoney(sourceAfter, st.Currency)
	destBal := domain.FormatMoney(destAfter, st.ToCurrency)
	if from.ID == to.ID {
		return c.Converted(to.Name, sourceAmt, destAmt, sourceBal, destBal)
	}
	return c.TransferredFX(from.Name, to.Name, sourceAmt, destAmt, sourceBal, destBal)
}

func fxConfirmKeyboard(ctx context.Context) *models.InlineKeyboardMarkup {
	c := copyFrom(ctx)
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{{
			{Text: c.Yes, CallbackData: callbackTransferFXOK},
			{Text: c.No, CallbackData: callbackTransferFXNo},
		}},
	}
}

func currenciesExcept(bank domain.Bank, code string) []string {
	balances := append([]domain.Balance(nil), bank.Balances...)
	domain.SortBalances(balances)
	out := make([]string, 0, len(balances))
	for _, bal := range balances {
		if bal.Currency != code {
			out = append(out, bal.Currency)
		}
	}
	return out
}

func destCurrencyKeyboard(bank domain.Bank, source, last string, sameBank bool) *models.InlineKeyboardMarkup {
	balances := append([]domain.Balance(nil), bank.Balances...)
	domain.SortBalances(balances)
	shown := make([]string, 0, len(balances)+1)
	for _, bal := range balances {
		if sameBank && bal.Currency == source {
			continue
		}
		shown = append(shown, bal.Currency)
	}
	if !sameBank && !slices.Contains(shown, source) {
		shown = append(shown, source)
	}
	rows := make([][]models.InlineKeyboardButton, 0, destKeyboardRows)
	if len(shown) > 0 {
		rows = append(rows, currencyButtons(shown))
	}
	extra := make([]string, 0, len(currencyChoices(last)))
	for _, code := range currencyChoices(last) {
		if slices.Contains(shown, code) || (sameBank && code == source) {
			continue
		}
		extra = append(extra, code)
	}
	if len(extra) > 0 {
		rows = append(rows, currencyButtons(extra))
	}
	if len(rows) == 0 {
		return nil
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}
