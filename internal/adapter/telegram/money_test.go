package telegram

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"finbot/internal/adapter/telegram/mocks"
	"finbot/internal/domain"
	"finbot/internal/text"
)

func TestSplitBankAmount(t *testing.T) {
	tests := []struct {
		name       string
		payload    string
		wantName   string
		wantAmount string
	}{
		{name: "empty"},
		{name: "whitespace", payload: "   "},
		{name: "name only", payload: "Holiday", wantName: "Holiday"},
		{name: "name and amount", payload: "Holiday 100", wantName: "Holiday", wantAmount: "100"},
		{name: "spaced name and amount", payload: "Holiday Fund 100", wantName: "Holiday Fund", wantAmount: "100"},
		{name: "decimal amount", payload: "Gifts 12.50", wantName: "Gifts", wantAmount: "12.50"},
		{name: "zero amount", payload: "Live 0", wantName: "Live", wantAmount: "0"},
		{name: "negative amount", payload: "Live -10", wantName: "Live", wantAmount: "-10"},
		{name: "numeric name only", payload: "100", wantName: "100"},
		{name: "name that looks like amount plus word", payload: "Holiday Fund", wantName: "Holiday Fund"},
		{name: "invalid last token stays in name", payload: "Holiday abc", wantName: "Holiday abc"},
		{name: "dollar token stays in name", payload: "Holiday $100", wantName: "Holiday $100"},
		{name: "iso token stays in name", payload: "Holiday 100 USD", wantName: "Holiday 100 USD"},
		{name: "trims", payload: "  Holiday   100  ", wantName: "Holiday", wantAmount: "100"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotName, gotAmount := splitBankAmount(tt.payload)
			require.Equal(t, tt.wantName, gotName)
			require.Equal(t, tt.wantAmount, gotAmount)
		})
	}
}

