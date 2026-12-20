package repository

import (
	"database/sql"
	"errors"
	"gocurr/curr_errors"
	"strings"
)

type CurrencyRepo struct {
	db *sql.DB
}

func NewCurrencyRepo(db *sql.DB) *CurrencyRepo {
	return &CurrencyRepo{db: db}
}

//TODO ADD CONTEXT

func (repo *CurrencyRepo) GetByCode(code string) (*Currency, error) {
	var currency Currency
	row := repo.db.QueryRow(`SELECT Id, Code, FullName, Sign FROM Currencies WHERE Code = ?`, code)

	err := row.Scan(
		&currency.ID, &currency.Code, &currency.Name, &currency.Sign,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, curr_errors.NewNotFoundError(code)
	}
	if err != nil {
		return nil, curr_errors.NewInternalError(err.Error())
	}

	return &currency, nil
}

func (repo *CurrencyRepo) GetAll() ([]*Currency, error) {
	rows, err := repo.db.Query(`SELECT Id, Code, FullName, Sign FROM Currencies`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var currencies []*Currency
	for rows.Next() {
		var currency Currency
		err := rows.Scan(
			&currency.ID,
			&currency.Code,
			&currency.Name,
			&currency.Sign,
		)
		if err != nil {
			return nil, err
		}
		currencies = append(currencies, &currency)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return currencies, nil
}

func (repo *CurrencyRepo) CreateCurrency(name, code, sign string) (*Currency, error) {
	var currency Currency

	result, err := repo.db.Exec(
		`INSERT INTO Currencies (Code, FullName, Sign) VALUES (?, ?, ?)`,
		code, name, sign,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return nil, curr_errors.NewCurrencyAlreadyExistsError(code)
		}
		return nil, curr_errors.NewInternalError(err.Error())
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, curr_errors.NewInternalError(err.Error())
	}

	row := repo.db.QueryRow(
		`SELECT Id, Code, FullName, Sign FROM Currencies WHERE Id = ?`,
		id,
	)
	err = row.Scan(&currency.ID, &currency.Code, &currency.Name, &currency.Sign)
	if err != nil {
		return nil, curr_errors.NewInternalError(err.Error())
	}

	return &currency, nil
}
