package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"finbot/internal/domain"
)

type BankRepository interface {
	Create(ctx context.Context, userID domain.UserID, bank domain.Bank) (domain.Bank, error)
	GetByID(ctx context.Context, userID domain.UserID, bankID int64) (domain.Bank, error)
	GetByName(ctx context.Context, userID domain.UserID, name string) (domain.Bank, error)
	List(ctx context.Context, userID domain.UserID) ([]domain.Bank, error)
	Update(ctx context.Context, userID domain.UserID, bank domain.Bank) (domain.Bank, error)
	Delete(ctx context.Context, userID domain.UserID, bankID int64) error
	TotalIncluded(ctx context.Context, userID domain.UserID) ([]domain.CurrencyTotal, error)
	UpsertBalance(
		ctx context.Context,
		userID domain.UserID,
		bankID int64,
		currency string,
		amount domain.Money,
		at time.Time,
	) (domain.Bank, error)
}

func (s *Service) CreateBank(
	ctx context.Context,
	userID domain.UserID,
	name string,
	includeInTotal bool,
	currency string,
) (domain.Bank, error) {
	name = strings.TrimSpace(name)
	if _, err := domain.NormalizeBankName(name); err != nil {
		return domain.Bank{}, fmt.Errorf("bank name: %w", err)
	}
	code, err := domain.ParseCurrency(currency)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("currency: %w", err)
	}

	_, err = s.banks.GetByName(ctx, userID, name)
	if err == nil {
		return domain.Bank{}, domain.ErrBankNameTaken
	}
	if !errors.Is(err, domain.ErrBankNotFound) {
		return domain.Bank{}, fmt.Errorf("check bank name: %w", err)
	}

	now := s.clock.Now()
	var bank domain.Bank
	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		created, err := s.banks.Create(ctx, userID, domain.Bank{
			UserID:         userID,
			Name:           name,
			IncludeInTotal: includeInTotal,
			CreatedAt:      now,
			UpdatedAt:      now,
		})
		if err != nil {
			return fmt.Errorf("insert bank: %w", err)
		}
		bank, err = s.banks.UpsertBalance(ctx, userID, created.ID, code, 0, now)
		if err != nil {
			return fmt.Errorf("insert balance: %w", err)
		}
		if err := s.users.SetLastCurrency(ctx, userID, code, now); err != nil {
			return fmt.Errorf("set last currency: %w", err)
		}
		return nil
	}); err != nil {
		return domain.Bank{}, fmt.Errorf("create bank: %w", err)
	}
	return bank, nil
}

func (s *Service) Add(
	ctx context.Context,
	userID domain.UserID,
	bankID int64,
	currency string,
	amount domain.Money,
) (domain.Bank, error) {
	if amount < 0 {
		return domain.Bank{}, domain.ErrInvalidAmount
	}
	code, err := domain.ParseCurrency(currency)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("currency: %w", err)
	}
	return s.changeBalance(ctx, userID, domain.OperationAdd, code, amount, func(ctx context.Context) (domain.Bank, error) {
		return s.shift(ctx, userID, bankID, code, amount, true)
	})
}

func (s *Service) Spend(
	ctx context.Context,
	userID domain.UserID,
	bankID int64,
	currency string,
	amount domain.Money,
) (domain.Bank, error) {
	if amount < 0 {
		return domain.Bank{}, domain.ErrInvalidAmount
	}
	code, err := domain.ParseCurrency(currency)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("currency: %w", err)
	}
	return s.changeBalance(
		ctx, userID, domain.OperationSpend, code, amount,
		func(ctx context.Context) (domain.Bank, error) {
			return s.shift(ctx, userID, bankID, code, -amount, false)
		},
	)
}

func (s *Service) Set(
	ctx context.Context,
	userID domain.UserID,
	bankID int64,
	currency string,
	amount domain.Money,
) (domain.Bank, error) {
	code, err := domain.ParseCurrency(currency)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("currency: %w", err)
	}
	return s.changeBalance(ctx, userID, domain.OperationSet, code, amount, func(ctx context.Context) (domain.Bank, error) {
		return s.put(ctx, userID, bankID, code, amount)
	})
}

func (s *Service) Delete(ctx context.Context, userID domain.UserID, bankID int64) error {
	if err := s.tx.InTx(ctx, func(ctx context.Context) error {
		bank, err := s.banks.GetByID(ctx, userID, bankID)
		if err != nil {
			return fmt.Errorf("get bank: %w", err)
		}
		if err := s.appendOp(ctx, domain.Operation{
			UserID:    userID,
			BankID:    ptr(bank.ID),
			Type:      domain.OperationDelete,
			Amount:    0,
			Meta:      bank.Name,
			CreatedAt: s.clock.Now(),
		}); err != nil {
			return err
		}
		if err := s.banks.Delete(ctx, userID, bankID); err != nil {
			return fmt.Errorf("delete bank: %w", err)
		}
		return nil
	}); err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	return nil
}

