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

func TestParseTransferTriple(t *testing.T) {
	tests := []struct {
		name       string
		payload    string
		wantFrom   string
		wantTo     string
		wantAmount string
		ok         bool
	}{
		{name: "empty"},
		{name: "from only", payload: "Holiday"},
		{name: "from and to", payload: "Holiday Gifts"},
		{name: "triple", payload: "Holiday Gifts 50", wantFrom: "Holiday", wantTo: "Gifts", wantAmount: "50", ok: true},
		{name: "decimal", payload: "Holiday Gifts 12.50", wantFrom: "Holiday", wantTo: "Gifts", wantAmount: "12.50", ok: true},
		{name: "extra spaces", payload: "  Holiday   Gifts  50  ", wantFrom: "Holiday", wantTo: "Gifts", wantAmount: "50", ok: true},
		{name: "from plus amount is not a triple", payload: "Holiday 50"},
		{name: "four tokens", payload: "Holiday Fund Gifts 50"},
		{name: "invalid amount", payload: "Holiday Gifts abc"},
		{name: "dollar token", payload: "Holiday Gifts $100"},
		{name: "iso token", payload: "Holiday Gifts 100 USD"},
		{name: "zero is a number", payload: "Holiday Gifts 0", wantFrom: "Holiday", wantTo: "Gifts", wantAmount: "0", ok: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to, amount, ok := parseTransferTriple(tt.payload)
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.wantFrom, from)
			require.Equal(t, tt.wantTo, to)
			require.Equal(t, tt.wantAmount, amount)
		})
	}
}

func TestTransferCommandFlow(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}
	gifts := domain.Bank{ID: 8, UserID: userID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 2500}}}
	both := []domain.Bank{holiday, gifts}

	tests := []struct {
		name     string
		text     string
		setup    func(*mocks.MockService, *mocks.MockCache, *mocks.MockHTTPClient, *string)
		wantText string
		wantCB   []string
	}{
		{
			name: "no banks",
			text: "/transfer",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(nil, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.NoBanks,
		},
		{
			name: "one bank with one currency does not convert",
			text: "/transfer",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday}, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.NeedCurrencyOrBank,
		},
		{
			name: "picker",
			text: "/transfer",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil).Times(2)
				expectFSMSet(t, cache, ctx, key, fsmState{Flow: domain.CommandTransfer, Step: stepBank})
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskTransferFrom,
			wantCB:   []string{callbackTransferFromPrefix + "7", callbackTransferFromPrefix + "8"},
		},
		{
			name: "from shortcut asks to",
			text: "/transfer Holiday",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil).Times(2)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				expectFSMSet(t, cache, ctx, key, fsmState{}.withTransferFrom(holiday))
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskTransferTo("Holiday"),
			wantCB:   []string{callbackTransferToPrefix + "7", callbackTransferToPrefix + "8"},
		},
		{
			name: "spaced from name",
			text: "/transfer Holiday Fund",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				fund := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday Fund", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{fund, gifts}, nil).Times(2)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday Fund").Return(fund, nil)
				want := fsmState{}.withTransferFrom(fund)
				want.Currency = domain.CurrencyUSD
				expectFSMSet(t, cache, ctx, key, want)
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskTransferTo("Holiday Fund"),
		},
		{
			name: "triple completes",
			text: "/transfer Holiday Gifts 50",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Gifts").Return(gifts, nil)
				svc.EXPECT().Transfer(anyCtx, userID, holiday.ID, gifts.ID, domain.CurrencyUSD, domain.CurrencyUSD, domain.Money(5000), domain.Money(0)).Return(
					domain.Bank{ID: holiday.ID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 0}}},
					domain.Bank{ID: gifts.ID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 7500}}},
					nil,
				)
				cache.EXPECT().Delete(anyCtx, key).Return(nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.Transferred("Holiday", "Gifts", "$50.00", "$0.00", "$75.00"),
		},
		{
			name: "from plus amount is from name",
			text: "/transfer Holiday 50",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday 50").Return(domain.Bank{}, domain.ErrBankNotFound)
				expectSendMessage(t, client, sent)
			},
			wantText: text.UnknownBank("Holiday 50"),
		},
		{
			name: "four tokens are from name",
			text: "/transfer Holiday Fund Gifts 50",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday Fund Gifts 50").Return(domain.Bank{}, domain.ErrBankNotFound)
				expectSendMessage(t, client, sent)
			},
			wantText: text.UnknownBank("Holiday Fund Gifts 50"),
		},
		{
			name: "failed triple falls back to full remainder",
			text: "/transfer Holiday Missing 50",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Missing").Return(domain.Bank{}, domain.ErrBankNotFound)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday Missing 50").Return(domain.Bank{}, domain.ErrBankNotFound)
				expectSendMessage(t, client, sent)
			},
			wantText: text.UnknownBank("Holiday Missing 50"),
		},
		{
			name: "same bank triple",
			text: "/transfer Holiday Holiday 50",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil).Times(2)
				svc.EXPECT().Transfer(anyCtx, userID, holiday.ID, holiday.ID, domain.CurrencyUSD, domain.CurrencyUSD, domain.Money(5000), domain.Money(0)).
					Return(domain.Bank{}, domain.Bank{}, domain.ErrSameBank)
				expectSendMessage(t, client, sent)
			},
			wantText: text.SameBank,
		},
		{
			name: "zero amount triple",
			text: "/transfer Holiday Gifts 0",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Gifts").Return(gifts, nil)
				svc.EXPECT().Transfer(anyCtx, userID, holiday.ID, gifts.ID, domain.CurrencyUSD, domain.CurrencyUSD, domain.Money(0), domain.Money(0)).
					Return(domain.Bank{}, domain.Bank{}, domain.ErrInvalidAmount)
				expectSendMessage(t, client, sent)
			},
			wantText: text.InvalidAmount,
		},
		{
			name: "unknown from",
			text: "/transfer Missing",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Missing").Return(domain.Bank{}, domain.ErrBankNotFound)
				expectSendMessage(t, client, sent)
			},
			wantText: text.UnknownBank("Missing"),
		},
		{
			name: "mention shortcut",
			text: "/transfer@finbot Holiday",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(both, nil).Times(2)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				expectFSMSet(t, cache, ctx, key, fsmState{}.withTransferFrom(holiday))
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskTransferTo("Holiday"),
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

func TestTransferPendingFromName(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}
	gifts := domain.Bank{ID: 8, UserID: userID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 2500}}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{Flow: domain.CommandTransfer, Step: stepBank}), true, nil)
		svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
		svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday, gifts}, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{}.withTransferFrom(holiday))
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("Holiday"))
	require.Contains(t, sent, text.AskTransferTo("Holiday"))
}

