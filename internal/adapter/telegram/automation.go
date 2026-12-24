package telegram

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"finbot/internal/domain"
	"finbot/internal/service"
)

const (
	automationActionPick   = "pick"
	automationActionSee    = "see"
	automationActionRun    = "run"
	automationActionRunOK  = "runok"
	automationActionRunNo  = "runno"
	automationActionAdd    = "add"
	automationActionSpend  = "spend"
	automationActionFill   = "fill"
	automationActionFinish = "finish"
	automationActionBank   = "bank"
	automationActionDel    = "del"
	automationActionDelOK  = "delok"
	automationActionDelNo  = "delno"
)

func (h *Bot) handleNewAutomation(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandNewAutomation)
	from := sender(update)
	if from == nil || update == nil || update.Message == nil {
		return
	}
	chatID := messageChatID(update)
	userID := domain.UserID(from.ID)
	h.replacePending(ctx, b, chatID, userID)
	h.progressNewAutomation(ctx, b, chatID, userID, fsmState{}, commandPayload(update.Message.Text), false)
}

func (h *Bot) handleResetAutomation(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandResetAutomation)
	from := sender(update)
	if from == nil || update == nil || update.Message == nil {
		return
	}
	chatID := messageChatID(update)
	userID := domain.UserID(from.ID)
	h.replacePending(ctx, b, chatID, userID)
	h.progressResetAutomation(ctx, b, chatID, userID, fsmState{}, commandPayload(update.Message.Text))
}

func (h *Bot) handleDeleteAutomation(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandDeleteAutomation)
	from := sender(update)
	if from == nil || update == nil || update.Message == nil {
		return
	}
	chatID := messageChatID(update)
	userID := domain.UserID(from.ID)
	h.replacePending(ctx, b, chatID, userID)
	h.progressDeleteAutomation(ctx, b, chatID, userID, fsmState{}, commandPayload(update.Message.Text))
}

func (h *Bot) handleAutomations(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandAutomations)
	from := sender(update)
	if from == nil {
		return
	}
	h.replyAutomations(ctx, b, messageChatID(update), domain.UserID(from.ID))
}

func (h *Bot) continueAutomationDraft(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	switch st.Step {
	case stepName:
		h.progressNewAutomation(ctx, b, chatID, userID, st, raw, true)
	case stepPick:
		if st.Flow == domain.CommandResetAutomation {
			h.progressResetAutomation(ctx, b, chatID, userID, st, raw)
		}
	case stepOps:
		h.chooseAutomationAction(ctx, b, chatID, userID, st, raw)
	case stepBank:
		h.progressAutomationBank(ctx, b, chatID, userID, st, raw)
	case stepCurrency:
		h.chooseAutomationCurrency(ctx, b, chatID, userID, st, raw)
	case stepAmount:
		h.applyAutomationAmount(ctx, b, chatID, userID, st, raw)
	}
}

func (h *Bot) continueDeleteAutomation(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	switch st.Step {
	case stepPick:
		h.progressDeleteAutomation(ctx, b, chatID, userID, st, raw)
	case stepConfirm:
		yes, parsed := parseYesNo(ctx, raw)
		if !parsed {
			h.prompt(
				ctx, b, chatID, userID, st,
				copyFrom(ctx).AskDeleteAutomationConfirm(st.Name),
				deleteAutomationConfirmKeyboard(ctx),
			)
			return
		}
		if yes {
			h.deleteAutomationAndReply(ctx, b, chatID, userID, st)
			return
		}
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationDeleteCancelled)
	}
}

func (h *Bot) progressNewAutomation(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	name string,
	askedName bool,
) {
	name = strings.TrimSpace(name)
	st.Flow = domain.CommandNewAutomation
	if name == "" {
		st.Step = stepName
		msg := copyFrom(ctx).NewAutomationAskName
		if askedName {
			msg = copyFrom(ctx).InvalidAutomationName
		}
		h.prompt(ctx, b, chatID, userID, st, msg, nil)
		return
	}
	if _, err := domain.NormalizeBankName(name); err != nil {
		st.Step = stepName
		h.prompt(ctx, b, chatID, userID, st, copyFrom(ctx).InvalidAutomationName, nil)
		return
	}
	existing, err := h.svc.GetAutomationByName(ctx, userID, name)
	if err == nil {
		st.Step = stepName
		h.prompt(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationNameTaken(existing.Name), nil)
		return
	}
	if !errors.Is(err, domain.ErrAutomationNotFound) {
		replyErr(ctx, b, chatID, "check automation name", err)
		return
	}
	st.Name = name
	st.Steps = nil
	h.startAutomationLoop(ctx, b, chatID, userID, h.sweepTyped(ctx, b, chatID, st))
}

