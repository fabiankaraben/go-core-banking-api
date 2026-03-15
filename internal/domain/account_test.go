package domain_test

import (
	"testing"

	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newActiveAccount(balance string) *domain.Account {
	b, _ := decimal.NewFromString(balance)
	return &domain.Account{
		ID:      "acc-001",
		Balance: b,
		Status:  domain.AccountStatusActive,
		Version: 1,
	}
}

func TestAccount_Debit_Success(t *testing.T) {
	acc := newActiveAccount("500.00")
	err := acc.Debit(decimal.NewFromFloat(200))
	require.NoError(t, err)
	assert.Equal(t, "300", acc.Balance.String())
}

func TestAccount_Debit_InsufficientFunds(t *testing.T) {
	acc := newActiveAccount("100.00")
	err := acc.Debit(decimal.NewFromFloat(200))
	assert.ErrorIs(t, err, domain.ErrInsufficientFunds)
}

func TestAccount_Debit_BlockedAccount(t *testing.T) {
	acc := newActiveAccount("1000.00")
	acc.Status = domain.AccountStatusBlocked
	err := acc.Debit(decimal.NewFromFloat(100))
	assert.ErrorIs(t, err, domain.ErrAccountBlocked)
}

func TestAccount_Credit_Success(t *testing.T) {
	acc := newActiveAccount("100.00")
	err := acc.Credit(decimal.NewFromFloat(50))
	require.NoError(t, err)
	assert.Equal(t, "150", acc.Balance.String())
}

func TestAccount_Credit_BlockedAccount(t *testing.T) {
	acc := newActiveAccount("100.00")
	acc.Status = domain.AccountStatusBlocked
	err := acc.Credit(decimal.NewFromFloat(50))
	assert.ErrorIs(t, err, domain.ErrAccountBlocked)
}

func TestAccount_IsActive(t *testing.T) {
	active := newActiveAccount("0")
	assert.True(t, active.IsActive())

	active.Status = domain.AccountStatusBlocked
	assert.False(t, active.IsActive())
}

func TestAccount_CanDebit(t *testing.T) {
	acc := newActiveAccount("100.00")
	assert.True(t, acc.CanDebit(decimal.NewFromFloat(100)))
	assert.False(t, acc.CanDebit(decimal.NewFromFloat(100.01)))
}
