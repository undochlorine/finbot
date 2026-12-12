package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"finbot/internal/domain"
)

func (s *Service) Convert(
	ctx context.Context,
	sourceCurrency, destCurrency string,
	amount domain.Money,
) (domain.Money, string, error) {
	if amount <= 0 {
		return 0, "", domain.ErrInvalidAmount
	}
	source, dest, err := transferCodes(sourceCurrency, destCurrency)
	if err != nil {
		return 0, "", err
	}
	if source == dest {
		return amount, "1", nil
	}
	quote, err := s.quote(ctx, source, dest, amount)
	if err != nil {
		return 0, "", err
	}
	return quote.cents, quote.label, nil
}

func (s *Service) Transfer(
	ctx context.Context,
	userID domain.UserID,
	fromID, toID int64,
	sourceCurrency, destCurrency string,
	amount, confirmedDest domain.Money,
) (domain.Bank, domain.Bank, error) {
	if amount <= 0 {
		return domain.Bank{}, domain.Bank{}, domain.ErrInvalidAmount
	}
	source, dest, err := transferCodes(sourceCurrency, destCurrency)
	if err != nil {
		return domain.Bank{}, domain.Bank{}, err
	}
	if source == dest {
		return s.transferSame(ctx, userID, fromID, toID, source, amount)
	}
	return s.transferFX(ctx, userID, fromID, toID, source, dest, amount, confirmedDest)
}

func (s *Service) transferSame(
	ctx context.Context,
	userID domain.UserID,
	fromID, toID int64,
	code string,
	amount domain.Money,
) (domain.Bank, domain.Bank, error) {
	if fromID == toID {
		return domain.Bank{}, domain.Bank{}, domain.ErrSameBank
	}
	var from, to domain.Bank
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		var err error
		from, to, err = s.lockTransferBanks(ctx, userID, fromID, toID)
		if err != nil {
			return err
		}
		current, ok := from.Amount(code)
		if !ok {
			return domain.ErrCurrencyNotInBank
		}
		nextFrom, err := addMoney(current, -amount)
		if err != nil {
			return err
		}
		destBalance, _ := to.Amount(code)
		nextTo, err := addMoney(destBalance, amount)
		if err != nil {
			return err
		}
		from, to, err = s.applyTransferBalances(ctx, userID, from.ID, to.ID, code, code, nextFrom, nextTo)
		if err != nil {
			return err
		}
		after, _ := from.Amount(code)
		return s.appendTransfer(ctx, userID, from, to.ID, code, amount, after, "", 0, "")
	})
	if err != nil {
		return domain.Bank{}, domain.Bank{}, fmt.Errorf("transfer: %w", err)
	}
	return from, to, nil
}

func (s *Service) transferFX(
	ctx context.Context,
	userID domain.UserID,
	fromID, toID int64,
	source, dest string,
	amount, confirmedDest domain.Money,
) (domain.Bank, domain.Bank, error) {
	var from, to domain.Bank
	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		var err error
		from, to, err = s.lockTransferBanks(ctx, userID, fromID, toID)
		if err != nil {
			if errors.Is(err, domain.ErrBankNotFound) {
				return domain.ErrBanksChanged
			}
			return err
		}
		if _, ok := from.Amount(source); !ok {
			return domain.ErrBanksChanged
		}
		quote, err := s.quote(ctx, source, dest, amount)
		if err != nil {
			return err
		}
		if quote.cents != confirmedDest {
			return &domain.QuoteMovedError{DestCents: quote.cents, RateLabel: quote.label}
		}
		current, _ := from.Amount(source)
		nextFrom, err := addMoney(current, -amount)
		if err != nil {
			return err
		}
		destBalance, _ := to.Amount(dest)
		nextTo, err := addMoney(destBalance, quote.cents)
		if err != nil {
			return err
		}
		from, to, err = s.applyTransferBalances(ctx, userID, from.ID, to.ID, source, dest, nextFrom, nextTo)
		if err != nil {
			return err
		}
		after, _ := from.Amount(source)
		return s.appendTransfer(ctx, userID, from, to.ID, source, amount, after, dest, quote.cents, quote.ratio)
	})
	if err != nil {
		return domain.Bank{}, domain.Bank{}, fmt.Errorf("transfer: %w", err)
	}
	return from, to, nil
}

type fxQuote struct {
	cents domain.Money
	label string
	ratio string
}