func (h *Bot) progressResetAutomation(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	payload string,
) {
	name := strings.TrimSpace(payload)
	if name == "" {
		h.offerAutomations(ctx, b, chatID, userID, st, domain.CommandResetAutomation)
		return
	}
	automation, ok := h.automationByName(ctx, b, chatID, userID, st, name)
	if !ok {
		return
	}
	h.startResetLoop(ctx, b, chatID, userID, h.sweepTyped(ctx, b, chatID, st), automation)
}

func (h *Bot) progressDeleteAutomation(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	payload string,
) {
	name := strings.TrimSpace(payload)
	if name == "" {
		h.offerAutomations(ctx, b, chatID, userID, st, domain.CommandDeleteAutomation)
		return
	}
	automation, ok := h.automationByName(ctx, b, chatID, userID, st, name)
	if !ok {
		return
	}
	h.askDeleteAutomationConfirm(ctx, b, chatID, userID, h.sweepTyped(ctx, b, chatID, st), automation)
}

func (h *Bot) startResetLoop(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	automation domain.Automation,
) {
	st.Flow = domain.CommandResetAutomation
	st.Name = automation.Name
	st.AutomationID = automation.ID
	st.Steps = nil
	h.startAutomationLoop(ctx, b, chatID, userID, st)
}

func (h *Bot) startAutomationLoop(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
) {
	banks, err := h.svc.List(ctx, userID)
	if err != nil {
		replyErr(ctx, b, chatID, "list banks", err)
		return
	}
	if len(banks) == 0 {
		if st.PromptID == 0 {
			reply(ctx, b, chatID, copyFrom(ctx).NoBanks, nil)
			return
		}
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).NoBanks)
		return
	}
	h.promptAutomationLoop(ctx, b, chatID, userID, st, "")
}

func (h *Bot) promptAutomationLoop(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	extra string,
) {
	st.Step = stepOps
	st.Kind = ""
	st.BankID = 0
	st.Currency = ""
	msg := automationLoopText(ctx, st, extra)
	h.prompt(ctx, b, chatID, userID, st, msg, automationLoopKeyboard(ctx))
}

func (h *Bot) chooseAutomationAction(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	c := copyFrom(ctx)
	switch {
	case strings.EqualFold(strings.TrimSpace(raw), c.AutomationAdd),
		strings.EqualFold(strings.TrimSpace(raw), domain.CommandAdd):
		h.beginAutomationStep(ctx, b, chatID, userID, st, domain.AutomationKindAdd)
	case strings.EqualFold(strings.TrimSpace(raw), c.AutomationSpend),
		strings.EqualFold(strings.TrimSpace(raw), domain.CommandSpend):
		h.beginAutomationStep(ctx, b, chatID, userID, st, domain.AutomationKindSpend)
	case strings.EqualFold(strings.TrimSpace(raw), c.AutomationFill),
		strings.EqualFold(strings.TrimSpace(raw), domain.AutomationKindFill):
		h.beginAutomationStep(ctx, b, chatID, userID, st, domain.AutomationKindFill)
	case strings.EqualFold(strings.TrimSpace(raw), c.AutomationFinish):
		h.finishAutomationDraft(ctx, b, chatID, userID, st)
	default:
		h.promptAutomationLoop(ctx, b, chatID, userID, st, "")
	}
}

func (h *Bot) beginAutomationStep(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	kind string,
) {
	banks, ok := h.loadBanks(ctx, b, chatID, userID)
	if !ok {
		return
	}
	st.Kind = kind
	st.Step = stepBank
	st.BankID = 0
	st.Currency = ""
	h.prompt(ctx, b, chatID, userID, st, copyFrom(ctx).AskBank, automationBankKeyboard(banks))
}

func (h *Bot) progressAutomationBank(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	name := strings.TrimSpace(raw)
	if name == "" {
		h.beginAutomationStep(ctx, b, chatID, userID, st, st.Kind)
		return
	}
	bank, err := h.svc.GetByName(ctx, userID, name)
	if errors.Is(err, domain.ErrBankNotFound) {
		banks, listErr := h.svc.List(ctx, userID)
		if listErr != nil {
			replyErr(ctx, b, chatID, "list banks", listErr)
			return
		}
		st.Step = stepBank
		h.prompt(ctx, b, chatID, userID, st, copyFrom(ctx).UnknownBank(name), automationBankKeyboard(banks))
		return
	}
	if err != nil {
		replyErr(ctx, b, chatID, "get bank by name", err)
		return
	}
	h.afterAutomationBank(ctx, b, chatID, userID, h.sweepTyped(ctx, b, chatID, st), bank)
}

