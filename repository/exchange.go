package repository

import (
	"database/sql"
	"errors"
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

func (r *ExchangeRepo) GetAll() ([]*ExchangeRateResponse, error) {
	rows, err := r.db.Query(`
		SELECT
			e.Id,
			e.Rate,
			bc.Id, bc.Code, bc.FullName, bc.Sign,
			tc.Id, tc.Code, tc.FullName, tc.Sign
		FROM ExchangeRates e
		INNER JOIN Currencies bc ON bc.Id = e.BaseCurrencyId
		INNER JOIN Currencies tc ON tc.Id = e.TargetCurrencyId
		ORDER BY e.Id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exRates []*ExchangeRateResponse
	for rows.Next() {
		var (
			ex         ExchangeRateResponse
			base, targ Currency
		)
		err := rows.Scan(
			&ex.ID,
			&ex.Rate,
			&base.ID, &base.Code, &base.Name, &base.Sign,
			&targ.ID, &targ.Code, &targ.Name, &targ.Sign,
		)
		if err != nil {
			return nil, err
		}
		ex.BaseCurrency = base
		ex.TargetCurrency = targ
		exRates = append(exRates, &ex)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exRates, nil
}

func (r *ExchangeRepo) GetByCodes(baseCurrencyCode, targetCurrencyCode string) (*ExchangeRateResponse, error) {
	row := r.db.QueryRow(`
		SELECT
			e.Id,
			e.Rate,
			bc.Id, bc.Code, bc.FullName, bc.Sign,
			tc.Id, tc.Code, tc.FullName, tc.Sign
		FROM ExchangeRates e
		INNER JOIN Currencies bc ON bc.Id = e.BaseCurrencyId
		INNER JOIN Currencies tc ON tc.Id = e.TargetCurrencyId
		WHERE bc.Code = ? AND tc.Code = ?
	`, baseCurrencyCode, targetCurrencyCode)

	var (
		ex         ExchangeRateResponse
		base, targ Currency
	)
	err := row.Scan(
		&ex.ID,
		&ex.Rate,
		&base.ID, &base.Code, &base.Name, &base.Sign,
		&targ.ID, &targ.Code, &targ.Name, &targ.Sign,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, curr_errors.NewNotFoundError(baseCurrencyCode + ":" + targetCurrencyCode)
		}
		return nil, curr_errors.NewInternalError(err.Error())
	}

	ex.BaseCurrency = base
	ex.TargetCurrency = targ

	return &ex, nil
}

func (repo *ExchangeRepo) Create(baseCurrencyId, targetCurrencyId int, rate decimal.Decimal) (*ExchangeRateResponse, error) {
	var errMessage string = strconv.Itoa(baseCurrencyId) + ":" + strconv.Itoa(targetCurrencyId)

	result, err := repo.db.Exec(
		`INSERT INTO ExchangeRates (BaseCurrencyId, TargetCurrencyId, Rate) VALUES (?, ?, ?)`,
		baseCurrencyId, targetCurrencyId, rate.String(),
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

	row := repo.db.QueryRow(`
		SELECT
			e.Id,
			e.Rate,
			bc.Id, bc.Code, bc.FullName, bc.Sign,
			tc.Id, tc.Code, tc.FullName, tc.Sign
		FROM ExchangeRates e
		INNER JOIN Currencies bc ON bc.Id = e.BaseCurrencyId
		INNER JOIN Currencies tc ON tc.Id = e.TargetCurrencyId
		WHERE e.Id = ?
	`, id)

	var (
		ex         ExchangeRateResponse
		base, targ Currency
	)
	err = row.Scan(
		&ex.ID,
		&ex.Rate,
		&base.ID, &base.Code, &base.Name, &base.Sign,
		&targ.ID, &targ.Code, &targ.Name, &targ.Sign,
	)
	if err != nil {
		return nil, curr_errors.NewInternalError(err.Error())
	}

	ex.BaseCurrency = base
	ex.TargetCurrency = targ

	return &ex, nil
}

func (repo *ExchangeRepo) Update(exRate *ExchangeRateResponse, rate decimal.Decimal) error {
	result, err := repo.db.Exec(
		`UPDATE ExchangeRates SET Rate = ? WHERE BaseCurrencyId = ? AND TargetCurrencyId = ?`,
		rate.String(),
		exRate.BaseCurrency.ID,
		exRate.TargetCurrency.ID,
	)
	if err != nil {
		return curr_errors.NewInternalError(err.Error())
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return curr_errors.NewInternalError(err.Error())
	}
	if affected == 0 {
		return curr_errors.NewNotFoundError("exchange rate not found")
	}

	return nil
}