func TestMoneyCommandFlow(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 5000}}}

	tests := []struct {
		name     string
		text     string
		setup    func(*mocks.MockService, *mocks.MockCache, *mocks.MockHTTPClient, *string)
		wantText string
		wantCB   string
	}{
		{
			name: "add with no banks",
			text: "/add",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(nil, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.NoBanks,
		},
		{
			name: "spend with no banks",
			text: "/spend",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(nil, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.NoBanks,
		},
		{
			name: "set with no banks",
			text: "/set",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return(nil, nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.NoBanks,
		},
		{
			name: "add picker",
			text: "/add",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday}, nil)
				expectFSMSet(t, cache, ctx, key, fsmState{Flow: domain.CommandAdd, Step: stepBank})
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskBank,
			wantCB:   callbackAddPrefix + "7",
		},
		{
			name: "spend picker",
			text: "/spend",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday}, nil)
				expectFSMSet(t, cache, ctx, key, fsmState{Flow: domain.CommandSpend, Step: stepBank})
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskBank,
			wantCB:   callbackSpendPrefix + "7",
		},
		{
			name: "set picker",
			text: "/set",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().List(anyCtx, userID).Return([]domain.Bank{holiday}, nil)
				expectFSMSet(t, cache, ctx, key, fsmState{Flow: domain.CommandSet, Step: stepBank})
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskBank,
			wantCB:   callbackSetPrefix + "7",
		},
		{
			name: "add name only asks currency",
			text: "/add Holiday",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				svc.EXPECT().LastCurrency(anyCtx, userID).Return(domain.CurrencyUSD, nil)
				expectFSMSet(t, cache, ctx, key, fsmState{
					Flow: domain.CommandAdd, Step: stepCurrency, Name: "Holiday", BankID: testBankID,
				})
				expectSendMessage(t, client, sent)
			},
			wantText: text.AskAddCurrency("Holiday"),
		},
		{
			name: "add name and amount",
			text: "/add Holiday 100",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday 100").Return(domain.Bank{}, domain.ErrBankNotFound)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				svc.EXPECT().
					Add(anyCtx, userID, testBankID, domain.CurrencyUSD, domain.Money(10000)).
					Return(domain.Bank{ID: testBankID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 15000}}}, nil)
				cache.EXPECT().Delete(anyCtx, key).Return(nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.Added("Holiday", "$100.00", "$150.00"),
		},
		{
			name: "add spaced name and amount",
			text: "/add Holiday Fund 100",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				fund := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday Fund", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 0}}}
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday Fund 100").Return(domain.Bank{}, domain.ErrBankNotFound)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday Fund").Return(fund, nil)
				svc.EXPECT().
					Add(anyCtx, userID, testBankID, domain.CurrencyUSD, domain.Money(10000)).
					Return(domain.Bank{ID: testBankID, Name: "Holiday Fund", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 10000}}}, nil)
				cache.EXPECT().Delete(anyCtx, key).Return(nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.Added("Holiday Fund", "$100.00", "$100.00"),
		},
		{
			name: "spend name and amount",
			text: "/spend Gifts 12.50",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				gifts := domain.Bank{ID: testBankID, UserID: userID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 2000}}}
				svc.EXPECT().GetByName(anyCtx, userID, "Gifts 12.50").Return(domain.Bank{}, domain.ErrBankNotFound)
				svc.EXPECT().GetByName(anyCtx, userID, "Gifts").Return(gifts, nil)
				svc.EXPECT().
					Spend(anyCtx, userID, testBankID, domain.CurrencyUSD, domain.Money(1250)).
					Return(domain.Bank{ID: testBankID, Name: "Gifts", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 750}}}, nil)
				cache.EXPECT().Delete(anyCtx, key).Return(nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.Spent("Gifts", "$12.50", "$7.50"),
		},
		{
			name: "set name and amount",
			text: "/set Live 0",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				live := domain.Bank{ID: testBankID, UserID: userID, Name: "Live", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 900}}}
				svc.EXPECT().GetByName(anyCtx, userID, "Live 0").Return(domain.Bank{}, domain.ErrBankNotFound)
				svc.EXPECT().GetByName(anyCtx, userID, "Live").Return(live, nil)
				svc.EXPECT().
					Set(anyCtx, userID, testBankID, domain.CurrencyUSD, domain.Money(0)).
					Return(domain.Bank{ID: testBankID, Name: "Live", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 0}}}, nil)
				cache.EXPECT().Delete(anyCtx, key).Return(nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.SetTo("Live", "$0.00"),
		},
		{
			name: "set negative amount",
			text: "/set Live -10",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				live := domain.Bank{ID: testBankID, UserID: userID, Name: "Live", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 0}}}
				svc.EXPECT().GetByName(anyCtx, userID, "Live -10").Return(domain.Bank{}, domain.ErrBankNotFound)
				svc.EXPECT().GetByName(anyCtx, userID, "Live").Return(live, nil)
				svc.EXPECT().
					Set(anyCtx, userID, testBankID, domain.CurrencyUSD, domain.Money(-1000)).
					Return(domain.Bank{ID: testBankID, Name: "Live", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: -1000}}}, nil)
				cache.EXPECT().Delete(anyCtx, key).Return(nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.SetTo("Live", "-$10.00"),
		},
		{
			name: "unknown bank",
			text: "/add Missing",
			setup: func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Missing").Return(domain.Bank{}, domain.ErrBankNotFound)
				expectSendMessage(t, client, sent)
			},
			wantText: text.UnknownBank("Missing"),
		},
		{
			name: "add negative amount re-prompts",
			text: "/add Holiday -1",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday -1").Return(domain.Bank{}, domain.ErrBankNotFound)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				svc.EXPECT().
					Add(anyCtx, userID, testBankID, domain.CurrencyUSD, domain.Money(-100)).
					Return(domain.Bank{}, domain.ErrInvalidAmount)
				expectFSMSet(t, cache, ctx, key, fsmState{
					Flow: domain.CommandAdd, Step: stepAmount, Name: "Holiday", BankID: testBankID,
					Currency: domain.CurrencyUSD,
				})
				expectSendMessage(t, client, sent)
			},
			wantText: text.InvalidAmount,
		},
		{
			name: "mention shortcut",
			text: "/add@finbot Holiday 100",
			setup: func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient, sent *string) {
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday 100").Return(domain.Bank{}, domain.ErrBankNotFound)
				svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
				svc.EXPECT().
					Add(anyCtx, userID, testBankID, domain.CurrencyUSD, domain.Money(10000)).
					Return(domain.Bank{ID: testBankID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 15000}}}, nil)
				cache.EXPECT().Delete(anyCtx, key).Return(nil)
				expectSendMessage(t, client, sent)
			},
			wantText: text.Added("Holiday", "$100.00", "$150.00"),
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
			if tt.wantCB != "" {
				require.Contains(t, sent, tt.wantCB)
			}
		})
	}
}

func TestMoneyPendingBankName(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 0}}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{Flow: domain.CommandAdd, Step: stepBank}), true, nil)
		svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
		svc.EXPECT().LastCurrency(anyCtx, userID).Return(domain.CurrencyUSD, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandAdd, Step: stepCurrency, Name: "Holiday", BankID: testBankID,
		})
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("Holiday"))
	require.Contains(t, sent, text.AskAddCurrency("Holiday"))
}

func TestMoneyPendingAmount(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandAdd, Step: stepAmount, Name: "Holiday", BankID: testBankID,
			Currency: domain.CurrencyUSD,
		}), true, nil)
		svc.EXPECT().
			Add(anyCtx, userID, testBankID, domain.CurrencyUSD, domain.Money(10000)).
			Return(domain.Bank{ID: testBankID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 15000}}}, nil)
		cache.EXPECT().Delete(anyCtx, key).Return(nil)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("100"))
	require.Contains(t, sent, text.Added("Holiday", "$100.00", "$150.00"))
}

func TestMoneyPendingAmountInvalid(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	var sent string

	b := newTestBot(t, ctx, func(_ *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{
			Flow: domain.CommandSpend, Step: stepAmount, Name: "Gifts", BankID: testBankID,
		}), true, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandSpend, Step: stepAmount, Name: "Gifts", BankID: testBankID,
		})
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, commandUpdate("abc"))
	require.Contains(t, sent, text.InvalidAmount)
}

