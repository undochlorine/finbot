package service

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"finbot/internal/domain"
	"finbot/internal/service/mocks"
)

func TestCreateAutomation(t *testing.T) {
	now := fixedNow()
	ctx := context.Background()
	bank := sampleBank(userA, 7, "Holiday", 0, true)

	tests := []struct {
		name    string
		auto    string
		steps   []domain.AutomationStep
		setup   func(*mocks.MockAutomationRepository, *mocks.MockBankRepository, *mocks.MockClock)
		want    domain.Automation
		wantErr error
	}{
		{
			name: "stores typed name and parsed currency",
			auto: "  Salary  ",
			steps: []domain.AutomationStep{{
				Kind: domain.AutomationKindAdd, BankID: 7, Currency: "usd", AmountCents: 25000,
			}},
			setup: func(autos *mocks.MockAutomationRepository, banks *mocks.MockBankRepository, clock *mocks.MockClock) {
				clock.EXPECT().Now().Return(now)
				banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(bank, nil)
				autos.EXPECT().GetByName(ctx, userA, "Salary").Return(domain.Automation{}, domain.ErrAutomationNotFound)
				in := domain.Automation{
					UserID: userA,
					Name:   "Salary",
					Steps: []domain.AutomationStep{{
						Position: 1, Kind: domain.AutomationKindAdd, BankID: 7,
						Currency: domain.CurrencyUSD, AmountCents: 25000,
					}},
					CreatedAt: now,
					UpdatedAt: now,
				}
				out := in
				out.ID = 3
				autos.EXPECT().Create(ctx, userA, in).Return(out, nil)
			},
			want: domain.Automation{
				ID: 3, UserID: userA, Name: "Salary",
				Steps: []domain.AutomationStep{{
					Position: 1, Kind: domain.AutomationKindAdd, BankID: 7,
					Currency: domain.CurrencyUSD, AmountCents: 25000,
				}},
				CreatedAt: now, UpdatedAt: now,
			},
		},
		{
			name: "accepts fill and zero amount",
			auto: "Cap",
			steps: []domain.AutomationStep{{
				Kind: domain.AutomationKindFill, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 0,
			}},
			setup: func(autos *mocks.MockAutomationRepository, banks *mocks.MockBankRepository, clock *mocks.MockClock) {
				clock.EXPECT().Now().Return(now)
				banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(bank, nil)
				autos.EXPECT().GetByName(ctx, userA, "Cap").Return(domain.Automation{}, domain.ErrAutomationNotFound)
				in := domain.Automation{
					UserID: userA,
					Name:   "Cap",
					Steps: []domain.AutomationStep{{
						Position: 1, Kind: domain.AutomationKindFill, BankID: 7,
						Currency: domain.CurrencyUSD, AmountCents: 0,
					}},
					CreatedAt: now,
					UpdatedAt: now,
				}
				out := in
				out.ID = 4
				autos.EXPECT().Create(ctx, userA, in).Return(out, nil)
			},
			want: domain.Automation{
				ID: 4, UserID: userA, Name: "Cap",
				Steps: []domain.AutomationStep{{
					Position: 1, Kind: domain.AutomationKindFill, BankID: 7,
					Currency: domain.CurrencyUSD, AmountCents: 0,
				}},
				CreatedAt: now, UpdatedAt: now,
			},
		},
		{
			name:    "empty name",
			auto:    "   ",
			steps:   []domain.AutomationStep{{Kind: domain.AutomationKindAdd, BankID: 7, Currency: "USD"}},
			wantErr: domain.ErrInvalidAutomationName,
		},
		{
			name:    "empty steps",
			auto:    "Salary",
			wantErr: domain.ErrEmptyAutomationSteps,
		},
		{
			name: "unknown kind",
			auto: "Salary",
			steps: []domain.AutomationStep{{
				Kind: "set", BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 100,
			}},
			wantErr: domain.ErrInvalidAutomationStep,
		},
		{
			name: "negative amount",
			auto: "Salary",
			steps: []domain.AutomationStep{{
				Kind: domain.AutomationKindSpend, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: -1,
			}},
			wantErr: domain.ErrInvalidAmount,
		},
		{
			name: "invalid currency",
			auto: "Salary",
			steps: []domain.AutomationStep{{
				Kind: domain.AutomationKindAdd, BankID: 7, Currency: "BTC", AmountCents: 100,
			}},
			wantErr: domain.ErrInvalidCurrency,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
			if tt.setup != nil {
				allowAccess(users, clock, userA)
				tt.setup(autos, banks, clock)
			}

			got, err := svc.CreateAutomation(ctx, userA, tt.auto, tt.steps)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				require.True(t, autos.AssertNotCalled(t, "Create"))
				require.True(t, ops.AssertNotCalled(t, "Append"))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			require.True(t, ops.AssertNotCalled(t, "Append"))
			require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
		})
	}
}