func (h *Bot) afterAutomationBank(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	bank domain.Bank,
) {
	st.BankID = bank.ID
	if st.Kind == domain.AutomationKindSpend && len(bank.Balances) == 1 {
		st.Currency = bank.Balances[0].Currency
		st.Step = stepAmount
		h.prompt(ctx, b, chatID, userID, st, askAmountText(ctx, automationPromptFlow(st.Kind), bank.Name, st.Currency), nil)
		return
	}
	h.askAutomationCurrency(ctx, b, chatID, userID, st, bank, false)
}

func (h *Bot) askAutomationCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	bank domain.Bank,
	invalid bool,
) {
	allowNew := st.Kind != domain.AutomationKindSpend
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
	st.BankID = bank.ID
	msg := askCurrencyText(ctx, automationPromptFlow(st.Kind), bank.Name)
	if invalid {
		msg = copyFrom(ctx).InvalidCurrency
	}
	h.prompt(ctx, b, chatID, userID, st, msg, balanceKeyboard(bank, last, allowNew))
}

func (h *Bot) chooseAutomationCurrency(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	code, err := domain.ParseCurrency(raw)
	bank, ok := h.bankByID(ctx, b, chatID, userID, st.BankID)
	if !ok {
		return
	}
	if err != nil {
		h.askAutomationCurrency(ctx, b, chatID, userID, st, bank, true)
		return
	}
	if st.Kind == domain.AutomationKindSpend {
		if _, found := bank.Amount(code); !found {
			st.Step = stepCurrency
			h.prompt(
				ctx, b, chatID, userID, st,
				copyFrom(ctx).CurrencyNotInBank(bank.Name, code),
				balanceKeyboard(bank, "", false),
			)
			return
		}
	}
	st.Currency = code
	st.Step = stepAmount
	h.prompt(
		ctx, b, chatID, userID, h.sweepTyped(ctx, b, chatID, st),
		askAmountText(ctx, automationPromptFlow(st.Kind), bank.Name, code), nil,
	)
}

func automationPromptFlow(kind string) string {
	switch kind {
	case domain.AutomationKindSpend:
		return domain.CommandSpend
	case domain.AutomationKindFill:
		return domain.AutomationKindFill
	default:
		return domain.CommandAdd
	}
}

func (h *Bot) applyAutomationAmount(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	amount, err := domain.ParseMoney(raw)
	if err != nil || amount < 0 {
		st.Step = stepAmount
		h.prompt(ctx, b, chatID, userID, st, copyFrom(ctx).InvalidAmount, nil)
		return
	}
	bank, ok := h.bankByID(ctx, b, chatID, userID, st.BankID)
	if !ok {
		return
	}
	st.Steps = append(st.Steps, fsmDraftStep{
		Kind:        st.Kind,
		BankID:      bank.ID,
		BankName:    bank.Name,
		Currency:    st.Currency,
		AmountCents: int64(amount),
	})
	h.promptAutomationLoop(ctx, b, chatID, userID, h.sweepTyped(ctx, b, chatID, st), "")
}

func (h *Bot) finishAutomationDraft(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
) {
	if len(st.Steps) == 0 {
		h.promptAutomationLoop(ctx, b, chatID, userID, st, copyFrom(ctx).NeedAutomationStep)
		return
	}
	steps := draftAutomationSteps(st.Steps)
	if st.Flow == domain.CommandResetAutomation {
		_, err := h.svc.ResetAutomation(ctx, userID, st.AutomationID, steps)
		if err != nil {
			h.finishAutomationErr(ctx, b, chatID, userID, st, err)
			return
		}
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationReset(st.Name))
		return
	}
	_, err := h.svc.CreateAutomation(ctx, userID, st.Name, steps)
	if err != nil {
		h.finishAutomationErr(ctx, b, chatID, userID, st, err)
		return
	}
	h.done(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationCreated(st.Name))
}

func (h *Bot) finishAutomationErr(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	err error,
) {
	switch {
	case errors.Is(err, domain.ErrAutomationNameTaken):
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationNameTaken(st.Name))
	case errors.Is(err, domain.ErrAutomationNotFound):
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).UnknownAutomation(st.Name))
	case errors.Is(err, domain.ErrBankNotFound):
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).NoBanks)
	default:
		logHandlerErr(userID, st.Flow, "save automation", err)
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).SomethingWentWrong)
	}
}