func TestTransferPendingToName(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}
	gifts := domain.Bank{ID: 8, UserID: userID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 2500}}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{}.withTransferFrom(holiday)), true, nil)
		svc.EXPECT().GetByName(anyCtx, userID, "Gifts").Return(gifts, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{}.withTransferFrom(holiday).withTransferTo(gifts))
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("Gifts"))
	require.Contains(t, sent, text.AskTransferAmount("Holiday", "Gifts", "$"))
}

func TestTransferPendingSameBank(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{}.withTransferFrom(holiday)), true, nil)
		svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
		svc.EXPECT().LastCurrency(anyCtx, userID).Return(domain.CurrencyUSD, nil)
		want := fsmState{}.withTransferFrom(holiday)
		want.Step = stepToCurrency
		want.ToName = holiday.Name
		want.ToBankID = holiday.ID
		expectFSMSet(t, cache, ctx, key, want)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("Holiday"))
	require.Contains(t, sent, text.AskTransferDestCurrency("Holiday"))
	require.NotContains(t, sent, callbackCCYPrefix+domain.CurrencyUSD+`"`)
	require.Contains(t, sent, callbackCCYPrefix+domain.CurrencyEUR)
}

func TestTransferPendingAmount(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}
	gifts := domain.Bank{ID: 8, UserID: userID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 2500}}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{}.withTransferFrom(holiday).withTransferTo(gifts)), true, nil)
		svc.EXPECT().Transfer(anyCtx, userID, holiday.ID, gifts.ID, domain.CurrencyUSD, domain.CurrencyUSD, domain.Money(5000), domain.Money(0)).Return(
			domain.Bank{ID: holiday.ID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 0}}},
			domain.Bank{ID: gifts.ID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 7500}}},
			nil,
		)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("50"))
	require.Contains(t, sent, text.Transferred("Holiday", "Gifts", "$50.00", "$0.00", "$75.00"))
}

