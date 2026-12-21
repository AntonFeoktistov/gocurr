package service

import (
	"gocurr/curr_errors"

	"github.com/shopspring/decimal"
)

func parseCodes(codes string) (base, target string) {
	return codes[:3], codes[3:]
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
