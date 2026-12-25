package repository

import (
	"database/sql"
	"errors"

	"gocurr/currerrors"

	"github.com/mattn/go-sqlite3"
)

type CurrencyRepo struct {
	db *sql.DB
}

func NewCurrencyRepo(db *sql.DB) *CurrencyRepo {
	return &CurrencyRepo{db: db}
}

func (r *CurrencyRepo) GetByCode(code string) (*Currency, error) {
	var currency Currency
	row := r.db.QueryRow(`SELECT Id, Code, FullName, Sign FROM Currencies WHERE Code = ?`, code)

	if err := row.Scan(&currency.ID, &currency.Code, &currency.Name, &currency.Sign); err != nil {
		return nil, mapError(err, code)
	}
	return &currency, nil
}

func (r *CurrencyRepo) GetAll() ([]*Currency, error) {
	rows, err := r.db.Query(`SELECT Id, Code, FullName, Sign FROM Currencies`)
	if err != nil {
		return nil, mapError(err, "")
	}
	defer rows.Close()

	currencies := make([]*Currency, 0)
	for rows.Next() {
		var currency Currency
		if err := rows.Scan(&currency.ID, &currency.Code, &currency.Name, &currency.Sign); err != nil {
			return nil, mapError(err, "")
		}
		currencies = append(currencies, &currency)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err, "")
	}
	return currencies, nil
}

func (r *CurrencyRepo) CreateCurrency(name, code, sign string) (*Currency, error) {
	result, err := r.db.Exec(
		`INSERT INTO Currencies (Code, FullName, Sign) VALUES (?, ?, ?)`,
		code, name, sign,
	)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return nil, currerrors.NewCurrencyAlreadyExistsError(code)
		}
		return nil, mapError(err, code)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, currerrors.NewInternalError(err.Error())
	}

	row := r.db.QueryRow(`SELECT Id, Code, FullName, Sign FROM Currencies WHERE Id = ?`, id)
	var currency Currency
	if err := row.Scan(&currency.ID, &currency.Code, &currency.Name, &currency.Sign); err != nil {
		return nil, currerrors.NewInternalError(err.Error())
	}
	return &currency, nil
}
