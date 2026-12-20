package curr_errors

type CurrencyAlreadyExistsError struct {
	Code    string
	Message string
}

func (cE *CurrencyAlreadyExistsError) Error() string {
	return cE.Message + cE.Code
}

func NewCurrencyAlreadyExistsError(code string) *CurrencyAlreadyExistsError {
	return &CurrencyAlreadyExistsError{Code: code, Message: " - currency is already exists"}
}

type ExchangeRateAlreadyExistsError struct {
	Code    string
	Message string
}

func (eE *ExchangeRateAlreadyExistsError) Error() string {
	return eE.Message + eE.Code
}

func NewExchangeRateAlreadyExistsError(code string) *ExchangeRateAlreadyExistsError {
	return &ExchangeRateAlreadyExistsError{Code: code, Message: " - exchRate is already exists"}
}
