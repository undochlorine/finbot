package telegram

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/telegram/mocks"
	"finbot/internal/domain"
	"finbot/internal/service"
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
	require.Contains(t, sent, callbackAutomationFill)
	require.Contains(t, sent, text.AutomationFill)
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

func TestAutomationTapShowsSeeAndRun(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().GetAutomation(anyCtx, userID, testAutomationID).Return(domain.Automation{
			ID: testAutomationID, Name: "Salary",
		}, nil)
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackAutomationPrefix+"3"))
	require.Contains(t, sent, "Salary")
	require.Contains(t, sent, text.AutomationSee)
	require.Contains(t, sent, text.AutomationRun)
	require.Contains(t, sent, "v1:automation:see:3")
	require.Contains(t, sent, "v1:automation:run:3")
	require.Contains(t, sent, `[{"text":"`+text.AutomationSee+`"`)
	require.Contains(t, sent, `[{"text":"`+text.AutomationRun+`"`)
	require.NotContains(t, sent, text.AutomationAddLine("Holiday", "$250.00"))
}

func TestSeeOperationsFormatsFillToCap(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().GetAutomation(anyCtx, userID, testAutomationID).Return(domain.Automation{
			ID: testAutomationID, Name: "Salary",
			Steps: []domain.AutomationStep{
				{Kind: domain.AutomationKindFill, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 50000},
			},
		}, nil)
		svc.EXPECT().Get(anyCtx, userID, int64(7)).Return(domain.Bank{ID: 7, Name: "Unplanned"}, nil)
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:see:3"))
	require.Contains(t, sent, "Salary")
	require.Contains(t, sent, text.AutomationFillLine("Unplanned", "$500.00"))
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
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:see:3"))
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
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:see:3"))
	require.Contains(t, sent, text.AutomationAddLine(text.AutomationMissingBank, "$250.00"))
}

func TestRunAutomationShowsRecipeAndConfirm(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().GetAutomation(anyCtx, userID, testAutomationID).Return(domain.Automation{
			ID: testAutomationID, Name: "Salary",
			Steps: []domain.AutomationStep{
				{Kind: domain.AutomationKindAdd, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 25000},
			},
		}, nil)
		svc.EXPECT().Get(anyCtx, userID, int64(7)).Return(domain.Bank{
			ID: 7, Name: "Holiday",
			Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 10000}},
		}, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandAutomations, Step: stepConfirm, Name: "Salary",
			AutomationID: testAutomationID,
		})
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:run:3"))
	require.Contains(t, sent, text.AskRunAutomationConfirm("Salary")+"\n"+
		text.AutomationConfirmAddLine("Holiday", "$100.00", "$250.00"))
	require.NotContains(t, sent, text.AutomationAddLine("Holiday", "$250.00"))
	require.Contains(t, sent, "v1:automation:run:ok")
	require.Contains(t, sent, "v1:automation:run:no")
	require.Contains(t, sent, text.Yes)
	require.Contains(t, sent, text.No)
}

func TestRunAutomationConfirmShowsFillRecipe(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().GetAutomation(anyCtx, userID, testAutomationID).Return(domain.Automation{
			ID: testAutomationID, Name: "Salary",
			Steps: []domain.AutomationStep{
				{Kind: domain.AutomationKindFill, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 50000},
			},
		}, nil)
		svc.EXPECT().Get(anyCtx, userID, int64(7)).Return(domain.Bank{
			ID: 7, Name: "Unplanned",
			Balances: []domain.Balance{
				{Currency: domain.CurrencyUSDT, Amount: 0},
				{Currency: domain.CurrencyEUR, Amount: 46300},
			},
		}, nil)
		svc.EXPECT().PreviewFill(anyCtx, userID, int64(7), domain.CurrencyUSD, domain.Money(50000)).
			Return(domain.Money(0), domain.Money(3700), nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandAutomations, Step: stepConfirm, Name: "Salary",
			AutomationID: testAutomationID,
		})
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:run:3"))
	require.Contains(t, sent, text.AskRunAutomationConfirm("Salary")+"\n"+
		text.AutomationConfirmFillLine("Unplanned", "$0.00", "$500.00", "$37.00"))
	require.NotContains(t, sent, "463.00 EUR")
}

func TestRunAutomationRateUnavailableWritesNothing(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandAutomations, Step: stepConfirm, Name: "Salary",
			AutomationID: testAutomationID, PromptID: testPromptID,
		}), true, nil)
		svc.EXPECT().Run(anyCtx, userID, testAutomationID).
			Return(domain.Automation{}, nil, service.ErrRateUnavailable)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:run:ok"))
	require.Contains(t, sent, text.RateUnavailable)
}

