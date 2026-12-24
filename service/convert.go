package service

import (
	"errors"
	"strings"

	"gocurr/curr_errors"
	"gocurr/repository"

	"github.com/shopspring/decimal"
)

const usdCode = "USD"

type ConvertService struct {
	exchangeService *ExchangeService
}

func NewConvertService(exchangeService *ExchangeService) *ConvertService {
	return &ConvertService{exchangeService: exchangeService}
}

func (s *ConvertService) Convert(fromCode, toCode, amount string) (*repository.ConvertResponse, error) {
	fromCode = strings.TrimSpace(fromCode)
	toCode = strings.TrimSpace(toCode)

	if !validateCode(fromCode) || !validateCode(toCode) || !validateAmount(amount) {
		return nil, curr_errors.NewNotValidError(fromCode + ":" + toCode)
	}

	if fromCode == toCode {
		return nil, curr_errors.NewNotValidError(fromCode + ":" + toCode)
	}

	amountDec, err := decimal.NewFromString(amount)
	if err != nil {
		return nil, curr_errors.NewNotValidError("amount: " + amount)
	}

	resp, err := s.convertAB(fromCode, toCode, amountDec)
	if err == nil {
		return resp, nil
	}
	var notFound *curr_errors.NotFoundError
	if !errors.As(err, &notFound) {
		return nil, err
	}

	resp, err = s.convertBA(fromCode, toCode, amountDec)
	if err == nil {
		return resp, nil
	}
	if !errors.As(err, &notFound) {
		return nil, err
	}

	resp, err = s.convertViaUSD(fromCode, toCode, amountDec)
	if err == nil {
		return resp, nil
	}
	return nil, err
}

func (s *ConvertService) convertAB(fromCode, toCode string, amount decimal.Decimal) (*repository.ConvertResponse, error) {
	exRate, err := s.exchangeService.GetByCodes(fromCode + toCode)
	if err != nil {
		return nil, err
	}

	converted := exRate.Rate.Mul(amount).Round(2)

	return &repository.ConvertResponse{
		BaseCurrency:    exRate.BaseCurrency,
		TargetCurrency:  exRate.TargetCurrency,
		Rate:            exRate.Rate,
		Amount:          amount,
		ConvertedAmount: converted,
	}, nil
}

func (s *ConvertService) convertBA(fromCode, toCode string, amount decimal.Decimal) (*repository.ConvertResponse, error) {
	exRate, err := s.exchangeService.GetByCodes(toCode + fromCode)
	if err != nil {
		return nil, err
	}

	reverseRate := exRate.Rate
	if reverseRate.IsZero() {
		return nil, curr_errors.NewInternalError("reverse rate is zero")
	}

	rate := decimal.NewFromInt(1).Div(reverseRate)
	converted := rate.Mul(amount).Round(2)

	return &repository.ConvertResponse{
		BaseCurrency:    exRate.TargetCurrency,
		TargetCurrency:  exRate.BaseCurrency,
		Rate:            rate,
		Amount:          amount,
		ConvertedAmount: converted,
	}, nil
}

func (s *ConvertService) convertViaUSD(fromCode, toCode string, amount decimal.Decimal) (*repository.ConvertResponse, error) {
	if fromCode == usdCode || toCode == usdCode {
		return nil, curr_errors.NewNotFoundError(fromCode + ":" + toCode)
	}

	usdToFrom, err := s.exchangeService.GetByCodes(usdCode + fromCode)
	if err != nil {
		return nil, err
	}
	usdToTarget, err := s.exchangeService.GetByCodes(usdCode + toCode)
	if err != nil {
		return nil, err
	}
	if usdToFrom.Rate.IsZero() {
		return nil, curr_errors.NewInternalError("usd-to-from rate is zero")
	}

	rate := usdToTarget.Rate.Div(usdToFrom.Rate)
	converted := rate.Mul(amount).Round(2)

	return &repository.ConvertResponse{
		BaseCurrency:    usdToFrom.TargetCurrency,
		TargetCurrency:  usdToTarget.TargetCurrency,
		Rate:            rate,
		Amount:          amount,
		ConvertedAmount: converted,
	}, nil
}
