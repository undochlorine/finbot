package telegram

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/telegram/mocks"
	"finbot/internal/domain"
	"finbot/internal/text"
)

func TestDeleteCommandFlow(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}

	tests := []struct {
		name     string
		text     string
		setup    func(*mocks.MockService, *mocks.MockCache, *mocks.MockHTTPClient, *string)
		wantText string
		wantCB   []string
	}{
		{
			name: "no banks",
			text: "/delete",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(nil, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.NoBanks,
		},
		{
			name: "picker",
			text: "/delete",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday}, nil)
				expectFSMSet(t, cache, ctx, key, fsmState{Flow: domain.CommandDelete, Step: stepBank})
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskBank,
			wantCB:   []string{callbackDeletePrefix + "7"},
		},
		{
			name: "name shortcut asks confirm",
			text: "/delete Holiday",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				expectFSMSet(t, cache, ctx, key, deleteConfirmState(holiday))
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskDeleteConfirm("Holiday"),
			wantCB:   []string{callbackDeleteYes + "7", callbackDeleteNo + "7"},
		},
		{
			name: "spaced name shortcut",
			text: "/delete Holiday Fund",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				fund := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday Fund"}
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday Fund").Return(fund, nil)
				expectFSMSet(t, cache, ctx, key, deleteConfirmState(fund))
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskDeleteConfirm("Holiday Fund"),
			wantCB:   []string{callbackDeleteYes + "7", callbackDeleteNo + "7"},
		},
		{
			name: "unknown bank",
			text: "/delete Missing",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Missing").Return(domain.Bank{}, domain.ErrBankNotFound)
				expectSendMessage(t, client, sent)
			},
			wantText: text.UnknownBank("Missing"),
		},
		{
			name: "mention shortcut",
			text: "/delete@finbot Holiday",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				expectFSMSet(t, cache, ctx, key, deleteConfirmState(holiday))
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskDeleteConfirm("Holiday"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent string
			b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
				tt.setup(svc, cache, client, &sent)
			})
			b.ProcessUpdate(ctx, commandUpdate(tt.text))
			require.Contains(t, sent, tt.wantText)
			require.Contains(t, sent, "42")
			for _, cb := range tt.wantCB {
				require.Contains(t, sent, cb)
			}
		})
	}
}

func TestDeletePendingBankName(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday"}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{Flow: domain.CommandDelete, Step: stepBank}), true, nil)
		svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
		expectFSMSet(t, cache, ctx, key, deleteConfirmState(holiday))
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("Holiday"))
	require.Contains(t, sent, text.AskDeleteConfirm("Holiday"))
}

func TestDeletePendingConfirmYes(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday"}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, deleteConfirmState(holiday)), true, nil)
		svc.EXPECT().Delete(anyCtx, userID, testBankID).Return(nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate(domain.Yes))
	require.Contains(t, sent, text.BankDeleted("Holiday"))
}

func TestDeletePendingConfirmNo(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday"}
	var sent string

	b := newTestBot(t, ctx, func(_ *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, deleteConfirmState(holiday)), true, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate(domain.No))
	require.Contains(t, sent, text.DeleteCancelled)
}

func TestDeletePendingConfirmInvalid(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday"}
	var sent string

	b := newTestBot(t, ctx, func(_ *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, deleteConfirmState(holiday)), true, nil)
		expectFSMSet(t, cache, ctx, key, deleteConfirmState(holiday))
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("maybe"))
	require.Contains(t, sent, text.AskDeleteConfirm("Holiday"))
}

func TestDeleteCallbackAsksConfirm(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday"}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{Flow: domain.CommandDelete, Step: stepBank}), true, nil)
		svc.EXPECT().Get(anyCtx, userID, testBankID).Return(holiday, nil)
		expectFSMSet(t, cache, ctx, key, deleteConfirmState(holiday))
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackDeletePrefix+"7"))
	require.Contains(t, sent, text.AskDeleteConfirm("Holiday"))
	require.Contains(t, sent, callbackDeleteYes+"7")
}

func TestDeleteCallbackYesDeletes(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday"}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, deleteConfirmState(holiday)), true, nil)
		svc.EXPECT().Delete(anyCtx, userID, testBankID).Return(nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackDeleteYes+"7"))
	require.Contains(t, sent, text.BankDeleted("Holiday"))
}

func TestDeleteCallbackNoCancels(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday"}
	var sent string

	b := newTestBot(t, ctx, func(_ *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, deleteConfirmState(holiday)), true, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackDeleteNo+"7"))
	require.Contains(t, sent, text.DeleteCancelled)
}

func TestDeleteNotFound(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday"}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, deleteConfirmState(holiday)), true, nil)
		svc.EXPECT().Delete(anyCtx, userID, testBankID).Return(domain.ErrBankNotFound)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate(domain.Yes))
	require.Contains(t, sent, text.UnknownBank("Holiday"))
}

func TestCommandAtStartDelete(t *testing.T) {
	require.True(t, commandAtStart(domain.CommandDelete)(commandUpdate("/"+domain.CommandDelete)))
	require.True(t, commandAtStart(domain.CommandDelete)(commandUpdate("/"+domain.CommandDelete+" Holiday")))
	require.False(t, commandAtStart(domain.CommandDelete)(commandUpdate("/"+domain.CommandDelete+"foo")))
}
