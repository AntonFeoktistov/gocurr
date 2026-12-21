package service

import (
	"errors"
	"strings"

	"gocurr/curr_errors"
	"gocurr/repository"

	"github.com/shopspring/decimal"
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
		err := curr_errors.NewNotValidError(codes)
		return nil, err
	}

	baseCurrencyCode, targetCurrencyCode := parseCodes(codes)

	exRate, err := s.exchangeRepo.GetByCodes(baseCurrencyCode, targetCurrencyCode)
	if err != nil {
		return nil, err
	}

	return exRate, nil
}

func (s *ExchangeService) Create(baseCurrencyCode, targetCurrencyCode, rate string) (*repository.ExchangeRateResponse, error) {
	if !validateCode(baseCurrencyCode) || !validateCode(targetCurrencyCode) || !validateRate(rate) {
		return nil, curr_errors.NewNotValidError(rate)
	}

	if baseCurrencyCode == targetCurrencyCode {
		return nil, curr_errors.NewNotValidError(rate)
	}

	baseCurrencyCode = strings.ToUpper(baseCurrencyCode)
	targetCurrencyCode = strings.ToUpper(targetCurrencyCode)

	rateDec, err := makeRateDecimal(rate)
	if err != nil {
		return nil, err
	}

	baseCurrency, err := s.currRepo.GetByCode(baseCurrencyCode)
	if err != nil {
		if errors.Is(err, curr_errors.ErrNotFound) {
			return nil, curr_errors.NewNotFoundError(baseCurrencyCode)
		}
		return nil, err
	}

	targetCurrency, err := s.currRepo.GetByCode(targetCurrencyCode)
	if err != nil {
		if errors.Is(err, curr_errors.ErrNotFound) {
			return nil, curr_errors.NewNotFoundError(targetCurrencyCode)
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
		err := curr_errors.NewNotValidError(codes)
		return nil, err
	}

	baseCurrencyCode, targetCurrencyCode := parseCodes(codes)

	if baseCurrencyCode == targetCurrencyCode {
		return nil, curr_errors.NewNotValidError(rate)
	}

	baseCurrencyCode = strings.ToUpper(baseCurrencyCode)
	targetCurrencyCode = strings.ToUpper(targetCurrencyCode)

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
	exRate.Rate = rateDec.String()

	return exRate, nil
}

func makeRateDecimal(rateString string) (decimal.Decimal, error) {
	rate, err := decimal.NewFromString(rateString)
	if err != nil {
		return decimal.Decimal{}, curr_errors.NewNotValidError(rateString)
	}

	if !rate.IsPositive() {
		return decimal.Decimal{}, curr_errors.NewNotValidError(rateString)
	}

	if rate.Exponent() < -6 {
		rate = rate.Round(6)
	}

	return rate, nil
}

func parseCodes(codes string) (base, target string) {
	return codes[:3], codes[3:]
}
