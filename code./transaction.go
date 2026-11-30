package domain

import (
	"strings"
	"time"
)

const (
	MinTransactionAmount = 1
	MaxTransactionAmount = 100_000_000
)

type TransactionType string

const (
	TransactionTypeDeposit  TransactionType = "deposit"
	TransactionTypeWithdraw TransactionType = "withdraw"
)

type Currency string

const (
	CurrencyRUB Currency = "RUB"
	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
)

func (c Currency) IsValid() bool {
	switch c {
	case CurrencyRUB, CurrencyUSD, CurrencyEUR:
		return true
	default:
		return false
	}
}

type Transaction struct {
	ID             string
	VaultID        string
	IdempotencyKey string
	Type           TransactionType
	Amount         int64
	Currency       Currency
	CreatedAt      time.Time
}

func NewTransaction(id, vaultID, idempotencyKey string, txType TransactionType, amount int64, currency Currency, now time.Time) (Transaction, error) {
	id = strings.TrimSpace(id)
	vaultID = strings.TrimSpace(vaultID)
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	currency = Currency(strings.ToUpper(strings.TrimSpace(string(currency))))

	if id == "" || vaultID == "" || idempotencyKey == "" {
		return Transaction{}, ErrInvalid
	}
	if txType != TransactionTypeDeposit && txType != TransactionTypeWithdraw {
		return Transaction{}, ErrInvalid
	}
	if amount < MinTransactionAmount || amount > MaxTransactionAmount {
		return Transaction{}, ErrInvalidMoney
	}
	if !currency.IsValid() {
		return Transaction{}, ErrInvalidCurrency
	}

	return Transaction{
		ID:             id,
		VaultID:        vaultID,
		IdempotencyKey: idempotencyKey,
		Type:           txType,
		Amount:         amount,
		Currency:       currency,
		CreatedAt:      now,
	}, nil
}
