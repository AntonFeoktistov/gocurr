package repository

import (
	"database/sql"
	"gocurr/curr_errors"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

type ExchangeRepo struct {
	db *sql.DB
}

func NewExchangeRepo(db *sql.DB) *ExchangeRepo {
	return &ExchangeRepo{db: db}
}

func (repo *ExchangeRepo) Create(baseCurrencyId, targetCurrencyId int, rate decimal.Decimal) (*ExchangeRate, error) {
	var exchangeRate ExchangeRate
	var errMessage string = strconv.Itoa(baseCurrencyId) + ":" + strconv.Itoa(targetCurrencyId)

	result, err := repo.db.Exec(
		`INSERT INTO ExchangeRates (BaseCurrencyId, TargetCurrencyId, Rate) VALUES (?, ?, ?)`,
		baseCurrencyId, targetCurrencyId, rate,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, curr_errors.NewExchangeRateAlreadyExistsError(errMessage)
		}
		return nil, curr_errors.NewInternalError(err.Error())
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, curr_errors.NewInternalError(err.Error())
	}

	row := repo.db.QueryRow(
		`SELECT Id, BaseCurrencyId, TargetCurrencyId, Rate FROM ExchangeRates WHERE Id = ?`,
		id,
	)
	err = row.Scan(
		&exchangeRate.ID,
		&exchangeRate.BaseCurrencyId,
		&exchangeRate.TargetCurrencyId,
		&exchangeRate.Rate,
	)
	if err != nil {
		return nil, curr_errors.NewInternalError(err.Error())
	}

	return &exchangeRate, nil
}
