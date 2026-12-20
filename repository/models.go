package repository

type Currency struct {
	ID   int    `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	Sign string `json:"sign,omitempty"`
}

type ExchangeRate struct {
	ID               int    `json:"id"`
	BaseCurrencyId   int    `json:"baseCurrencyId"`
	TargetCurrencyId int    `json:"targetCurrencyId"`
	Rate             string `json:"rate"`
}