func (h *Bot) replyAutomations(ctx context.Context, b *bot.Bot, chatID int64, userID domain.UserID) {
	automations, err := h.svc.ListAutomations(ctx, userID)
	if err != nil {
		replyErr(ctx, b, chatID, "list automations", err)
		return
	}
	if len(automations) == 0 {
		reply(ctx, b, chatID, copyFrom(ctx).NoAutomations, nil)
		return
	}
	reply(ctx, b, chatID, copyFrom(ctx).AskAutomation, automationListKeyboard(automations))
}

func (h *Bot) offerAutomations(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	flow string,
) {
	automations, err := h.svc.ListAutomations(ctx, userID)
	if err != nil {
		replyErr(ctx, b, chatID, "list automations", err)
		return
	}
	if len(automations) == 0 {
		reply(ctx, b, chatID, copyFrom(ctx).NoAutomations, nil)
		return
	}
	st.Flow = flow
	st.Step = stepPick
	st.Name = ""
	st.AutomationID = 0
	prefix := callbackResetAutomationPrefix
	if flow == domain.CommandDeleteAutomation {
		prefix = callbackAutomationDelPrefix
	}
	h.prompt(ctx, b, chatID, userID, st, copyFrom(ctx).AskAutomation, automationPickKeyboard(prefix, automations))
}

func (h *Bot) automationByName(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	name string,
) (domain.Automation, bool) {
	automation, err := h.svc.GetAutomationByName(ctx, userID, name)
	if errors.Is(err, domain.ErrAutomationNotFound) {
		h.unknownAutomation(ctx, b, chatID, userID, st, name)
		return domain.Automation{}, false
	}
	if err != nil {
		replyErr(ctx, b, chatID, "get automation by name", err)
		return domain.Automation{}, false
	}
	return automation, true
}

func (h *Bot) unknownAutomation(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	name string,
) {
	if st.PromptID == 0 {
		reply(ctx, b, chatID, copyFrom(ctx).UnknownAutomation(name), nil)
		return
	}
	h.prompt(ctx, b, chatID, userID, st, copyFrom(ctx).UnknownAutomation(name), nil)
}

func (h *Bot) askDeleteAutomationConfirm(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	automation domain.Automation,
) {
	st.Flow = domain.CommandDeleteAutomation
	st.Step = stepConfirm
	st.Name = automation.Name
	st.AutomationID = automation.ID
	h.prompt(
		ctx, b, chatID, userID, st,
		copyFrom(ctx).AskDeleteAutomationConfirm(automation.Name),
		deleteAutomationConfirmKeyboard(ctx),
	)
}

func (h *Bot) deleteAutomationAndReply(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
) {
	err := h.svc.DeleteAutomation(ctx, userID, st.AutomationID)
	if errors.Is(err, domain.ErrAutomationNotFound) {
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).UnknownAutomation(st.Name))
		return
	}
	if err != nil {
		logHandlerErr(userID, domain.CommandDeleteAutomation, "delete automation", err)
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).SomethingWentWrong)
		return
	}
	h.done(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationDeleted(st.Name))
}

func (h *Bot) offerAutomationActions(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	id int64,
) {
	automation, err := h.svc.GetAutomation(ctx, userID, id)
	if errors.Is(err, domain.ErrAutomationNotFound) {
		reply(ctx, b, chatID, copyFrom(ctx).UnknownAutomation(strconv.FormatInt(id, 10)), nil)
		return
	}
	if err != nil {
		replyErr(ctx, b, chatID, "get automation", err)
		return
	}
	reply(ctx, b, chatID, automation.Name, automationActionKeyboard(ctx, automation.ID))
}

func (h *Bot) seeAutomation(ctx context.Context, b *bot.Bot, chatID int64, userID domain.UserID, id int64) {
	automation, err := h.svc.GetAutomation(ctx, userID, id)
	if errors.Is(err, domain.ErrAutomationNotFound) {
		reply(ctx, b, chatID, copyFrom(ctx).UnknownAutomation(strconv.FormatInt(id, 10)), nil)
		return
	}
	if err != nil {
		replyErr(ctx, b, chatID, "get automation", err)
		return
	}
	card, err := h.automationCard(ctx, userID, automation)
	if err != nil {
		replyErr(ctx, b, chatID, "format automation", err)
		return
	}
	reply(ctx, b, chatID, card, nil)
}