func (s *Service) Get(ctx context.Context, userID domain.UserID, bankID int64) (domain.Bank, error) {
	bank, err := s.banks.GetByID(ctx, userID, bankID)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("get bank: %w", err)
	}
	return bank, nil
}

func (s *Service) GetByName(ctx context.Context, userID domain.UserID, name string) (domain.Bank, error) {
	bank, err := s.banks.GetByName(ctx, userID, name)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("get bank by name: %w", err)
	}
	return bank, nil
}

func (s *Service) List(ctx context.Context, userID domain.UserID) ([]domain.Bank, error) {
	banks, err := s.banks.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list banks: %w", err)
	}
	return banks, nil
}

func (s *Service) Total(ctx context.Context, userID domain.UserID) ([]domain.CurrencyTotal, error) {
	totals, err := s.banks.TotalIncluded(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("total: %w", err)
	}
	return groupedTotals(totals), nil
}

func (s *Service) All(ctx context.Context, userID domain.UserID) ([]domain.Bank, []domain.CurrencyTotal, error) {
	banks, err := s.List(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	totals, err := s.Total(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	return banks, totals, nil
}

func groupedTotals(rows []domain.CurrencyTotal) []domain.CurrencyTotal {
	if len(rows) == 0 {
		return []domain.CurrencyTotal{{Currency: domain.CurrencyUSD, Amount: 0}}
	}
	out := slices.Clone(rows)
	slices.SortFunc(out, func(a, b domain.CurrencyTotal) int {
		return domain.CompareCurrency(a.Currency, b.Currency)
	})
	return out
}

func (s *Service) Toggle(ctx context.Context, userID domain.UserID, bankID int64) (domain.Bank, error) {
	bank, err := s.banks.GetByID(ctx, userID, bankID)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("get bank: %w", err)
	}
	bank.IncludeInTotal = !bank.IncludeInTotal
	return s.save(ctx, userID, bank)
}

func (s *Service) Rename(ctx context.Context, userID domain.UserID, bankID int64, newName string) (domain.Bank, error) {
	newName = strings.TrimSpace(newName)
	if _, err := domain.NormalizeBankName(newName); err != nil {
		return domain.Bank{}, fmt.Errorf("bank name: %w", err)
	}

	var updated domain.Bank
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		bank, err := s.banks.GetByID(ctx, userID, bankID)
		if err != nil {
			return fmt.Errorf("get bank: %w", err)
		}
		existing, err := s.banks.GetByName(ctx, userID, newName)
		if err == nil && existing.ID != bank.ID {
			return domain.ErrBankNameTaken
		}
		if err != nil && !errors.Is(err, domain.ErrBankNotFound) {
			return fmt.Errorf("check bank name: %w", err)
		}
		oldName := bank.Name
		bank.Name = newName
		updated, err = s.save(ctx, userID, bank)
		if err != nil {
			return err
		}
		return s.appendOp(ctx, domain.Operation{
			UserID:    userID,
			BankID:    ptr(updated.ID),
			Type:      domain.OperationRename,
			Amount:    0,
			Meta:      oldName + " -> " + newName,
			CreatedAt: updated.UpdatedAt,
		})
	})
	if err != nil {
		return domain.Bank{}, fmt.Errorf("rename: %w", err)
	}
	return updated, nil
}

func (s *Service) Transfer(
	ctx context.Context,
	userID domain.UserID,
	fromID, toID int64,
	currency string,
	amount domain.Money,
) (domain.Bank, domain.Bank, error) {
	if amount <= 0 {
		return domain.Bank{}, domain.Bank{}, domain.ErrInvalidAmount
	}
	if fromID == toID {
		return domain.Bank{}, domain.Bank{}, domain.ErrSameBank
	}
	code, err := domain.ParseCurrency(currency)
	if err != nil {
		return domain.Bank{}, domain.Bank{}, fmt.Errorf("currency: %w", err)
	}

	var from, to domain.Bank
	err = s.tx.InTx(ctx, func(ctx context.Context) error {
		lowID, highID := fromID, toID
		if toID < fromID {
			lowID, highID = toID, fromID
		}
		low, err := s.banks.GetByID(ctx, userID, lowID)
		if err != nil {
			return wrapGetBank(lowID, fromID, err)
		}
		high, err := s.banks.GetByID(ctx, userID, highID)
		if err != nil {
			return wrapGetBank(highID, fromID, err)
		}
		if fromID == lowID {
			from, to = low, high
		} else {
			from, to = high, low
		}
		current, ok := from.Amount(code)
		if !ok {
			return domain.ErrCurrencyNotInBank
		}
		nextFrom, err := addMoney(current, -amount)
		if err != nil {
			return err
		}
		dest, _ := to.Amount(code)
		nextTo, err := addMoney(dest, amount)
		if err != nil {
			return err
		}
		now := s.clock.Now()
		from, err = s.banks.UpsertBalance(ctx, userID, from.ID, code, nextFrom, now)
		if err != nil {
			return fmt.Errorf("debit balance: %w", err)
		}
		to, err = s.banks.UpsertBalance(ctx, userID, to.ID, code, nextTo, now)
		if err != nil {
			return fmt.Errorf("credit balance: %w", err)
		}
		if err := s.users.SetLastCurrency(ctx, userID, code, now); err != nil {
			return fmt.Errorf("set last currency: %w", err)
		}
		after, _ := from.Amount(code)
		return s.appendOp(ctx, domain.Operation{
			UserID:       userID,
			BankID:       ptr(from.ID),
			Type:         domain.OperationTransfer,
			Amount:       amount,
			BalanceAfter: ptr(after),
			Currency:     code,
			Meta:         strconv.FormatInt(to.ID, 10),
			CreatedAt:    now,
		})
	})
	if err != nil {
		return domain.Bank{}, domain.Bank{}, fmt.Errorf("transfer: %w", err)
	}
	return from, to, nil
}

