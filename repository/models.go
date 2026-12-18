package repository

import "github.com/shopspring/decimal"

type Currency struct {
	ID   int    `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Sign string `json:"sign,omitempty"`
}

type ExchangeRate struct {
	ID             int             `json:"id"`
	BaseCurrency   Currency        `json:"baseCurrency"`
	TargetCurrency Currency        `json:"targetCurrency"`
	Rate           decimal.Decimal `json:"rate"`
}
