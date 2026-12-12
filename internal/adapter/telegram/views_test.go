package telegram

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/telegram/mocks"
	"finbot/internal/domain"
	"finbot/internal/text"
)

func TestViewCommandFlow(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{
		ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}, IncludeInTotal: true,
	}
	gifts := domain.Bank{
		ID: 8, UserID: userID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 1250}}, IncludeInTotal: false,
	}
	usd := []domain.CurrencyTotal{{Currency: domain.CurrencyUSD, Amount: 5000}}

	tests := []struct {
		name     string
		text     string
		setup    func(*mocks.MockService, *mocks.MockCache, *mocks.MockHTTPClient, *string)
		wantText []string
		wantCB   string
		notText  []string
	}{
		{
			name: "bank no banks",
			text: "/bank",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(nil, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{text.NoBanks},
		},
		{
			name: "banks no banks",
			text: "/banks",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(nil, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{text.NoBanks},
		},
		{
			name: "all no banks",
			text: "/all",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().All(anyCtx, userID).Return(nil, nil, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{text.NoBanks},
		},
		{
			name: "total no banks is zero",
			text: "/total",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().Total(anyCtx, userID).Return([]domain.CurrencyTotal{{Currency: domain.CurrencyUSD}}, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{text.Total([]string{"$0.00"})},
			notText:  []string{text.NoBanks},
		},
		{
			name: "bank picker",
			text: "/bank",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday}, nil)
				expectFSMSet(t, cache, ctx, key, fsmState{Flow: domain.CommandBank, Step: stepBank})
				expectSendMessage(t, client, sent)
			},
			wantText: []string{text.AskBank},
			wantCB:   callbackBankPrefix + "7",
		},
		{
			name: "bank name shortcut",
			text: "/bank Holiday",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{"Holiday (in total):\n• $50.00"},
		},
		{
			name: "bank spaced name shortcut",
			text: "/bank Holiday Fund",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				fund := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday Fund", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 100}}, IncludeInTotal: false}
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday Fund").Return(fund, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{"Holiday Fund (not in total):\n• $1.00"},
		},
		{
			name: "bank unknown",
			text: "/bank Missing",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Missing").Return(domain.Bank{}, domain.ErrBankNotFound)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{text.UnknownBank("Missing")},
		},
		{
			name: "bank mention shortcut",
			text: "/bank@finbot Holiday",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{"Holiday (in total):\n• $50.00"},
		},
		{
			name: "banks lists excluded separately from total flag",
			text: "/banks",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday, gifts}, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{
				"Holiday (in total):\n• $50.00",
				"Gifts (not in total):\n• $12.50",
			},
			notText: []string{text.Total([]string{"$50.00"}), text.Total([]string{"$62.50"})},
		},
		{
			name: "total is included banks only",
			text: "/total",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().Total(anyCtx, userID).Return(usd, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{text.Total([]string{"$50.00"})},
			notText:  []string{"12.50", "Gifts"},
		},
		{
			name: "total lists each currency",
			text: "/total",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().Total(anyCtx, userID).Return([]domain.CurrencyTotal{
					{Currency: domain.CurrencyUSD, Amount: 1000},
					{Currency: domain.CurrencyUSDT, Amount: 2000},
				}, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{text.Total([]string{"$10.00", "20.00 USDT"})},
			notText:  []string{"$30.00", "30.00"},
		},
		{
			name: "all lists excluded banks but total excludes them",
			text: "/all",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().All(anyCtx, userID).Return([]domain.Bank{holiday, gifts}, usd, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: []string{
				"Holiday (in total):\n• $50.00",
				"Gifts (not in total):\n• $12.50",
				text.Total([]string{"$50.00"}),
			},
			notText: []string{text.Total([]string{"$62.50"}), "30.00"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent string
			b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
				tt.setup(svc, cache, client, &sent)
			})
			b.ProcessUpdate(ctx, commandUpdate(tt.text))
			require.Contains(t, sent, "42")
			for _, want := range tt.wantText {
				require.Contains(t, sent, want)
			}
			if tt.wantCB != "" {
				require.Contains(t, sent, tt.wantCB)
			}
			for _, not := range tt.notText {
				require.NotContains(t, sent, not)
			}
		})
	}
}

func TestBankPendingNameShowsCard(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}, IncludeInTotal: true}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{Flow: domain.CommandBank, Step: stepBank}), true, nil)
		svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("Holiday"))
	require.Contains(t, sent, "Holiday (in total):\n• $50.00")
}

func TestBankCallbackShowsCard(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}, IncludeInTotal: true}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{Flow: domain.CommandBank, Step: stepBank}), true, nil)
		svc.EXPECT().Get(anyCtx, userID, testBankID).Return(holiday, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackBankPrefix+"7"))
	require.Contains(t, sent, "Holiday (in total):\n• $50.00")
}

func TestBankCardRendersCurrency(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		bank domain.Bank
		want string
	}{
		{
			name: "usd",
			bank: domain.Bank{Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 1000}}, IncludeInTotal: true},
			want: "Holiday (in total):\n• $10.00",
		},
		{
			name: "uah",
			bank: domain.Bank{Name: "Cash", Balances: []domain.Balance{{Currency: "UAH", Amount: 1000}}, IncludeInTotal: true},
			want: "Cash (in total):\n• 10.00 UAH",
		},
		{
			name: "negative usd",
			bank: domain.Bank{Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: -100}}, IncludeInTotal: false},
			want: "Holiday (not in total):\n• -$1.00",
		},
		{
			name: "two balances and one include flag",
			bank: domain.Bank{
				Name: "Holiday", IncludeInTotal: true,
				Balances: []domain.Balance{
					{Currency: domain.CurrencyUSD, Amount: 24000},
					{Currency: domain.CurrencyUSDT, Amount: 60000},
				},
			},
			want: "Holiday (in total):\n• $240.00\n• 600.00 USDT",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, bankCard(ctx, tt.bank))
		})
	}
}

func TestCommandAtStartViews(t *testing.T) {
	tests := []struct {
		cmd  string
		text string
		want bool
	}{
		{cmd: domain.CommandBank, text: "/bank", want: true},
		{cmd: domain.CommandBank, text: "/bank Holiday", want: true},
		{cmd: domain.CommandBank, text: "/bankfoo", want: false},
		{cmd: domain.CommandBanks, text: "/banks", want: true},
		{cmd: domain.CommandTotal, text: "/total", want: true},
		{cmd: domain.CommandAll, text: "/all", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			require.Equal(t, tt.want, commandAtStart(tt.cmd)(commandUpdate(tt.text)))
		})
	}
}