func (s *Service) quote(ctx context.Context, source, dest string, amount domain.Money) (fxQuote, error) {
	if s.rates == nil {
		return fxQuote{}, fmt.Errorf("quote: %w", ErrRateUnavailable)
	}
	got, err := s.rates.Quote(ctx, source, dest)
	if err != nil {
		if errors.Is(err, ErrRateUnavailable) {
			return fxQuote{}, fmt.Errorf("quote: %w", err)
		}
		return fxQuote{}, fmt.Errorf("quote: %w", errors.Join(ErrRateUnavailable, err))
	}
	if got.DestPerSource == nil || got.DestPerSource.Sign() <= 0 {
		return fxQuote{}, fmt.Errorf("quote: %w", ErrRateUnavailable)
	}
	cents, err := domain.ConvertCents(int64(amount), got.DestPerSource)
	if err != nil {
		return fxQuote{}, fmt.Errorf("convert: %w", err)
	}
	return fxQuote{
		cents: domain.Money(cents),
		label: domain.FormatRate(got.DestPerSource),
		ratio: domain.RateDecimal(got.DestPerSource),
	}, nil
}

func (s *Service) lockTransferBanks(
	ctx context.Context,
	userID domain.UserID,
	fromID, toID int64,
) (domain.Bank, domain.Bank, error) {
	if fromID == toID {
		bank, err := s.banks.GetByID(ctx, userID, fromID)
		if err != nil {
			return domain.Bank{}, domain.Bank{}, wrapGetBank(fromID, fromID, err)
		}
		return bank, bank, nil
	}
	lowID, highID := fromID, toID
	if toID < fromID {
		lowID, highID = toID, fromID
	}
	low, err := s.banks.GetByID(ctx, userID, lowID)
	if err != nil {
		return domain.Bank{}, domain.Bank{}, wrapGetBank(lowID, fromID, err)
	}
	high, err := s.banks.GetByID(ctx, userID, highID)
	if err != nil {
		return domain.Bank{}, domain.Bank{}, wrapGetBank(highID, fromID, err)
	}
	if fromID == lowID {
		return low, high, nil
	}
	return high, low, nil
}

func (s *Service) applyTransferBalances(
	ctx context.Context,
	userID domain.UserID,
	fromID, toID int64,
	source, dest string,
	nextFrom, nextTo domain.Money,
) (domain.Bank, domain.Bank, error) {
	now := s.clock.Now()
	from, err := s.banks.UpsertBalance(ctx, userID, fromID, source, nextFrom, now)
	if err != nil {
		return domain.Bank{}, domain.Bank{}, fmt.Errorf("debit balance: %w", err)
	}
	to, err := s.banks.UpsertBalance(ctx, userID, toID, dest, nextTo, now)
	if err != nil {
		return domain.Bank{}, domain.Bank{}, fmt.Errorf("credit balance: %w", err)
	}
	if fromID == toID {
		from = to
	}
	if err := s.users.SetLastCurrency(ctx, userID, source, now); err != nil {
		return domain.Bank{}, domain.Bank{}, fmt.Errorf("set last currency: %w", err)
	}
	return from, to, nil
}

func (s *Service) appendTransfer(
	ctx context.Context,
	userID domain.UserID,
	from domain.Bank,
	toID int64,
	source string,
	amount, after domain.Money,
	dest string,
	destCents domain.Money,
	fxRate string,
) error {
	op := domain.Operation{
		UserID:       userID,
		BankID:       ptr(from.ID),
		Type:         domain.OperationTransfer,
		Amount:       amount,
		BalanceAfter: ptr(after),
		Currency:     source,
		Meta:         strconv.FormatInt(toID, 10),
		CreatedAt:    from.UpdatedAt,
	}
	if dest != "" {
		op.DestCurrency = dest
		op.DestAmount = ptr(destCents)
		op.FXRate = fxRate
	}
	return s.appendOp(ctx, op)
}

func transferCodes(sourceCurrency, destCurrency string) (string, string, error) {
	source, err := domain.ParseCurrency(sourceCurrency)
	if err != nil {
		return "", "", fmt.Errorf("currency: %w", err)
	}
	dest, err := domain.ParseCurrency(destCurrency)
	if err != nil {
		return "", "", fmt.Errorf("currency: %w", err)
	}
	return source, dest, nil
}
