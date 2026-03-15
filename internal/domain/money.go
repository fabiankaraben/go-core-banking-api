package domain

import "github.com/shopspring/decimal"

func init() {
	decimal.DivisionPrecision = 10
	decimal.MarshalJSONWithoutQuotes = false
}

// Money is a value object representing a monetary amount with its currency.
type Money struct {
	Amount   decimal.Decimal `json:"amount"`
	Currency string          `json:"currency"`
}

// NewMoney creates a new Money value object.
func NewMoney(amount decimal.Decimal, currency string) Money {
	return Money{Amount: amount, Currency: currency}
}

// NewMoneyFromString parses a string amount into a Money value object.
func NewMoneyFromString(amount, currency string) (Money, error) {
	d, err := decimal.NewFromString(amount)
	if err != nil {
		return Money{}, ErrInvalidAmount
	}
	if d.LessThanOrEqual(decimal.Zero) {
		return Money{}, ErrInvalidAmount
	}
	return Money{Amount: d, Currency: currency}, nil
}

// IsPositive returns true if the amount is greater than zero.
func (m Money) IsPositive() bool {
	return m.Amount.GreaterThan(decimal.Zero)
}

// IsZeroOrNegative returns true if the amount is less than or equal to zero.
func (m Money) IsZeroOrNegative() bool {
	return m.Amount.LessThanOrEqual(decimal.Zero)
}

// Add returns a new Money with the sum of both amounts (same currency assumed).
func (m Money) Add(other Money) Money {
	return Money{Amount: m.Amount.Add(other.Amount), Currency: m.Currency}
}

// Sub returns a new Money with the difference (same currency assumed).
func (m Money) Sub(other Money) Money {
	return Money{Amount: m.Amount.Sub(other.Amount), Currency: m.Currency}
}

// GreaterThanOrEqual returns true if m >= other.
func (m Money) GreaterThanOrEqual(other Money) bool {
	return m.Amount.GreaterThanOrEqual(other.Amount)
}