func (h *Bot) askRunAutomation(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	id int64,
) {
	h.replacePending(ctx, b, chatID, userID)
	automation, err := h.svc.GetAutomation(ctx, userID, id)
	if errors.Is(err, domain.ErrAutomationNotFound) {
		reply(ctx, b, chatID, copyFrom(ctx).UnknownAutomation(strconv.FormatInt(id, 10)), nil)
		return
	}
	if err != nil {
		replyErr(ctx, b, chatID, "get automation", err)
		return
	}
	card, err := h.automationRunConfirmCard(ctx, userID, automation)
	if err != nil {
		h.replyRunConfirmErr(ctx, b, chatID, err)
		return
	}
	st := fsmState{
		Flow:         domain.CommandAutomations,
		Step:         stepConfirm,
		Name:         automation.Name,
		AutomationID: automation.ID,
	}
	msg := copyFrom(ctx).AskRunAutomationConfirm(automation.Name) + "\n" + card
	h.prompt(ctx, b, chatID, userID, st, msg, runAutomationConfirmKeyboard(ctx))
}

func (h *Bot) continueRunAutomation(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	raw string,
) {
	if st.Step != stepConfirm {
		return
	}
	yes, parsed := parseYesNo(ctx, raw)
	if !parsed {
		card, err := h.runConfirmCard(ctx, userID, st)
		if err != nil {
			h.replyRunConfirmErr(ctx, b, chatID, err)
			return
		}
		h.prompt(ctx, b, chatID, userID, st, card, runAutomationConfirmKeyboard(ctx))
		return
	}
	if yes {
		h.commitRunAutomation(ctx, b, chatID, userID, st)
		return
	}
	h.done(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationRunCancelled)
}

func (h *Bot) replyRunConfirmErr(ctx context.Context, b *bot.Bot, chatID int64, err error) {
	if errors.Is(err, service.ErrRateUnavailable) {
		reply(ctx, b, chatID, copyFrom(ctx).RateUnavailable, nil)
		return
	}
	replyErr(ctx, b, chatID, "format automation", err)
}

func (h *Bot) runConfirmCard(ctx context.Context, userID domain.UserID, st fsmState) (string, error) {
	automation, err := h.svc.GetAutomation(ctx, userID, st.AutomationID)
	if err != nil {
		return "", fmt.Errorf("get automation: %w", err)
	}
	card, err := h.automationRunConfirmCard(ctx, userID, automation)
	if err != nil {
		return "", err
	}
	return copyFrom(ctx).AskRunAutomationConfirm(automation.Name) + "\n" + card, nil
}

func (h *Bot) commitRunAutomation(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
) {
	automation, results, err := h.svc.Run(ctx, userID, st.AutomationID)
	if err != nil {
		h.finishRunAutomationErr(ctx, b, chatID, userID, st, err)
		return
	}
	h.done(ctx, b, chatID, userID, st, automationRunOutcome(ctx, automation.Name, results))
}

func (h *Bot) finishRunAutomationErr(
	ctx context.Context,
	b *bot.Bot,
	chatID int64,
	userID domain.UserID,
	st fsmState,
	err error,
) {
	switch {
	case errors.Is(err, domain.ErrAutomationNotFound):
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).UnknownAutomation(st.Name))
	case errors.Is(err, domain.ErrBankNotFound):
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationOutOfDate)
	case errors.Is(err, service.ErrRateUnavailable):
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).RateUnavailable)
	case errors.Is(err, domain.ErrCurrencyNotInBank):
		h.done(ctx, b, chatID, userID, st, h.missingRunCurrency(ctx, userID, st))
	default:
		logHandlerErr(userID, domain.CommandAutomations, "run automation", err)
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).SomethingWentWrong)
	}
}

func (h *Bot) missingRunCurrency(ctx context.Context, userID domain.UserID, st fsmState) string {
	automation, err := h.svc.GetAutomation(ctx, userID, st.AutomationID)
	if err != nil {
		return copyFrom(ctx).SomethingWentWrong
	}
	for _, step := range automation.Steps {
		if step.Kind != domain.AutomationKindSpend {
			continue
		}
		bank, bankErr := h.svc.Get(ctx, userID, step.BankID)
		if bankErr != nil {
			continue
		}
		if _, found := bank.Amount(step.Currency); !found {
			return copyFrom(ctx).CurrencyNotInBank(bank.Name, step.Currency)
		}
	}
	return copyFrom(ctx).SomethingWentWrong
}

