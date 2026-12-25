package repository

import (
	"database/sql"
	"errors"
	"strconv"

	"gocurr/currerrors"

	"github.com/mattn/go-sqlite3"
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
			e.Id, e.Rate,
			bc.Id, bc.Code, bc.FullName, bc.Sign,
			tc.Id, tc.Code, tc.FullName, tc.Sign
		FROM ExchangeRates e
		INNER JOIN Currencies bc ON bc.Id = e.BaseCurrencyId
		INNER JOIN Currencies tc ON tc.Id = e.TargetCurrencyId
		ORDER BY e.Id
	`)
	if err != nil {
		return nil, mapError(err, "")
	}
	defer rows.Close()

	exRates := make([]*ExchangeRateResponse, 0)
	for rows.Next() {
		var (
			ex         ExchangeRateResponse
			base, targ Currency
		)
		if err := rows.Scan(
			&ex.ID, &ex.Rate,
			&base.ID, &base.Code, &base.Name, &base.Sign,
			&targ.ID, &targ.Code, &targ.Name, &targ.Sign,
		); err != nil {
			return nil, mapError(err, "")
		}
		ex.BaseCurrency = base
		ex.TargetCurrency = targ
		exRates = append(exRates, &ex)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err, "")
	}
	return exRates, nil
}

func (r *ExchangeRepo) GetByCodes(baseCurrencyCode, targetCurrencyCode string) (*ExchangeRateResponse, error) {
	row := r.db.QueryRow(`
		SELECT
			e.Id, e.Rate,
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
	if err := row.Scan(
		&ex.ID, &ex.Rate,
		&base.ID, &base.Code, &base.Name, &base.Sign,
		&targ.ID, &targ.Code, &targ.Name, &targ.Sign,
	); err != nil {
		return nil, mapError(err, baseCurrencyCode+":"+targetCurrencyCode)
	}
	ex.BaseCurrency = base
	ex.TargetCurrency = targ
	return &ex, nil
}

func (r *ExchangeRepo) Create(baseCurrencyId, targetCurrencyId int, rate decimal.Decimal) (*ExchangeRateResponse, error) {
	code := currencyPair(baseCurrencyId, targetCurrencyId)

	result, err := r.db.Exec(
		`INSERT INTO ExchangeRates (BaseCurrencyId, TargetCurrencyId, Rate) VALUES (?, ?, ?)`,
		baseCurrencyId, targetCurrencyId, rate.String(),
	)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return nil, currerrors.NewExchangeRateAlreadyExistsError(code)
		}
		return nil, mapError(err, code)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, currerrors.NewInternalError(err.Error())
	}

	row := r.db.QueryRow(`
		SELECT
			e.Id, e.Rate,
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
	if err := row.Scan(
		&ex.ID, &ex.Rate,
		&base.ID, &base.Code, &base.Name, &base.Sign,
		&targ.ID, &targ.Code, &targ.Name, &targ.Sign,
	); err != nil {
		return nil, currerrors.NewInternalError(err.Error())
	}
	ex.BaseCurrency = base
	ex.TargetCurrency = targ
	return &ex, nil
}

func (r *ExchangeRepo) Update(exRate *ExchangeRateResponse, rate decimal.Decimal) error {
	result, err := r.db.Exec(
		`UPDATE ExchangeRates SET Rate = ? WHERE BaseCurrencyId = ? AND TargetCurrencyId = ?`,
		rate.String(), exRate.BaseCurrency.ID, exRate.TargetCurrency.ID,
	)
	if err != nil {
		return mapError(err, "")
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return mapError(err, "")
	}
	if affected == 0 {
		return currerrors.NewNotFoundError("exchange rate not found")
	}
	return nil
}

func currencyPair(baseId, targetId int) string {
	return strconv.Itoa(baseId) + ":" + strconv.Itoa(targetId)
}
