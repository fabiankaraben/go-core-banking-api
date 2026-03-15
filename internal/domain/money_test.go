package domain_test

import (
	"testing"

	"github.com/fabiankaraben/go-core-banking-api/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMoneyFromString_Valid(t *testing.T) {
	m, err := domain.NewMoneyFromString("100.50", "USD")
	require.NoError(t, err)
	assert.Equal(t, "100.5", m.Amount.String())
	assert.Equal(t, "USD", m.Currency)
}

func TestNewMoneyFromString_InvalidString(t *testing.T) {
	_, err := domain.NewMoneyFromString("not-a-number", "USD")
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)
}

func TestNewMoneyFromString_ZeroAmount(t *testing.T) {
	_, err := domain.NewMoneyFromString("0", "USD")
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)
}

func TestNewMoneyFromString_NegativeAmount(t *testing.T) {
	_, err := domain.NewMoneyFromString("-10", "USD")
	assert.ErrorIs(t, err, domain.ErrInvalidAmount)
}

func TestMoney_Add(t *testing.T) {
	a := domain.NewMoney(decimal.NewFromFloat(100), "USD")
	b := domain.NewMoney(decimal.NewFromFloat(50), "USD")
	result := a.Add(b)
	assert.Equal(t, "150", result.Amount.String())
}

func TestMoney_Sub(t *testing.T) {
	a := domain.NewMoney(decimal.NewFromFloat(100), "USD")
	b := domain.NewMoney(decimal.NewFromFloat(30), "USD")
	result := a.Sub(b)
	assert.Equal(t, "70", result.Amount.String())
}

func TestMoney_IsPositive(t *testing.T) {
	pos := domain.NewMoney(decimal.NewFromFloat(1), "USD")
	assert.True(t, pos.IsPositive())

	zero := domain.NewMoney(decimal.Zero, "USD")
	assert.False(t, zero.IsPositive())
}