func TestCreateAutomationRejectsForeignBank(t *testing.T) {
	ctx := context.Background()
	svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	clock.EXPECT().Now().Return(fixedNow())
	banks.EXPECT().GetByID(ctx, userA, int64(9)).Return(domain.Bank{}, domain.ErrBankNotFound)

	_, err := svc.CreateAutomation(ctx, userA, "Salary", []domain.AutomationStep{{
		Kind: domain.AutomationKindAdd, BankID: 9, Currency: domain.CurrencyUSD, AmountCents: 100,
	}})
	require.ErrorIs(t, err, domain.ErrBankNotFound)
	require.True(t, autos.AssertNotCalled(t, "Create"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
}

func TestCreateAutomationDuplicateName(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	svc, autos, banks, _, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	clock.EXPECT().Now().Return(now)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(sampleBank(userA, 7, "Holiday", 0, true), nil)
	autos.EXPECT().GetByName(ctx, userA, "salary").Return(domain.Automation{ID: 1, Name: "Salary"}, nil)

	_, err := svc.CreateAutomation(ctx, userA, "salary", []domain.AutomationStep{{
		Kind: domain.AutomationKindAdd, BankID: 7, Currency: domain.CurrencyUSD, AmountCents: 100,
	}})
	require.ErrorIs(t, err, domain.ErrAutomationNameTaken)
	require.True(t, autos.AssertNotCalled(t, "Create"))
}

func TestResetAutomationReplacesStepsAndKeepsName(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	existing := domain.Automation{
		ID: 3, UserID: userA, Name: "Salary",
		Steps: []domain.AutomationStep{{
			Position: 1, Kind: domain.AutomationKindAdd, BankID: 7,
			Currency: domain.CurrencyUSD, AmountCents: 100,
		}},
		CreatedAt: now, UpdatedAt: now,
	}
	replaced := []domain.AutomationStep{{
		Position: 1, Kind: domain.AutomationKindSpend, BankID: 8,
		Currency: domain.CurrencyEUR, AmountCents: 500,
	}}
	clock.EXPECT().Now().Return(now)
	autos.EXPECT().Get(ctx, userA, int64(3)).Return(existing, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(8)).Return(sampleBank(userA, 8, "Gifts", 0, true), nil)
	autos.EXPECT().Reset(ctx, userA, int64(3), replaced, now).Return(domain.Automation{
		ID: 3, UserID: userA, Name: "Salary", Steps: replaced, CreatedAt: now, UpdatedAt: now,
	}, nil)

	got, err := svc.ResetAutomation(ctx, userA, 3, []domain.AutomationStep{{
		Kind: domain.AutomationKindSpend, BankID: 8, Currency: "eur", AmountCents: 500,
	}})
	require.NoError(t, err)
	require.Equal(t, "Salary", got.Name)
	require.Equal(t, replaced, got.Steps)
	require.True(t, ops.AssertNotCalled(t, "Append"))
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
}

func TestDeleteAutomationDoesNotMutateBanks(t *testing.T) {
	ctx := context.Background()
	svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	autos.EXPECT().Delete(ctx, userA, int64(3)).Return(nil)

	require.NoError(t, svc.DeleteAutomation(ctx, userA, 3))
	require.True(t, banks.AssertNotCalled(t, "Delete"))
	require.True(t, banks.AssertNotCalled(t, "Update"))
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
}

func TestGetAndListAutomations(t *testing.T) {
	ctx := context.Background()
	svc, autos, _, _, _, _, _ := newAutomationSvc(t)
	want := domain.Automation{ID: 3, UserID: userA, Name: "Salary"}
	autos.EXPECT().Get(ctx, userA, int64(3)).Return(want, nil)
	autos.EXPECT().GetByName(ctx, userA, "Salary").Return(want, nil)
	autos.EXPECT().List(ctx, userA).Return([]domain.Automation{want}, nil)

	got, err := svc.GetAutomation(ctx, userA, 3)
	require.NoError(t, err)
	require.Equal(t, want, got)

	byName, err := svc.GetAutomationByName(ctx, userA, "Salary")
	require.NoError(t, err)
	require.Equal(t, want, byName)

	list, err := svc.ListAutomations(ctx, userA)
	require.NoError(t, err)
	require.Equal(t, []domain.Automation{want}, list)
}

func TestRunAutomationAddCreatesMissingUSDOnUSDTBank(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	usdt := sampleBank(userA, 7, "Holiday", 0, true)
	usdt.Balances = []domain.Balance{{Currency: domain.CurrencyUSDT, Amount: 10000}}
	added := usdt
	added.Balances = []domain.Balance{
		{Currency: domain.CurrencyUSDT, Amount: 10000},
		{Currency: domain.CurrencyUSD, Amount: 25000},
	}
	added.UpdatedAt = now
	automation := domain.Automation{
		ID: 3, UserID: userA, Name: "Salary",
		Steps: []domain.AutomationStep{{
			Position: 1, Kind: domain.AutomationKindAdd, BankID: 7,
			Currency: domain.CurrencyUSD, AmountCents: 25000,
		}},
	}

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(usdt, nil)
	clock.EXPECT().Now().Return(now)
	banks.EXPECT().UpsertBalance(ctx, userA, int64(7), domain.CurrencyUSD, domain.Money(25000), now).
		Return(added, nil)
	after := domain.Money(25000)
	ops.EXPECT().Append(ctx, matchOp(
		userA, domain.OperationAdd, 25000, 7, &after, domain.CurrencyUSD, "Holiday", now,
	)).Return(nil)
	users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)

	got, results, err := svc.Run(ctx, userA, 3)
	require.NoError(t, err)
	require.Equal(t, automation, got)
	require.Equal(t, []domain.AutomationResult{{
		Kind: domain.AutomationKindAdd, BankName: "Holiday", Currency: domain.CurrencyUSD,
		Amount: 25000, Before: 0, After: 25000,
	}}, results)
}

func TestRunAutomationSpendMissingCurrencyWritesNothing(t *testing.T) {
	ctx := context.Background()
	svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	usdt := sampleBank(userA, 7, "Holiday", 0, true)
	usdt.Balances = []domain.Balance{{Currency: domain.CurrencyUSDT, Amount: 10000}}
	automation := domain.Automation{
		ID: 3, UserID: userA, Name: "Salary",
		Steps: []domain.AutomationStep{{
			Position: 1, Kind: domain.AutomationKindSpend, BankID: 7,
			Currency: domain.CurrencyUSD, AmountCents: 2000,
		}},
	}

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(usdt, nil)

	_, _, err := svc.Run(ctx, userA, 3)
	require.ErrorIs(t, err, domain.ErrCurrencyNotInBank)
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
	require.True(t, users.AssertNotCalled(t, "SetLastCurrency"))
}

func TestRunAutomationMissingBankWritesNothing(t *testing.T) {
	ctx := context.Background()
	svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	automation := domain.Automation{
		ID: 3, UserID: userA, Name: "Salary",
		Steps: []domain.AutomationStep{{
			Position: 1, Kind: domain.AutomationKindAdd, BankID: 7,
			Currency: domain.CurrencyUSD, AmountCents: 25000,
		}},
	}

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(domain.Bank{}, domain.ErrBankNotFound)

	_, _, err := svc.Run(ctx, userA, 3)
	require.ErrorIs(t, err, domain.ErrBankNotFound)
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
	require.True(t, users.AssertNotCalled(t, "SetLastCurrency"))
}

func TestRunAutomationAppliesStepsInPositionOrder(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	start := sampleBank(userA, 7, "Holiday", 10000, true)
	afterAdd := withUSD(start, 35000)
	afterAdd.UpdatedAt = now
	afterSpend := withUSD(start, 33000)
	afterSpend.UpdatedAt = now
	automation := domain.Automation{
		ID: 3, UserID: userA, Name: "Salary",
		Steps: []domain.AutomationStep{
			{
				Position: 1, Kind: domain.AutomationKindAdd, BankID: 7,
				Currency: domain.CurrencyUSD, AmountCents: 25000,
			},
			{
				Position: 2, Kind: domain.AutomationKindSpend, BankID: 7,
				Currency: domain.CurrencyUSD, AmountCents: 2000,
			},
		},
	}

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(start, nil).Once()
	clock.EXPECT().Now().Return(now)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(start, nil).Once()
	banks.EXPECT().UpsertBalance(ctx, userA, int64(7), domain.CurrencyUSD, domain.Money(35000), now).
		Return(afterAdd, nil)
	added := domain.Money(35000)
	ops.EXPECT().Append(ctx, matchOp(
		userA, domain.OperationAdd, 25000, 7, &added, domain.CurrencyUSD, "Holiday", now,
	)).Return(nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(afterAdd, nil).Once()
	banks.EXPECT().UpsertBalance(ctx, userA, int64(7), domain.CurrencyUSD, domain.Money(33000), now).
		Return(afterSpend, nil)
	spent := domain.Money(33000)
	ops.EXPECT().Append(ctx, matchOp(
		userA, domain.OperationSpend, 2000, 7, &spent, domain.CurrencyUSD, "Holiday", now,
	)).Return(nil)
	users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)

	got, results, err := svc.Run(ctx, userA, 3)
	require.NoError(t, err)
	require.Equal(t, automation, got)
	require.Equal(t, []domain.AutomationResult{
		{
			Kind: domain.AutomationKindAdd, BankName: "Holiday", Currency: domain.CurrencyUSD,
			Amount: 25000, Before: 10000, After: 35000,
		},
		{
			Kind: domain.AutomationKindSpend, BankName: "Holiday", Currency: domain.CurrencyUSD,
			Amount: 2000, Before: 35000, After: 33000,
		},
	}, results)
}

func TestRunAutomationSecondStepFailureDoesNotSetLastCurrency(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	holiday := sampleBank(userA, 7, "Holiday", 10000, true)
	afterAdd := withUSD(holiday, 35000)
	afterAdd.UpdatedAt = now
	live := sampleBank(userA, 8, "Live", 0, true)
	live.Balances = []domain.Balance{{Currency: domain.CurrencyUSDT, Amount: 5000}}
	automation := domain.Automation{
		ID: 3, UserID: userA, Name: "Salary",
		Steps: []domain.AutomationStep{
			{
				Position: 1, Kind: domain.AutomationKindAdd, BankID: 7,
				Currency: domain.CurrencyUSD, AmountCents: 25000,
			},
			{
				Position: 2, Kind: domain.AutomationKindSpend, BankID: 8,
				Currency: domain.CurrencyUSD, AmountCents: 2000,
			},
		},
	}

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(holiday, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(8)).Return(live, nil)
	clock.EXPECT().Now().Return(now)
	banks.EXPECT().UpsertBalance(ctx, userA, int64(7), domain.CurrencyUSD, domain.Money(35000), now).
		Return(afterAdd, nil)
	added := domain.Money(35000)
	ops.EXPECT().Append(ctx, matchOp(
		userA, domain.OperationAdd, 25000, 7, &added, domain.CurrencyUSD, "Holiday", now,
	)).Return(nil)

	_, _, err := svc.Run(ctx, userA, 3)
	require.ErrorIs(t, err, domain.ErrCurrencyNotInBank)
	require.True(t, users.AssertNotCalled(t, "SetLastCurrency"))
}

func TestPreviewFillReturnsStepBalanceAndShortfall(t *testing.T) {
	ctx := context.Background()
	svc, _, banks, ops, _, _, rates := newAutomationSvc(t)
	bank := sampleBank(userA, 7, "Unplanned", 0, true)
	bank.Balances = []domain.Balance{
		{Currency: domain.CurrencyUSDT, Amount: 0},
		{Currency: domain.CurrencyEUR, Amount: 46300},
	}
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(bank, nil)
	rates.EXPECT().Quote(ctx, domain.CurrencyUSDT, domain.CurrencyUSD).Return(domain.RateQuote{
		From: domain.CurrencyUSDT, To: domain.CurrencyUSD, DestPerSource: big.NewRat(1, 1),
	}, nil)
	rates.EXPECT().Quote(ctx, domain.CurrencyEUR, domain.CurrencyUSD).Return(domain.RateQuote{
		From: domain.CurrencyEUR, To: domain.CurrencyUSD, DestPerSource: big.NewRat(1, 1),
	}, nil)

	current, shortfall, err := svc.PreviewFill(ctx, userA, 7, domain.CurrencyUSD, 50000)
	require.NoError(t, err)
	require.Equal(t, domain.Money(0), current)
	require.Equal(t, domain.Money(3700), shortfall)
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
}

func TestPreviewFillQuoteErrorWritesNothing(t *testing.T) {
	ctx := context.Background()
	svc, _, banks, ops, _, _, rates := newAutomationSvc(t)
	bank := sampleBank(userA, 7, "Unplanned", 0, true)
	bank.Balances = []domain.Balance{{Currency: domain.CurrencyEUR, Amount: 46300}}
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(bank, nil)
	rates.EXPECT().Quote(ctx, domain.CurrencyEUR, domain.CurrencyUSD).
		Return(domain.RateQuote{}, ErrRateUnavailable)

	_, _, err := svc.PreviewFill(ctx, userA, 7, domain.CurrencyUSD, 50000)
	require.ErrorIs(t, err, ErrRateUnavailable)
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
}

func TestRunAutomationFillAtOrAboveCapAddsNothing(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	svc, autos, banks, ops, clock, users, rates := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	bank := sampleBank(userA, 7, "Unplanned", 50000, true)
	automation := fillAutomation(50000)

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(bank, nil)
	clock.EXPECT().Now().Return(now)
	users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)

	got, results, err := svc.Run(ctx, userA, 3)
	require.NoError(t, err)
	require.Equal(t, automation, got)
	require.Equal(t, []domain.AutomationResult{{
		Kind: domain.AutomationKindFill, BankName: "Unplanned", Currency: domain.CurrencyUSD,
		Amount: 0, Before: 50000, After: 50000,
	}}, results)
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
	require.True(t, rates.AssertNotCalled(t, "Quote"))
}

