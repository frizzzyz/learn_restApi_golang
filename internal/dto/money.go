package dto

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// Money menerima angka JSON maupun string, lalu selalu mengirim balik string
// dua desimal. Uang tidak pernah diproses sebagai float.
type Money struct {
	amount decimal.Decimal
	err    error
}

func NewMoney(d decimal.Decimal) Money {
	return Money{amount: d}
}

func (m Money) Decimal() decimal.Decimal {
	return m.amount
}

func (m Money) Err() error {
	return m.err
}

func (m Money) IsNegative() bool {
	return m.amount.IsNegative()
}

func (m *Money) UnmarshalJSON(data []byte) error {
	raw := strings.TrimSpace(string(data))
	raw = strings.Trim(raw, `"`)

	m.err = nil
	if raw == "" || raw == "null" {
		return nil
	}

	value, err := decimal.NewFromString(raw)
	if err != nil {
		m.err = fmt.Errorf("nilai uang tidak valid")
		return nil
	}
	m.amount = value
	return nil
}

func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.amount.StringFixed(2))
}
