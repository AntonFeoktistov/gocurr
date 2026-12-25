package currerrors

type NotValidError struct {
	Code    string
	Message string
}

func (e *NotValidError) Error() string {
	return e.Message + e.Code
}

func NewNotValidError(code string) *NotValidError {
	return &NotValidError{Code: code, Message: " - not valid data"}
}
