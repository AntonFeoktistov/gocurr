package service

import (
	"gocurr/currerrors"
	"gocurr/repository"
)

type ExchangeService struct {
	exchangeRepo *repository.ExchangeRepo
	currRepo     *repository.CurrencyRepo
}

func NewExchangeService(exchangeRepo *repository.ExchangeRepo, currRepo *repository.CurrencyRepo) *ExchangeService {
	return &ExchangeService{exchangeRepo: exchangeRepo, currRepo: currRepo}
}

func (s *ExchangeService) ListRates() ([]*repository.ExchangeRateResponse, error) {
	return s.exchangeRepo.GetAll()
}

func (s *ExchangeService) GetByCodes(codes string) (*repository.ExchangeRateResponse, error) {
	if !validateCodes(codes) {
		return nil, currerrors.Invalid(codes)
	}

	baseCurrencyCode, targetCurrencyCode := parseCodes(codes)
	if baseCurrencyCode == targetCurrencyCode {
		return nil, currerrors.Invalid(codes)
	}

	exRate, err := s.exchangeRepo.GetByCodes(baseCurrencyCode, targetCurrencyCode)
	if err != nil {
		return nil, err
	}
	return exRate, nil
}

func (s *ExchangeService) Create(baseCurrencyCode, targetCurrencyCode, rate string) (*repository.ExchangeRateResponse, error) {
	if !validateCode(baseCurrencyCode) || !validateCode(targetCurrencyCode) || !validateRate(rate) {
		return nil, currerrors.Invalid(rate)
	}

	if baseCurrencyCode == targetCurrencyCode {
		return nil, currerrors.Invalid(rate)
	}

	rateDec, err := makeRateDecimal(rate)
	if err != nil {
		return nil, err
	}

	baseCurrency, err := s.currRepo.GetByCode(baseCurrencyCode)
	if err != nil {
		if currerrors.IsKind(err, currerrors.KindNotFound) {
			return nil, currerrors.NotFound(baseCurrencyCode)
		}
		return nil, err
	}

	targetCurrency, err := s.currRepo.GetByCode(targetCurrencyCode)
	if err != nil {
		if currerrors.IsKind(err, currerrors.KindNotFound) {
			return nil, currerrors.NotFound(targetCurrencyCode)
		}
		return nil, err
	}

	exchangeRate, err := s.exchangeRepo.Create(baseCurrency.ID, targetCurrency.ID, rateDec)
	if err != nil {
		return nil, err
	}

	return exchangeRate, nil
}

func (s *ExchangeService) Update(codes, rate string) (*repository.ExchangeRateResponse, error) {
	if !validateCodes(codes) || !validateRate(rate) {
		return nil, currerrors.Invalid(codes)
	}

	baseCurrencyCode, targetCurrencyCode := parseCodes(codes)

	if baseCurrencyCode == targetCurrencyCode {
		return nil, currerrors.Invalid(rate)
	}

	rateDec, err := makeRateDecimal(rate)
	if err != nil {
		return nil, err
	}

	exRate, err := s.exchangeRepo.GetByCodes(baseCurrencyCode, targetCurrencyCode)
	if err != nil {
		return nil, err
	}

	err = s.exchangeRepo.Update(exRate, rateDec)
	if err != nil {
		return nil, err
	}
	exRate.Rate = rateDec

	return exRate, nil
}
