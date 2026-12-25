package currerrors

type InternalError struct {
	Code    string
	Message string
}

func (e *InternalError) Error() string {
	return e.Message + e.Code
}

func NewInternalError(code string) *InternalError {
	return &InternalError{Code: code, Message: " - Internal Error"}
}
