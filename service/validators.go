package service

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

func validateCode(code string) bool {
	code = strings.TrimSpace(code)
	if len(code) != 3 {
		return false
	}
	for _, r := range code {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func validateName(name string) bool {
	name = strings.TrimSpace(name)
	countRunes := utf8.RuneCountInString(name)
	return countRunes > 0 && countRunes < 40
}

func validateSign(sign string) bool {
	sign = strings.TrimSpace(sign)
	countRunes := utf8.RuneCountInString(sign)
	return countRunes > 0 && countRunes <= 3
}

func validateRate(rate string) bool {
	rate = strings.TrimSpace(rate)
	if rate == "" {
		return false
	}
	val, err := strconv.ParseFloat(rate, 64)
	if err != nil {
		return false
	}
	return !math.IsNaN(val) && !math.IsInf(val, 0) && val > 0
}

func validateCodes(codes string) bool {
	codes = strings.TrimSpace(codes)
	if len(codes) != 6 {
		return false
	}
	return validateCode(codes[:3]) && validateCode(codes[3:])
}

func validateAmount(amount string) bool {
	amount = strings.TrimSpace(amount)
	if amount == "" {
		return false
	}
	val, err := strconv.ParseFloat(amount, 64)
	if err != nil {
		return false
	}
	return !math.IsNaN(val) && !math.IsInf(val, 0) && val >= 0
}
