package curr_errors

import "errors"

var ErrNotFound = errors.New("not found")

type NotFoundError struct {
	Code    string
	Message string
}

func (e *NotFoundError) Error() string {
	return e.Message + e.Code
}

func (e *NotFoundError) Unwrap() error {
	return ErrNotFound
}

func NewNotFoundError(code string) *NotFoundError {
	return &NotFoundError{Code: code, Message: " - not found"}
}