func (h *Bot) automationCard(ctx context.Context, userID domain.UserID, automation domain.Automation) (string, error) {
	lines := make([]string, 0, len(automation.Steps)+1)
	lines = append(lines, automation.Name)
	c := copyFrom(ctx)
	for _, step := range automation.Steps {
		bankName := c.AutomationMissingBank
		bank, err := h.svc.Get(ctx, userID, step.BankID)
		switch {
		case err == nil:
			bankName = bank.Name
		case errors.Is(err, domain.ErrBankNotFound):
		default:
			return "", fmt.Errorf("get bank: %w", err)
		}
		amount := domain.FormatMoney(step.AmountCents, step.Currency)
		switch step.Kind {
		case domain.AutomationKindSpend:
			lines = append(lines, c.AutomationSpendLine(bankName, amount))
		case domain.AutomationKindFill:
			lines = append(lines, c.AutomationFillLine(bankName, amount))
		default:
			lines = append(lines, c.AutomationAddLine(bankName, amount))
		}
	}
	return strings.Join(lines, "\n"), nil
}

func (h *Bot) automationRunConfirmCard(
	ctx context.Context,
	userID domain.UserID,
	automation domain.Automation,
) (string, error) {
	lines := make([]string, 0, len(automation.Steps))
	c := copyFrom(ctx)
	for _, step := range automation.Steps {
		bankName := c.AutomationMissingBank
		balance := domain.Money(0)
		bank, err := h.svc.Get(ctx, userID, step.BankID)
		switch {
		case err == nil:
			bankName = bank.Name
			if amount, found := bank.Amount(step.Currency); found {
				balance = amount
			}
		case errors.Is(err, domain.ErrBankNotFound):
		default:
			return "", fmt.Errorf("get bank: %w", err)
		}
		amount := domain.FormatMoney(step.AmountCents, step.Currency)
		current := domain.FormatMoney(balance, step.Currency)
		switch step.Kind {
		case domain.AutomationKindSpend:
			lines = append(lines, c.AutomationConfirmSpendLine(bankName, current, amount))
		case domain.AutomationKindFill:
			if err != nil {
				lines = append(lines, c.AutomationFillLine(bankName, amount))
				continue
			}
			_, shortfall, previewErr := h.svc.PreviewFill(
				ctx, userID, step.BankID, step.Currency, step.AmountCents,
			)
			if previewErr != nil {
				return "", fmt.Errorf("preview fill: %w", previewErr)
			}
			lines = append(lines, c.AutomationConfirmFillLine(
				bankName, current, amount, domain.FormatMoney(shortfall, step.Currency),
			))
		default:
			lines = append(lines, c.AutomationConfirmAddLine(bankName, current, amount))
		}
	}
	return strings.Join(lines, "\n"), nil
}

func automationRunOutcome(ctx context.Context, name string, results []domain.AutomationResult) string {
	lines := make([]string, 0, len(results)+1)
	lines = append(lines, copyFrom(ctx).AutomationRan(name))
	c := copyFrom(ctx)
	for _, result := range results {
		lines = append(lines, c.AutomationResultLine(
			result.BankName,
			domain.FormatMoney(result.Before, result.Currency),
			domain.FormatMoney(result.After, result.Currency),
		))
	}
	return strings.Join(lines, "\n")
}

func (h *Bot) handleResetAutomationCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	ctx = withCommand(ctx, domain.CommandResetAutomation)
	if !h.beginCallback(ctx, b, update) {
		return
	}
	id, ok := parsePrefixedID(update.CallbackQuery.Data, callbackResetAutomationPrefix)
	if !ok {
		return
	}
	st, ok := h.callbackFSM(ctx, b, update, domain.CommandResetAutomation, stepPick)
	if !ok {
		return
	}
	userID := domain.UserID(update.CallbackQuery.From.ID)
	chatID := callbackChatID(update)
	automation, err := h.svc.GetAutomation(ctx, userID, id)
	if err != nil {
		replyErr(ctx, b, chatID, "get automation", err)
		return
	}
	h.startResetLoop(ctx, b, chatID, userID, st, automation)
}

