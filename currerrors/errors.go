package currerrors

import "errors"

type Kind int

const (
	KindInternal Kind = iota
	KindInvalid
	KindNotFound
	KindConflict
)

type Error struct {
	Kind Kind
	Msg  string
	err  error
}

func (e *Error) Error() string {
	switch {
	case e.Msg != "" && e.err != nil:
		return e.Msg + ": " + e.err.Error()
	case e.Msg != "":
		return e.Msg
	case e.err != nil:
		return e.err.Error()
	default:
		return "unknown error"
	}
}

func (e *Error) Unwrap() error { return e.err }

func Invalid(detail string) *Error { return &Error{Kind: KindInvalid, Msg: detail} }

func NotFound(detail string) *Error { return &Error{Kind: KindNotFound, Msg: detail} }

func Conflict(detail string) *Error { return &Error{Kind: KindConflict, Msg: detail} }

func Internal(err error) *Error {
	return &Error{Kind: KindInternal, Msg: "internal error", err: err}
}

func IsKind(err error, kind Kind) bool {
	var e *Error
	return errors.As(err, &e) && e.Kind == kind
}