func TestRunAutomationFillAddsShortfallAndCreatesMissingCurrency(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	svc, autos, banks, ops, clock, users, rates := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	bank := sampleBank(userA, 7, "Unplanned", 0, true)
	bank.Balances = []domain.Balance{{Currency: domain.CurrencyEUR, Amount: 20000}}
	filled := bank
	filled.Balances = []domain.Balance{
		{Currency: domain.CurrencyEUR, Amount: 20000},
		{Currency: domain.CurrencyUSD, Amount: 30000},
	}
	filled.UpdatedAt = now
	automation := fillAutomation(50000)

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(bank, nil)
	rates.EXPECT().Quote(ctx, domain.CurrencyEUR, domain.CurrencyUSD).Return(domain.RateQuote{
		From: domain.CurrencyEUR, To: domain.CurrencyUSD, DestPerSource: big.NewRat(1, 1),
	}, nil)
	clock.EXPECT().Now().Return(now)
	banks.EXPECT().UpsertBalance(ctx, userA, int64(7), domain.CurrencyUSD, domain.Money(30000), now).
		Return(filled, nil)
	after := domain.Money(30000)
	ops.EXPECT().Append(ctx, matchOp(
		userA, domain.OperationAdd, 30000, 7, &after, domain.CurrencyUSD, "Unplanned", now,
	)).Return(nil)
	users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)

	_, results, err := svc.Run(ctx, userA, 3)
	require.NoError(t, err)
	require.Equal(t, []domain.AutomationResult{{
		Kind: domain.AutomationKindFill, BankName: "Unplanned", Currency: domain.CurrencyUSD,
		Amount: 30000, Before: 0, After: 30000,
	}}, results)
}