func (h *Bot) handleAutomationCallback(ctx context.Context, b *bot.Bot, update *models.Update) {
	if !h.beginCallback(ctx, b, update) {
		return
	}
	action, id, ok := parseAutomationCallback(update.CallbackQuery.Data)
	if !ok {
		return
	}
	userID := domain.UserID(update.CallbackQuery.From.ID)
	chatID := callbackChatID(update)
	if action == automationActionPick || action == automationActionSee || action == automationActionRun {
		ctx = withCommand(ctx, domain.CommandAutomations)
		switch action {
		case automationActionPick:
			h.offerAutomationActions(ctx, b, chatID, userID, id)
		case automationActionSee:
			h.seeAutomation(ctx, b, chatID, userID, id)
		case automationActionRun:
			h.askRunAutomation(ctx, b, chatID, userID, id)
		}
		return
	}
	st, loaded := h.loadCallbackFSM(ctx, b, update)
	if !loaded {
		return
	}
	ctx = withCommand(ctx, st.Flow)
	switch action {
	case automationActionRunOK:
		if st.Flow != domain.CommandAutomations || st.Step != stepConfirm {
			h.stripStale(ctx, b, update, st)
			return
		}
		h.commitRunAutomation(ctx, b, chatID, userID, st)
	case automationActionRunNo:
		if st.Flow != domain.CommandAutomations || st.Step != stepConfirm {
			h.stripStale(ctx, b, update, st)
			return
		}
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationRunCancelled)
	case automationActionAdd:
		if !automationDraftPick(st) {
			h.stripStale(ctx, b, update, st)
			return
		}
		h.beginAutomationStep(ctx, b, chatID, userID, st, domain.AutomationKindAdd)
	case automationActionSpend:
		if !automationDraftPick(st) {
			h.stripStale(ctx, b, update, st)
			return
		}
		h.beginAutomationStep(ctx, b, chatID, userID, st, domain.AutomationKindSpend)
	case automationActionFill:
		if !automationDraftPick(st) {
			h.stripStale(ctx, b, update, st)
			return
		}
		h.beginAutomationStep(ctx, b, chatID, userID, st, domain.AutomationKindFill)
	case automationActionFinish:
		if !automationDraftPick(st) {
			h.stripStale(ctx, b, update, st)
			return
		}
		h.finishAutomationDraft(ctx, b, chatID, userID, st)
	case automationActionBank:
		if st.Step != stepBank || (st.Flow != domain.CommandNewAutomation && st.Flow != domain.CommandResetAutomation) {
			h.stripStale(ctx, b, update, st)
			return
		}
		bank, found := h.bankByID(ctx, b, chatID, userID, id)
		if !found {
			return
		}
		h.afterAutomationBank(ctx, b, chatID, userID, st, bank)
	case automationActionDel:
		if st.Flow != domain.CommandDeleteAutomation || st.Step != stepPick {
			h.stripStale(ctx, b, update, st)
			return
		}
		automation, err := h.svc.GetAutomation(ctx, userID, id)
		if err != nil {
			replyErr(ctx, b, chatID, "get automation", err)
			return
		}
		h.askDeleteAutomationConfirm(ctx, b, chatID, userID, st, automation)
	case automationActionDelOK:
		if st.Flow != domain.CommandDeleteAutomation || st.Step != stepConfirm {
			h.stripStale(ctx, b, update, st)
			return
		}
		h.deleteAutomationAndReply(ctx, b, chatID, userID, st)
	case automationActionDelNo:
		if st.Flow != domain.CommandDeleteAutomation || st.Step != stepConfirm {
			h.stripStale(ctx, b, update, st)
			return
		}
		h.done(ctx, b, chatID, userID, st, copyFrom(ctx).AutomationDeleteCancelled)
	}
}

func parseAutomationCallback(data string) (action string, id int64, ok bool) {
	switch data {
	case callbackAutomationAdd:
		return automationActionAdd, 0, true
	case callbackAutomationSpend:
		return automationActionSpend, 0, true
	case callbackAutomationFill:
		return automationActionFill, 0, true
	case callbackAutomationFinish:
		return automationActionFinish, 0, true
	case callbackAutomationDelOK:
		return automationActionDelOK, 0, true
	case callbackAutomationDelNo:
		return automationActionDelNo, 0, true
	case callbackAutomationRunOK:
		return automationActionRunOK, 0, true
	case callbackAutomationRunNo:
		return automationActionRunNo, 0, true
	}
	if id, found := parsePrefixedID(data, callbackAutomationBankPrefix); found {
		return automationActionBank, id, true
	}
	if id, found := parsePrefixedID(data, callbackAutomationDelPrefix); found {
		return automationActionDel, id, true
	}
	if id, found := parsePrefixedID(data, callbackAutomationSeePrefix); found {
		return automationActionSee, id, true
	}
	if id, found := parsePrefixedID(data, callbackAutomationRunPrefix); found {
		return automationActionRun, id, true
	}
	if id, found := parsePrefixedID(data, callbackAutomationPrefix); found {
		return automationActionPick, id, true
	}
	return "", 0, false
}