func TestTransferCallbackFromAsksTo(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}
	gifts := domain.Bank{ID: 8, UserID: userID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 2500}}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{Flow: domain.CommandTransfer, Step: stepBank}), true, nil)
		svc.EXPECT().Get(anyCtx, userID, testBankID).Return(holiday, nil)
		svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday, gifts}, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{}.withTransferFrom(holiday))
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackTransferFromPrefix+"7"))
	require.Contains(t, sent, text.AskTransferTo("Holiday"))
	require.Contains(t, sent, callbackTransferToPrefix+"8")
	require.Contains(t, sent, callbackTransferToPrefix+"7")
}

func TestTransferCallbackToAsksAmount(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}
	gifts := domain.Bank{ID: 8, UserID: userID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 2500}}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{}.withTransferFrom(holiday)), true, nil)
		svc.EXPECT().Get(anyCtx, userID, gifts.ID).Return(gifts, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{}.withTransferFrom(holiday).withTransferTo(gifts))
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackTransferToPrefix+"8"))
	require.Contains(t, sent, text.AskTransferAmount("Holiday", "Gifts", "$"))
}

func TestTransferHygieneEditsAndSweeps(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}
	gifts := domain.Bank{ID: 8, UserID: userID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 2500}}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow:     domain.CommandTransfer,
			Step:     stepAmount,
			Name:     holiday.Name,
			BankID:   holiday.ID,
			Currency: domain.CurrencyUSD,
			ToName:   gifts.Name,
			ToBankID: gifts.ID,
			PromptID: testPromptID,
		}), true, nil)
		svc.EXPECT().Transfer(anyCtx, userID, holiday.ID, gifts.ID, domain.CurrencyUSD, domain.CurrencyUSD, domain.Money(5000), domain.Money(0)).Return(
			domain.Bank{ID: holiday.ID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 0}}},
			domain.Bank{ID: gifts.ID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 7500}}},
			nil,
		)
		expectDeleteMessages(t, client)
		expectEditMessage(t, client, &sent)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
	})
	b.ProcessUpdate(ctx, commandUpdateID("50", testUserMsgID))
	require.Contains(t, sent, text.Transferred("Holiday", "Gifts", "$50.00", "$0.00", "$75.00"))
	require.Contains(t, sent, `"inline_keyboard":[]`)
}

func TestTransferFXConfirm(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{
		ID: testBankID, UserID: userID, Name: "Holiday",
		Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}},
	}
	gifts := domain.Bank{
		ID: 8, UserID: userID, Name: "Gifts",
		Balances: []domain.Balance{{Currency: domain.CurrencyEUR, Amount: 0}},
	}
	trip := domain.Bank{
		ID: testBankID, UserID: userID, Name: "Trips",
		Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}},
	}

	tests := []struct {
		name     string
		text     string
		setup    func(*mocks.MockService, *mocks.MockCache)
		wantText string
	}{
		{
			name: "two banks",
			text: "/transfer Holiday USD Gifts EUR 10",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache) {
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday, gifts}, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "Gifts").Return(gifts, nil)
				svc.EXPECT().Convert(anyCtx, domain.CurrencyUSD, domain.CurrencyEUR, domain.Money(1000)).
					Return(domain.Money(2000), "2", nil)
				expectFSMSet(t, cache, ctx, key, fsmState{
					Flow: domain.CommandTransfer, Step: stepConfirm,
					Name: "Holiday", BankID: holiday.ID, Currency: domain.CurrencyUSD,
					ToName: "Gifts", ToBankID: gifts.ID, ToCurrency: domain.CurrencyEUR,
					Amount: "10", SourceCents: 1000, DestCents: 2000, Rate: "2",
				})
			},
			wantText: text.ConfirmTransfer("$10.00", "Holiday", "Gifts", "€20.00", "2"),
		},
		{
			name: "same bank",
			text: "/transfer Trips USD PLN 10",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache) {
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{trip}, nil)
				svc.EXPECT().GetByName(anyCtx, userID, "PLN").Return(domain.Bank{}, domain.ErrBankNotFound)
				svc.EXPECT().GetByName(anyCtx, userID, "Trips").Return(trip, nil)
				svc.EXPECT().Convert(anyCtx, domain.CurrencyUSD, "PLN", domain.Money(1000)).
					Return(domain.Money(4000), "4", nil)
				expectFSMSet(t, cache, ctx, key, fsmState{
					Flow: domain.CommandTransfer, Step: stepConfirm,
					Name: "Trips", BankID: trip.ID, Currency: domain.CurrencyUSD,
					ToName: "Trips", ToBankID: trip.ID, ToCurrency: "PLN",
					Amount: "10", SourceCents: 1000, DestCents: 4000, Rate: "4",
				})
			},
			wantText: text.ConfirmConvert("$10.00", "Trips", "40.00 PLN", "4"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var sent string
			b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
				tt.setup(svc, cache)
				expectSendMessage(t, client, &sent)
			})
			b.ProcessUpdate(ctx, commandUpdate(tt.text))
			require.Contains(t, sent, tt.wantText)
			require.Contains(t, sent, callbackTransferFXOK)
			require.Contains(t, sent, callbackTransferFXNo)
		})
	}
}

