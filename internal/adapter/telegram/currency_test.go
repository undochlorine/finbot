package telegram

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/telegram/mocks"
	"finbot/internal/domain"
	"finbot/internal/text"
)

func TestCurrencyChoices(t *testing.T) {
	defaults := []string{domain.CurrencyEUR, domain.CurrencyUSD, domain.CurrencyUSDT}
	tests := []struct {
		name string
		last string
		want []string
	}{
		{name: "missing", want: defaults},
		{name: "invalid", last: "BTC", want: defaults},
		{name: "blank", last: "  ", want: defaults},
		{name: "usd", last: "usd", want: defaults},
		{name: "eur", last: domain.CurrencyEUR, want: defaults},
		{name: "usdt", last: domain.CurrencyUSDT, want: defaults},
		{name: "uah", last: "uah", want: []string{domain.CurrencyEUR, domain.CurrencyUSD, domain.CurrencyUSDT, "UAH"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, currencyChoices(tt.last))
		})
	}
}

func TestNewBankInvalidCurrencyStays(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow:     domain.CommandNewBank,
			Step:     stepCurrency,
			Name:     "Holiday",
			Include:  true,
			PromptID: testPromptID,
		}), true, nil)
		svc.EXPECT().LastCurrency(anyCtx, userID).Return(domain.CurrencyUSD, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow:     domain.CommandNewBank,
			Step:     stepCurrency,
			Name:     "Holiday",
			Include:  true,
			PromptID: testPromptID,
			SweepIDs: []int{testUserMsgID},
		})
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdateID("btc", testUserMsgID))
	require.Contains(t, sent, text.InvalidCurrency)
	requireCallbackOrder(t, sent, domain.CurrencyEUR, domain.CurrencyUSD, domain.CurrencyUSDT)
	require.NotContains(t, sent, callbackCCYPrefix+"UAH")
}

func TestNewBankCurrencyCreatesAndSweeps(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow:     domain.CommandNewBank,
			Step:     stepCurrency,
			Name:     "Holiday",
			Include:  false,
			PromptID: testPromptID,
		}), true, nil)
		svc.EXPECT().
			CreateBank(anyCtx, userID, "Holiday", false, "UAH").
			Return(domain.Bank{Name: "Holiday", Balances: []domain.Balance{{Currency: "UAH", Amount: 0}}}, nil)
		expectDeleteMessages(t, client)
		expectEditMessage(t, client, &sent)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
	})
	b.ProcessUpdate(ctx, commandUpdateID("uah", testUserMsgID))
	require.Contains(t, sent, text.BankCreated("Holiday", "UAH", false))
	require.Contains(t, sent, "• 0.00 UAH")
}

func TestNewBankCancelOnCurrencyWritesNothing(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(_ *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandNewBank, Step: stepCurrency, Name: "Holiday", Include: true, PromptID: testPromptID,
		}), true, nil)
		expectDeleteMessages(t, client)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/cancel"))
	require.Contains(t, sent, text.Canceled)
}

func requireCallbackOrder(t *testing.T, body string, codes ...string) {
	t.Helper()
	prev := -1
	for _, code := range codes {
		at := strings.Index(body, callbackCCYPrefix+code)
		require.Greater(t, at, prev, code)
		prev = at
	}
}
