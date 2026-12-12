package domain

import "time"

type OperationType string

const (
	OperationAdd      OperationType = "add"
	OperationSpend    OperationType = "spend"
	OperationSet      OperationType = "set"
	OperationDelete   OperationType = "delete"
	OperationRename   OperationType = "rename"
	OperationCurrency OperationType = "currency"
	OperationTransfer OperationType = "transfer"
)

type Operation struct {
	ID           int64
	UserID       UserID
	BankID       *int64
	Type         OperationType
	Amount       Money
	BalanceAfter *Money
	Currency     string
	DestCurrency string
	DestAmount   *Money
	FXRate       string
	Meta         string
	CreatedAt    time.Time
}