func TestTransferThreeTokenDifferentCurrenciesConfirms(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{
		ID: testBankID, UserID: userID, Name: "Holiday",
		Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}},
	}
	gifts := domain.Bank{
		ID: 8, UserID: userID, Name: "Gifts",
		Balances: []domain.Balance{{Currency: "UAH", Amount: 0}},
	}
	var sent string
	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday, gifts}, nil)
		svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
		svc.EXPECT().GetByName(anyCtx, userID, "Gifts").Return(gifts, nil)
		svc.EXPECT().Convert(anyCtx, domain.CurrencyUSD, "UAH", domain.Money(1000)).
			Return(domain.Money(30000), "30", nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandTransfer, Step: stepConfirm,
			Name: "Holiday", BankID: holiday.ID, Currency: domain.CurrencyUSD,
			ToName: "Gifts", ToBankID: gifts.ID, ToCurrency: "UAH",
			Amount: "10", SourceCents: 1000, DestCents: 30000, Rate: "30",
		})
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/transfer Holiday Gifts 10"))
	require.Contains(t, sent, text.ConfirmTransfer("$10.00", "Holiday", "Gifts", "300.00 UAH", "30"))
	require.NotContains(t, sent, text.AskTransferCurrency("Gifts"))
}

func TestTransferFXNoWritesNothing(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	st := fsmState{
		Flow: domain.CommandTransfer, Step: stepConfirm,
		Name: "Holiday", BankID: testBankID, Currency: domain.CurrencyUSD,
		ToName: "Gifts", ToBankID: 8, ToCurrency: "UAH",
		SourceCents: 1000, DestCents: 30000, Rate: "30",
	}
	var sent string
	b := newTestBot(t, ctx, func(_ *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, st), true, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate(domain.No))
	require.Contains(t, sent, text.TransferFXNotDone)
}

func TestTransferFXCancelWritesNothing(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	st := fsmState{
		Flow: domain.CommandTransfer, Step: stepConfirm,
		Name: "Holiday", BankID: testBankID, Currency: domain.CurrencyUSD,
		ToName: "Gifts", ToBankID: 8, ToCurrency: "UAH",
		SourceCents: 1000, DestCents: 30000, Rate: "30",
	}
	var sent string
	b := newTestBot(t, ctx, func(_ *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, st), true, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("/cancel"))
	require.Contains(t, sent, text.Canceled)
}

func TestTransferFXStaleYesDoesNotDoublePost(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	st := fsmState{
		Flow: domain.CommandTransfer, Step: stepConfirm, PromptID: testPromptID,
		Name: "Holiday", BankID: testBankID, Currency: domain.CurrencyUSD,
		ToName: "Gifts", ToBankID: 8, ToCurrency: "UAH",
		SourceCents: 1000, DestCents: 30000, Rate: "30",
	}
	var first, second string
	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, st), true, nil).Once()
		cache.EXPECT().Get(anyCtx, key).Return(nil, false, nil).Once()
		svc.EXPECT().Transfer(
			anyCtx, userID, testBankID, int64(8), domain.CurrencyUSD, "UAH", domain.Money(1000), domain.Money(30000),
		).Return(
			domain.Bank{ID: testBankID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 4000}}},
			domain.Bank{ID: 8, Name: "Gifts", Balances: []domain.Balance{{Currency: "UAH", Amount: 30000}}},
			nil,
		).Once()
		cache.EXPECT().Delete(anyCtx, key).Return(nil).Once()
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &first)
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &second)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackTransferFXOK))
	b.ProcessUpdate(ctx, callbackUpdate(callbackTransferFXOK))
	require.Contains(t, first, "300.00 UAH")
	require.Contains(t, second, text.FlowExpired)
}

