package repository

type Currency struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Sign string `json:"sign,omitempty"`
}

type ExchangeRate struct {
	ID               int    `json:"id"`
	BaseCurrencyId   int    `json:"baseCurrencyId"`
	TargetCurrencyId int    `json:"targetCurrencyId"`
	Rate             string `json:"rate"`
}

type ExchangeRateResponse struct {
	ID             int      `json:"id"`
	BaseCurrency   Currency `json:"baseCurrency"`
	TargetCurrency Currency `json:"targetCurrency"`
	Rate           string   `json:"rate"`
}

type ConvertResponse struct {
	BaseCurrency    Currency `json:"baseCurrency"`
	TargetCurrency  Currency `json:"targetCurrency"`
	Rate            string   `json:"rate"`
	Amount          string   `json:"amount"`
	ConvertedAmount string   `json:"convertedAmount"`
}