func automationDraftPick(st fsmState) bool {
	if st.Step != stepOps {
		return false
	}
	return st.Flow == domain.CommandNewAutomation || st.Flow == domain.CommandResetAutomation
}

func automationLoopKeyboard(ctx context.Context) *models.InlineKeyboardMarkup {
	c := copyFrom(ctx)
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{
				{Text: c.AutomationAdd, CallbackData: callbackAutomationAdd},
				{Text: c.AutomationSpend, CallbackData: callbackAutomationSpend},
				{Text: c.AutomationFill, CallbackData: callbackAutomationFill},
			},
			{{Text: c.AutomationFinish, CallbackData: callbackAutomationFinish}},
		},
	}
}

func automationBankKeyboard(banks []domain.Bank) *models.InlineKeyboardMarkup {
	return idKeyboard(callbackAutomationBankPrefix, banks)
}

func automationListKeyboard(automations []domain.Automation) *models.InlineKeyboardMarkup {
	return automationPickKeyboard(callbackAutomationPrefix, automations)
}

func automationPickKeyboard(prefix string, automations []domain.Automation) *models.InlineKeyboardMarkup {
	rows := make([][]models.InlineKeyboardButton, 0, len(automations))
	for _, automation := range automations {
		rows = append(rows, []models.InlineKeyboardButton{{
			Text:         automation.Name,
			CallbackData: prefix + strconv.FormatInt(automation.ID, 10),
		}})
	}
	return &models.InlineKeyboardMarkup{InlineKeyboard: rows}
}

func deleteAutomationConfirmKeyboard(ctx context.Context) *models.InlineKeyboardMarkup {
	c := copyFrom(ctx)
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{{
			{Text: c.Yes, CallbackData: callbackAutomationDelOK},
			{Text: c.No, CallbackData: callbackAutomationDelNo},
		}},
	}
}

func automationActionKeyboard(ctx context.Context, id int64) *models.InlineKeyboardMarkup {
	c := copyFrom(ctx)
	sid := strconv.FormatInt(id, 10)
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{
			{{Text: c.AutomationSee, CallbackData: callbackAutomationSeePrefix + sid}},
			{{Text: c.AutomationRun, CallbackData: callbackAutomationRunPrefix + sid}},
		},
	}
}

func runAutomationConfirmKeyboard(ctx context.Context) *models.InlineKeyboardMarkup {
	c := copyFrom(ctx)
	return &models.InlineKeyboardMarkup{
		InlineKeyboard: [][]models.InlineKeyboardButton{{
			{Text: c.Yes, CallbackData: callbackAutomationRunOK},
			{Text: c.No, CallbackData: callbackAutomationRunNo},
		}},
	}
}

func automationLoopText(ctx context.Context, st fsmState, extra string) string {
	parts := []string{copyFrom(ctx).AutomationNotApplied}
	if extra != "" {
		parts = append(parts, extra)
	}
	if len(st.Steps) > 0 {
		parts = append(parts, draftCard(ctx, st))
	}
	return strings.Join(parts, "\n")
}

func draftCard(ctx context.Context, st fsmState) string {
	lines := make([]string, 0, len(st.Steps)+1)
	lines = append(lines, st.Name)
	c := copyFrom(ctx)
	for _, step := range st.Steps {
		amount := domain.FormatMoney(domain.Money(step.AmountCents), step.Currency)
		name := step.BankName
		if name == "" {
			name = c.AutomationMissingBank
		}
		switch step.Kind {
		case domain.AutomationKindSpend:
			lines = append(lines, c.AutomationSpendLine(name, amount))
		case domain.AutomationKindFill:
			lines = append(lines, c.AutomationFillLine(name, amount))
		default:
			lines = append(lines, c.AutomationAddLine(name, amount))
		}
	}
	return strings.Join(lines, "\n")
}

func (h *Bot) sweepTyped(ctx context.Context, b *bot.Bot, chatID int64, st fsmState) fsmState {
	deleteMessages(ctx, b, chatID, st.SweepIDs)
	st.SweepIDs = nil
	return st
}

func draftAutomationSteps(steps []fsmDraftStep) []domain.AutomationStep {
	out := make([]domain.AutomationStep, len(steps))
	for i, step := range steps {
		out[i] = domain.AutomationStep{
			Kind:        step.Kind,
			BankID:      step.BankID,
			Currency:    step.Currency,
			AmountCents: domain.Money(step.AmountCents),
		}
	}
	return out
}