func TestRunAutomationFillQuotesEachForeignCurrency(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	svc, autos, banks, ops, clock, users, rates := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	bank := sampleBank(userA, 7, "Unplanned", 0, true)
	bank.Balances = []domain.Balance{
		{Currency: domain.CurrencyUSDT, Amount: 0},
		{Currency: domain.CurrencyEUR, Amount: 46300},
	}
	filled := bank
	filled.Balances = []domain.Balance{
		{Currency: domain.CurrencyUSDT, Amount: 0},
		{Currency: domain.CurrencyEUR, Amount: 46300},
		{Currency: domain.CurrencyUSD, Amount: 3700},
	}
	filled.UpdatedAt = now
	automation := fillAutomation(50000)

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(bank, nil)
	rates.EXPECT().Quote(ctx, domain.CurrencyUSDT, domain.CurrencyUSD).Return(domain.RateQuote{
		From: domain.CurrencyUSDT, To: domain.CurrencyUSD, DestPerSource: big.NewRat(1, 1),
	}, nil)
	rates.EXPECT().Quote(ctx, domain.CurrencyEUR, domain.CurrencyUSD).Return(domain.RateQuote{
		From: domain.CurrencyEUR, To: domain.CurrencyUSD, DestPerSource: big.NewRat(1, 1),
	}, nil)
	clock.EXPECT().Now().Return(now)
	banks.EXPECT().UpsertBalance(ctx, userA, int64(7), domain.CurrencyUSD, domain.Money(3700), now).
		Return(filled, nil)
	after := domain.Money(3700)
	ops.EXPECT().Append(ctx, matchOp(
		userA, domain.OperationAdd, 3700, 7, &after, domain.CurrencyUSD, "Unplanned", now,
	)).Return(nil)
	users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)

	_, results, err := svc.Run(ctx, userA, 3)
	require.NoError(t, err)
	require.Equal(t, domain.Money(3700), results[0].Amount)
	require.Equal(t, domain.Money(3700), results[0].After)
}