func TestMoneyCallbackAsksAmount(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)
	holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{{Currency: domain.CurrencyUSD, Amount: 0}}}
	var sent string

	b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
		cache.EXPECT().Get(anyCtx, key).Return(mustFSM(t, fsmState{Flow: domain.CommandAdd, Step: stepBank}), true, nil)
		svc.EXPECT().Get(anyCtx, userID, testBankID).Return(holiday, nil)
		svc.EXPECT().LastCurrency(anyCtx, userID).Return(domain.CurrencyUSD, nil)
		expectFSMSet(t, cache, ctx, key, fsmState{
			Flow: domain.CommandAdd, Step: stepCurrency, Name: "Holiday", BankID: testBankID,
		})
		expectAnswerCallbackQuery(t, client)
		expectSendMessage(t, client, &sent)
	})
	b.ProcessUpdate(ctx, callbackUpdate(callbackAddPrefix+"7"))
	require.Contains(t, sent, text.AskAddCurrency("Holiday"))
}

func TestMoneyShortcutCurrency(t *testing.T) {
	ctx := context.Background()
	userID := domain.UserID(telegramUserID)
	key := fsmKey(userID)

	t.Run("named amount wins over a currency split", func(t *testing.T) {
		var sent string
		named := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday 100", Balances: []domain.Balance{
			{Currency: domain.CurrencyUSD, Amount: 0},
		}}
		b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
			svc.EXPECT().GetByName(anyCtx, userID, "Holiday 100").Return(named, nil)
			svc.EXPECT().LastCurrency(anyCtx, userID).Return(domain.CurrencyUSD, nil)
			expectFSMSet(t, cache, ctx, key, fsmState{
				Flow: domain.CommandAdd, Step: stepCurrency, Name: "Holiday 100", BankID: testBankID,
			})
			expectSendMessage(t, client, &sent)
		})
		b.ProcessUpdate(ctx, commandUpdate("/add Holiday 100"))
		require.Contains(t, sent, text.AskAddCurrency("Holiday 100"))
	})

	t.Run("add creates a named currency", func(t *testing.T) {
		var sent string
		fund := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday Fund", Balances: []domain.Balance{
			{Currency: domain.CurrencyUSD, Amount: 0},
		}}
		b := newTestBot(t, ctx, func(svc *mocks.MockService, cache *mocks.MockCache, client *mocks.MockHTTPClient) {
			svc.EXPECT().GetByName(anyCtx, userID, "Holiday Fund 100 PLN").Return(domain.Bank{}, domain.ErrBankNotFound)
			svc.EXPECT().GetByName(anyCtx, userID, "Holiday Fund").Return(fund, nil)
			svc.EXPECT().Add(anyCtx, userID, testBankID, "PLN", domain.Money(10000)).Return(domain.Bank{
				ID: testBankID, Name: "Holiday Fund",
				Balances: []domain.Balance{
					{Currency: domain.CurrencyUSD, Amount: 0},
					{Currency: "PLN", Amount: 10000},
				},
			}, nil)
			cache.EXPECT().Delete(anyCtx, key).Return(nil)
			expectSendMessage(t, client, &sent)
		})
		b.ProcessUpdate(ctx, commandUpdate("/add Holiday Fund 100 PLN"))
		require.Contains(t, sent, text.Added("Holiday Fund", "100.00 PLN", "100.00 PLN"))
	})

	t.Run("spend of a missing code does not write", func(t *testing.T) {
		var sent string
		holiday := domain.Bank{ID: testBankID, UserID: userID, Name: "Holiday", Balances: []domain.Balance{
			{Currency: domain.CurrencyUSD, Amount: 5000},
		}}
		b := newTestBot(t, ctx, func(svc *mocks.MockService, _ *mocks.MockCache, client *mocks.MockHTTPClient) {
			svc.EXPECT().GetByName(anyCtx, userID, "Holiday 10 PLN").Return(domain.Bank{}, domain.ErrBankNotFound)
			svc.EXPECT().GetByName(anyCtx, userID, "Holiday").Return(holiday, nil)
			expectSendMessage(t, client, &sent)
		})
		b.ProcessUpdate(ctx, commandUpdate("/spend Holiday 10 PLN"))
		require.Contains(t, sent, text.CurrencyNotInBank("Holiday", "PLN"))
	})
}

func TestCommandAtStartMoney(t *testing.T) {
	require.True(t, commandAtStart(domain.CommandAdd)(commandUpdate("/"+domain.CommandAdd)))
	require.True(t, commandAtStart(domain.CommandAdd)(commandUpdate("/"+domain.CommandAdd+" Holiday 100")))
	require.True(t, commandAtStart(domain.CommandSpend)(commandUpdate("/"+domain.CommandSpend)))
	require.True(t, commandAtStart(domain.CommandSet)(commandUpdate("/"+domain.CommandSet+" Live 0")))
	require.False(t, commandAtStart(domain.CommandAdd)(commandUpdate("/"+domain.CommandAdd+"foo")))
}
