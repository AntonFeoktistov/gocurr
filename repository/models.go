package repository

import "github.com/shopspring/decimal"

type Currency struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Sign string `json:"sign,omitempty"`
}

type ExchangeRateResponse struct {
	ID             int             `json:"id"`
	BaseCurrency   Currency        `json:"baseCurrency"`
	TargetCurrency Currency        `json:"targetCurrency"`
	Rate           decimal.Decimal `json:"rate"`
}

type ConvertResponse struct {
	BaseCurrency    Currency        `json:"baseCurrency"`
	TargetCurrency  Currency        `json:"targetCurrency"`
	Rate            decimal.Decimal `json:"rate"`
	Amount          decimal.Decimal `json:"amount"`
	ConvertedAmount decimal.Decimal `json:"convertedAmount"`
}