func TestTransferFXQuoteMovedReplacesConfirm(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	st := fsmState{
		Flow: domain.CommandTransfer, Step: stepConfirm, PromptID: testPromptID,
		Name: "A", BankID: testBankID, Currency: domain.CurrencyUSD,
		ToName: "B", ToBankID: 8, ToCurrency: "UAH",
		SourceCents: 1000, DestCents: 30000, Rate: "30",
	}
	var sent string
	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, st), true, nil)
		svc.EXPECT().Transfer(
			anyCtx, userID, testBankID, int64(8), domain.CurrencyUSD, "UAH", domain.Money(1000), domain.Money(30000),
		).Return(domain.Bank{}, domain.Bank{}, &domain.QuoteMovedError{DestCents: 31000, RateLabel: "31"})
		next := st
		next.DestCents = 31000
		next.Rate = "31"
		expectFSMSet(t, cache, ctx, key, next)
		expectAnswerCallbackQuery(t, client)
		expectEditMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackTransferFXOK))
	require.Contains(t, sent, text.ConfirmTransfer("$10.00", "A", "B", "310.00 UAH", "31"))
}

func TestTransferFXRateFailureAndTinyAmountWriteNothing(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{
		ID: testBankID, UserID: userID, Name: "Holiday",
		Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}},
	}
	gifts := domain.Bank{
		ID: 8, UserID: userID, Name: "Gifts",
		Balances: []domain.Balance{{Currency: "UAH", Amount: 0}},
	}

	t.Run("rate unavailable", func(t *testing.T) {
		var sent string
		b := newTestBot(t, ctx, func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
			svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday, gifts}, nil)
			svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
			svc.EXPECT().GetByName(anyCtx, userID, "Gifts").Return(gifts, nil)
			svc.EXPECT().Convert(anyCtx, domain.CurrencyUSD, "UAH", domain.Money(1000)).
				Return(domain.Money(0), "", service.ErrRateUnavailable)
			expectSendMessage(t, client, &sent)
		})
		b.ProcessUpdate(ctx, commandUpdate("/transfer Holiday Gifts 10"))
		require.Contains(t, sent, text.RateUnavailable)
	})

	t.Run("converted amount is zero", func(t *testing.T) {
		var sent string
		b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
			svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday, gifts}, nil)
			svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
			svc.EXPECT().GetByName(anyCtx, userID, "Gifts").Return(gifts, nil)
			svc.EXPECT().Convert(anyCtx, domain.CurrencyUSD, "UAH", domain.Money(1)).
				Return(domain.Money(0), "", domain.ErrConvertedAmountZero)
			expectFSMSet(t, cache, ctx, key, fsmState{
				Flow: domain.CommandTransfer, Step: stepAmount,
				Name: "Holiday", BankID: holiday.ID, Currency: domain.CurrencyUSD,
				ToName: "Gifts", ToBankID: gifts.ID, ToCurrency: "UAH", Amount: "0.01",
			})
			expectSendMessage(t, client, &sent)
		})
		b.ProcessUpdate(ctx, commandUpdate("/transfer Holiday Gifts 0.01"))
		require.Contains(t, sent, text.AmountTooSmall)
	})
}

func TestCommandAtStartTransfer(t *testing.T) {
	require.True(t, commandAtStart(domain.CommandTransfer)(commandUpdate("/"+domain.CommandTransfer)))
	require.True(t, commandAtStart(domain.CommandTransfer)(commandUpdate("/"+domain.CommandTransfer+" Holiday Gifts 50")))
	require.False(t, commandAtStart(domain.CommandTransfer)(commandUpdate("/"+domain.CommandTransfer+"foo")))
}
