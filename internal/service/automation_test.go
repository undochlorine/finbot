package service

import (
	"context"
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
			svc, autos, banks, ops, clock := newAutomationSvc(t)
			if tt.setup != nil {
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
	svc, autos, banks, ops, clock := newAutomationSvc(t)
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
	svc, autos, banks, _, clock := newAutomationSvc(t)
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
	svc, autos, banks, ops, clock := newAutomationSvc(t)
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
	svc, autos, banks, ops, _ := newAutomationSvc(t)
	autos.EXPECT().Delete(ctx, userA, int64(3)).Return(nil)

	require.NoError(t, svc.DeleteAutomation(ctx, userA, 3))
	require.True(t, banks.AssertNotCalled(t, "Delete"))
	require.True(t, banks.AssertNotCalled(t, "Update"))
	require.True(t, banks.AssertNotCalled(t, "UpsertBalance"))
	require.True(t, ops.AssertNotCalled(t, "Append"))
}

func TestGetAndListAutomations(t *testing.T) {
	ctx := context.Background()
	svc, autos, _, _, _ := newAutomationSvc(t)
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

func newAutomationSvc(
	t *testing.T,
) (*Service, *mocks.MockAutomationRepository, *mocks.MockBankRepository, *mocks.MockOperationRepository, *mocks.MockClock) {
	t.Helper()
	banks := mocks.NewMockBankRepository(t)
	autos := mocks.NewMockAutomationRepository(t)
	users := mocks.NewMockUserRepository(t)
	ops := mocks.NewMockOperationRepository(t)
	clock := mocks.NewMockClock(t)
	return New(banks, autos, users, ops, passthroughTx(t), clock, testCfg(168*time.Hour, "USD"), nil),
		autos, banks, ops, clock
}
