package service

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

func validateCode(code string) bool {
	countRunes := utf8.RuneCountInString(code)
	return countRunes == 3
}

func validateName(name string) bool {
	countRunes := utf8.RuneCountInString(name)
	return countRunes > 0 && countRunes < 25
}

func validateSign(sign string) bool {
	countRunes := utf8.RuneCountInString(sign)
	return countRunes > 0 && countRunes < 3
}

func validateRate(rate string) bool {
	rate = strings.TrimSpace(rate)
	val, err := strconv.ParseFloat(rate, 64)
	if err != nil {
		return false
	}

	return !math.IsNaN(val) && !math.IsInf(val, 0) && val > 0
}

func validateCodes(code string) bool {
	countRunes := utf8.RuneCountInString(code)
	return countRunes == 6
}

func validateAmount(amount string) bool {
	amount = strings.TrimSpace(amount)
	val, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return false
	}

	return !math.IsNaN(val) && !math.IsInf(val, 0) && val > 0
}
