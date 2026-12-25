package repository

import (
	"database/sql"
	"errors"

	"gocurr/currerrors"
)

func mapError(err error, code string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return currerrors.NewNotFoundError(code)
	}
	return currerrors.NewInternalError(err.Error())
}