func TestRunAutomationFillQuoteErrorWritesNothing(t *testing.T) {
	ctx := context.Background()
	svc, autos, banks, ops, clock, users, rates := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	bank := sampleBank(userA, 7, "Unplanned", 0, true)
	bank.Balances = []domain.Balance{{Currency: domain.CurrencyEUR, Amount: 46300}}
	automation := fillAutomation(50000)

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(bank, nil)
	rates.EXPECT().Quote(ctx, domain.CurrencyEUR, domain.CurrencyUSD).
		Return(domain.RateQuote{}, ErrRateUnavailable)

	_, _, err := svc.Run(ctx, userA, 3)
	require.ErrorIs(t, err, ErrRateUnavailable)
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
	require.True(t, users.AssertNotCalled(t, "SetLastCurrency"))
}

func TestRunAutomationFillAfterAddUsesPostAddBalances(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	svc, autos, banks, ops, clock, users, rates := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	start := sampleBank(userA, 7, "Unplanned", 10000, true)
	afterAdd := withUSD(start, 35000)
	afterAdd.UpdatedAt = now
	afterFill := withUSD(start, 50000)
	afterFill.UpdatedAt = now
	automation := domain.Automation{
		ID: 3, UserID: userA, Name: "Salary",
		Steps: []domain.AutomationStep{
			{
				Position: 1, Kind: domain.AutomationKindAdd, BankID: 7,
				Currency: domain.CurrencyUSD, AmountCents: 25000,
			},
			{
				Position: 2, Kind: domain.AutomationKindFill, BankID: 7,
				Currency: domain.CurrencyUSD, AmountCents: 50000,
			},
		},
	}

	autos.EXPECT().Get(ctx, userA, int64(3)).Return(automation, nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(start, nil).Once()
	clock.EXPECT().Now().Return(now)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(start, nil).Once()
	banks.EXPECT().UpsertBalance(ctx, userA, int64(7), domain.CurrencyUSD, domain.Money(35000), now).
		Return(afterAdd, nil)
	added := domain.Money(35000)
	ops.EXPECT().Append(ctx, matchOp(
		userA, domain.OperationAdd, 25000, 7, &added, domain.CurrencyUSD, "Unplanned", now,
	)).Return(nil)
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(afterAdd, nil).Once()
	banks.EXPECT().GetByID(ctx, userA, int64(7)).Return(afterAdd, nil).Once()
	banks.EXPECT().UpsertBalance(ctx, userA, int64(7), domain.CurrencyUSD, domain.Money(50000), now).
		Return(afterFill, nil)
	filled := domain.Money(50000)
	ops.EXPECT().Append(ctx, matchOp(
		userA, domain.OperationAdd, 15000, 7, &filled, domain.CurrencyUSD, "Unplanned", now,
	)).Return(nil)
	users.EXPECT().SetLastCurrency(ctx, userA, domain.CurrencyUSD, now).Return(nil)

	_, results, err := svc.Run(ctx, userA, 3)
	require.NoError(t, err)
	require.Equal(t, []domain.AutomationResult{
		{
			Kind: domain.AutomationKindAdd, BankName: "Unplanned", Currency: domain.CurrencyUSD,
			Amount: 25000, Before: 10000, After: 35000,
		},
		{
			Kind: domain.AutomationKindFill, BankName: "Unplanned", Currency: domain.CurrencyUSD,
			Amount: 15000, Before: 35000, After: 50000,
		},
	}, results)
	require.True(t, rates.AssertNotCalled(t, "Quote"))
}

func TestRunAutomationMissingAutomationWritesNothing(t *testing.T) {
	ctx := context.Background()
	svc, autos, banks, ops, clock, users, _ := newAutomationSvc(t)
	allowAccess(users, clock, userA)
	autos.EXPECT().Get(ctx, userA, int64(3)).Return(domain.Automation{}, domain.ErrAutomationNotFound)

	_, _, err := svc.Run(ctx, userA, 3)
	require.ErrorIs(t, err, domain.ErrAutomationNotFound)
	require.True(t, banks.AssertNotCalled(t, "GetByID"))
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
	require.True(t, users.AssertNotCalled(t, "SetLastCurrency"))
}

func newAutomationSvc(
	t *testing.T,
) (
	*Service,
	*mocks.MockAutomationRepository,
	*mocks.MockBankRepository,
	*mocks.MockOperationRepository,
	*mocks.MockClock,
	*mocks.MockUserRepository,
	*mocks.MockRateProvider,
) {
	t.Helper()
	banks := mocks.NewMockBankRepository(t)
	autos := mocks.NewMockAutomationRepository(t)
	users := mocks.NewMockUserRepository(t)
	ops := mocks.NewMockOperationRepository(t)
	clock := mocks.NewMockClock(t)
	rates := mocks.NewMockRateProvider(t)
	return New(banks, autos, users, ops, passthroughTx(t), clock, testCfg(168*time.Hour, "USD"), rates),
		autos, banks, ops, clock, users, rates
}

func fillAutomation(cap domain.Money) domain.Automation {
	return domain.Automation{
		ID: 3, UserID: userA, Name: "Salary",
		Steps: []domain.AutomationStep{{
			Position: 1, Kind: domain.AutomationKindFill, BankID: 7,
			Currency: domain.CurrencyUSD, AmountCents: cap,
		}},
	}
}