func TestRunAutomationConfirmShowsSpendBalance(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().GetAutomation(anyCtx, userID, testAutomationID).Return(domain.Automation{
			ID: testAutomationID, Name: "Salary",
			Steps: []domain.AutomationStep{
				{Kind: domain.AutomationKindSpend, BankID: 8, Currency: domain.CurrencyUSD, AmountCents: 2000},
			},
		}, nil)
		svc.EXPECT().Get(anyCtx, userID, int64(8)).Return(domain.Bank{
			ID: 8, Name: "Live",
			Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 4000}},
		}, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandAutomations, Step: stepConfirm, Name: "Salary",
			AutomationID: testAutomationID,
		})
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:run:3"))
	require.Contains(t, sent, text.AutomationConfirmSpendLine("Live", "$40.00", "$20.00"))
}

func TestRunAutomationNoWritesNothing(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandAutomations, Step: stepConfirm, Name: "Salary",
			AutomationID: testAutomationID, PromptID: testPromptID,
		}), true, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:run:no"))
	require.Contains(t, sent, text.AutomationRunCancelled)
}

func TestRunAutomationYesAppliesOnce(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	automation := domain.Automation{
		ID: testAutomationID, Name: "Salary",
		Steps: []domain.AutomationStep{
			{Kind: domain.AutomationKindAdd, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 25000},
		},
	}
	results := []domain.AutomationResult{{
		Kind: domain.AutomationKindAdd, BankName: "Holiday", Currency: domain.CurrencyUSD,
		Amount: 25000, Before: 10000, After: 35000,
	}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandAutomations, Step: stepConfirm, Name: "Salary",
			AutomationID: testAutomationID, PromptID: testPromptID,
		}), true, nil)
		svc.EXPECT().Run(anyCtx, userID, testAutomationID).Return(automation, results, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:run:ok"))
	require.Contains(t, sent, text.AutomationRan("Salary"))
	require.Contains(t, sent, text.AutomationResultLine("Holiday", "$100.00", "$350.00"))
	require.NotContains(t, sent, text.AutomationAddLine("Holiday", "$250.00"))
}

func TestRunAutomationYesShowsFillBeforeAndAfter(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	automation := domain.Automation{
		ID: testAutomationID, Name: "Salary",
		Steps: []domain.AutomationStep{
			{Kind: domain.AutomationKindFill, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 50000},
		},
	}
	results := []domain.AutomationResult{{
		Kind: domain.AutomationKindFill, BankName: "Unplanned", Currency: domain.CurrencyUSD,
		Amount: 3700, Before: 0, After: 3700,
	}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandAutomations, Step: stepConfirm, Name: "Salary",
			AutomationID: testAutomationID, PromptID: testPromptID,
		}), true, nil)
		svc.EXPECT().Run(anyCtx, userID, testAutomationID).Return(automation, results, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:run:ok"))
	require.Contains(t, sent, text.AutomationRan("Salary"))
	require.Contains(t, sent, text.AutomationResultLine("Unplanned", "$0.00", "$37.00"))
}

func TestRunAutomationStaleYesDoesNotCallRunTwice(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	st := fsmState{
		Flow: domain.CommandAutomations, Step: stepConfirm, Name: "Salary",
		AutomationID: testAutomationID, PromptID: testPromptID,
	}
	automation := domain.Automation{
		ID: testAutomationID, Name: "Salary",
		Steps: []domain.AutomationStep{
			{Kind: domain.AutomationKindAdd, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 25000},
		},
	}
	results := []domain.AutomationResult{{
		Kind: domain.AutomationKindAdd, BankName: "Holiday", Currency: domain.CurrencyUSD,
		Amount: 25000, Before: 10000, After: 35000,
	}}
	var first, second string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, st), true, nil).Once()
		cache.EXPECT().Get(anyCtx, key).Return(nil, false, nil).Once()
		svc.EXPECT().Run(anyCtx, userID, testAutomationID).Return(automation, results, nil).Once()
		cache.EXPECT().Delete(anyCtx, key).Return(nil).Once()
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &first)
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &second)
	})
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:run:ok"))
	b.ProcessUpdate(ctx, callbackUpdate("v1:automation:run:ok"))
	require.Contains(t, first, text.AutomationRan("Salary"))
	require.Contains(t, second, text.FlowExpired)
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
