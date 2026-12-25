package service

import (
	"gocurr/currerrors"
	"gocurr/repository"
)

type CurrencyService struct {
	repo *repository.CurrencyRepo
}

func NewCurrencyService(repo *repository.CurrencyRepo) *CurrencyService {
	return &CurrencyService{repo: repo}
}

func (service *CurrencyService) ListCurrencies() ([]*repository.Currency, error) {
	return service.repo.GetAll()
}

func (service *CurrencyService) GetByCode(code string) (*repository.Currency, error) {
	if !validateCode(code) {
		return nil, currerrors.Invalid(code)
	}
	currency, err := service.repo.GetByCode(code)

	if err != nil {
		return nil, err
	}
	return currency, nil
}

func (service *CurrencyService) CreateCurrency(name, code, sign string) (*repository.Currency, error) {

	if !validateCode(code) || !validateName(name) || !validateSign(sign) {
		return nil, currerrors.Invalid(code)
	}

	newCurrency, err := service.repo.CreateCurrency(name, code, sign)
	if err != nil {
		return nil, err
	}
	return newCurrency, nil
}
