package telegram

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/telegram/mocks"
	"finbot/internal/domain"
	"finbot/internal/text"
)

const testAutomationID int64 = 3

func TestNewAutomationAsksName(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(_ *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		expectFSMSet(t, cache, ctx, key, fsmState{Flow: domain.CommandNewAutomation, Step: stepName})
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/newautomation"))
	require.Contains(t, sent, text.NewAutomationAskName)
}

func TestNewAutomationShortcutSaysOperationsAreNotApplied(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday"}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().
			GetAutomationByName(anyCtx, userID, "Salary").
			Return(domain.Automation{}, domain.ErrAutomationNotFound)
		svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday}, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandNewAutomation, Step: stepOps, Name: "Salary",
		})
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/newautomation Salary"))
	require.Contains(t, sent, text.AutomationNotApplied)
	require.Contains(t, sent, callbackAutomationAdd)
	require.Contains(t, sent, callbackAutomationSpend)
	require.Contains(t, sent, callbackAutomationFinish)
}

func TestNewAutomationDuplicateNameStaysOnNameStep(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().
			GetAutomationByName(anyCtx, userID, "Salary").
			Return(domain.Automation{ID: testAutomationID, Name: "Salary"}, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{Flow: domain.CommandNewAutomation, Step: stepName})
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/newautomation Salary"))
	require.Contains(t, sent, text.AutomationNameTaken("Salary"))
	require.NotContains(t, sent, callbackAutomationFinish)
}

func TestNewAutomationFinishEmptyDoesNotCreate(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandNewAutomation, Step: stepOps, Name: "Salary", PromptID: testPromptID,
		}), true, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandNewAutomation, Step: stepOps, Name: "Salary", PromptID: testPromptID,
		})
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackAutomationFinish))
	require.Contains(t, sent, text.NeedAutomationStep)
	require.Contains(t, sent, callbackAutomationFinish)
}

func TestNewAutomationAmountDeletesTypedMessage(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandNewAutomation, Step: stepAmount, Name: "Salary",
			Kind: domain.AutomationKindAdd, BankID: testBankID, Currency: domain.CurrencyUSD,
			PromptID: testPromptID,
		}), true, nil)
		svc.EXPECT().Get(anyCtx, userID, testBankID).Return(domain.Bank{ID: testBankID, Name: "Holiday"}, nil)
		expectDeleteMessages(t, client)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandNewAutomation, Step: stepOps, Name: "Salary",
			PromptID: testPromptID,
			Steps: []fsmDraftStep{{
				Kind: domain.AutomationKindAdd, BankID: testBankID, BankName: "Holiday",
				Currency: domain.CurrencyUSD, AmountCents: 25000,
			}},
		})
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdateID("250", testUserMsgID))
	require.Contains(t, sent, text.AutomationAddLine("Holiday", "$250.00"))
	require.Contains(t, sent, callbackAutomationFinish)
}

func TestNewAutomationFinishCreatesDraftSteps(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	steps := []fsmDraftStep{{
		Kind: domain.AutomationKindAdd, BankID: testBankID, BankName: "Holiday",
		Currency: domain.CurrencyUSD, AmountCents: 25000,
	}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandNewAutomation, Step: stepOps, Name: "Salary",
			Steps: steps, PromptID: testPromptID,
		}), true, nil)
		svc.EXPECT().
			CreateAutomation(anyCtx, userID, "Salary", []domain.AutomationStep{{
				Kind: domain.AutomationKindAdd, BankID: testBankID,
				Currency: domain.CurrencyUSD, AmountCents: 25000,
			}}).
			Return(domain.Automation{ID: testAutomationID, Name: "Salary"}, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackAutomationFinish))
	require.Contains(t, sent, text.AutomationCreated("Salary"))
}

func TestResetAutomationCancelDoesNotReset(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandResetAutomation, Step: stepOps, Name: "Salary",
			AutomationID: testAutomationID, PromptID: testPromptID,
			Steps: []fsmDraftStep{{
				Kind: domain.AutomationKindSpend, BankID: testBankID, Currency: domain.CurrencyUSD, AmountCents: 2000,
			}},
		}), true, nil)
		expectDeleteMessages(t, client)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/cancel"))
	require.Contains(t, sent, text.Canceled)
}

func TestAutomationsSendsOneButtonPerName(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().ListAutomations(anyCtx, userID).Return([]domain.Automation{
			{ID: 3, Name: "Salary"},
			{ID: 4, Name: "Rent"},
		}, nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/automations"))
	require.Contains(t, sent, callbackAutomationPrefix+"3")
	require.Contains(t, sent, callbackAutomationPrefix+"4")
	require.Contains(t, sent, "Salary")
	require.Contains(t, sent, "Rent")
}

func TestAutomationsLeavesInFlightFlow(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandAdd, Step: stepBank, PromptID: testPromptID,
		}), true, nil).Maybe()
		svc.EXPECT().ListAutomations(anyCtx, userID).Return([]domain.Automation{
			{ID: testAutomationID, Name: "Salary"},
		}, nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/automations"))
	require.Contains(t, sent, "Salary")
}

func TestSeeOperationsFormatsAddAndSpend(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().GetAutomation(anyCtx, userID, testAutomationID).Return(domain.Automation{
			ID: testAutomationID, Name: "Salary",
			Steps: []domain.AutomationStep{
				{Kind: domain.AutomationKindAdd, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 25000},
				{Kind: domain.AutomationKindSpend, BankID: 8, Currency: domain.CurrencyUSD, AmountCents: 2000},
			},
		}, nil)
		svc.EXPECT().Get(anyCtx, userID, int64(7)).Return(domain.Bank{ID: 7, Name: "Holiday"}, nil)
		svc.EXPECT().Get(anyCtx, userID, int64(8)).Return(domain.Bank{ID: 8, Name: "Live"}, nil)
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackAutomationPrefix+"3"))
	require.Contains(t, sent, "Salary")
	require.Contains(t, sent, text.AutomationAddLine("Holiday", "$250.00"))
	require.Contains(t, sent, text.AutomationSpendLine("Live", "$20.00"))
}

func TestSeeOperationsMarksMissingBank(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().GetAutomation(anyCtx, userID, testAutomationID).Return(domain.Automation{
			ID: testAutomationID, Name: "Salary",
			Steps: []domain.AutomationStep{
				{Kind: domain.AutomationKindAdd, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 25000},
			},
		}, nil)
		svc.EXPECT().Get(anyCtx, userID, int64(7)).Return(domain.Bank{}, domain.ErrBankNotFound)
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackAutomationPrefix+"3"))
	require.Contains(t, sent, text.AutomationAddLine(text.AutomationMissingBank, "$250.00"))
}

func TestNewAutomationZeroBanksPointsAtNewBank(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().
			GetAutomationByName(anyCtx, userID, "Salary").
			Return(domain.Automation{}, domain.ErrAutomationNotFound)
		svc.EXPECT().List(anyCtx, userID).Return(nil, nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/newautomation Salary"))
	require.Contains(t, sent, text.NoBanks)
}

func TestDeleteAutomationConfirmDeletesAutomationOnly(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandDeleteAutomation, Step: stepConfirm, Name: "Salary",
			AutomationID: testAutomationID, PromptID: testPromptID,
		}), true, nil)
		svc.EXPECT().DeleteAutomation(anyCtx, userID, testAutomationID).Return(nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackAutomationDelOK))
	require.Contains(t, sent, text.AutomationDeleted("Salary"))
}