func (s *Service) shift(
	ctx context.Context,
	userID domain.UserID,
	bankID int64,
	code string,
	delta domain.Money,
	createMissing bool,
) (domain.Bank, error) {
	bank, err := s.banks.GetByID(ctx, userID, bankID)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("get bank: %w", err)
	}
	current, ok := bank.Amount(code)
	if !ok {
		if !createMissing {
			return domain.Bank{}, domain.ErrCurrencyNotInBank
		}
		current = 0
	}
	next, err := addMoney(current, delta)
	if err != nil {
		return domain.Bank{}, err
	}
	updated, err := s.banks.UpsertBalance(ctx, userID, bankID, code, next, s.clock.Now())
	if err != nil {
		return domain.Bank{}, fmt.Errorf("upsert balance: %w", err)
	}
	return updated, nil
}

func (s *Service) put(
	ctx context.Context,
	userID domain.UserID,
	bankID int64,
	code string,
	amount domain.Money,
) (domain.Bank, error) {
	if _, err := s.banks.GetByID(ctx, userID, bankID); err != nil {
		return domain.Bank{}, fmt.Errorf("get bank: %w", err)
	}
	updated, err := s.banks.UpsertBalance(ctx, userID, bankID, code, amount, s.clock.Now())
	if err != nil {
		return domain.Bank{}, fmt.Errorf("upsert balance: %w", err)
	}
	return updated, nil
}

func (s *Service) save(ctx context.Context, userID domain.UserID, bank domain.Bank) (domain.Bank, error) {
	bank.UpdatedAt = s.clock.Now()
	updated, err := s.banks.Update(ctx, userID, bank)
	if err != nil {
		return domain.Bank{}, fmt.Errorf("update bank: %w", err)
	}
	return updated, nil
}

func addMoney(cur, delta domain.Money) (domain.Money, error) {
	a, b := int64(cur), int64(delta)
	sum := a + b
	if (b > 0 && sum < a) || (b < 0 && sum > a) {
		return 0, domain.ErrInvalidAmount
	}
	return domain.Money(sum), nil
}

func (s *Service) changeBalance(
	ctx context.Context,
	userID domain.UserID,
	typ domain.OperationType,
	code string,
	amount domain.Money,
	mutate func(ctx context.Context) (domain.Bank, error),
) (domain.Bank, error) {
	var updated domain.Bank
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		var err error
		updated, err = mutate(ctx)
		if err != nil {
			return err
		}
		if err := s.users.SetLastCurrency(ctx, userID, code, updated.UpdatedAt); err != nil {
			return fmt.Errorf("set last currency: %w", err)
		}
		after, _ := updated.Amount(code)
		return s.appendOp(ctx, domain.Operation{
			UserID:       userID,
			BankID:       ptr(updated.ID),
			Type:         typ,
			Amount:       amount,
			BalanceAfter: ptr(after),
			Currency:     code,
			Meta:         updated.Name,
			CreatedAt:    updated.UpdatedAt,
		})
	})
	if err != nil {
		return domain.Bank{}, fmt.Errorf("change balance: %w", err)
	}
	return updated, nil
}

func (s *Service) appendOp(ctx context.Context, op domain.Operation) error {
	if err := s.ops.Append(ctx, op); err != nil {
		return fmt.Errorf("append operation: %w", err)
	}
	return nil
}

func wrapGetBank(id, fromID int64, err error) error {
	if id == fromID {
		return fmt.Errorf("get from bank: %w", err)
	}
	return fmt.Errorf("get to bank: %w", err)
}

func ptr[T any](v T) *T {
	return &v
}
