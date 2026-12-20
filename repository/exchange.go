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

	var exchanges []*ExchangeRateResponse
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
		exchanges = append(exchanges, &ex)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return exchanges, nil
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
