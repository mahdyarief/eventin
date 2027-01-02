package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// Kind is the class of an application error: the HTTP status it answers with.
type Kind int

const (
	KindBadRequest      Kind = http.StatusBadRequest
	KindUnauthorized    Kind = http.StatusUnauthorized
	KindForbidden       Kind = http.StatusForbidden
	KindNotFound        Kind = http.StatusNotFound
	KindConflict        Kind = http.StatusConflict
	KindTooManyRequests Kind = http.StatusTooManyRequests
	KindInternal        Kind = http.StatusInternalServerError
)

// Error is a typed application error. Wrap sentinel errors (ErrNotFound, …)
// with fmt.Errorf("%w: detail", ErrNotFound) and use From to recover the kind.
type Error struct {
	Kind    Kind
	Message string
}

func (e *Error) Error() string { return e.Message }

// Sentinels cover the common cases so services can return them directly.
var (
	ErrUnauthorized    = &Error{Kind: KindUnauthorized, Message: "unauthorized"}
	ErrForbidden       = &Error{Kind: KindForbidden, Message: "forbidden"}
	ErrNotFound        = &Error{Kind: KindNotFound, Message: "resource not found"}
	ErrTooManyRequests = &Error{Kind: KindTooManyRequests, Message: "too many requests"}
	ErrInternal        = &Error{Kind: KindInternal, Message: "internal server error"}

	errUnsupportedText = &Error{Kind: KindBadRequest, Message: "Masukan memuat karakter yang tidak didukung."}
)

// PostgreSQL SQLSTATEs for text it cannot store: a NUL byte or invalid UTF-8
// in a text value, and a \u0000 escape in a jsonb value.
const (
	sqlStateInvalidByteSequence = "22021"
	sqlStateUntranslatableChar  = "22P05"
)

// isUnsupportedText reports whether PostgreSQL refused err's text input. Every
// connection uses UTF-8, so such text can only come from the client.
func isUnsupportedText(err error) bool {
	var pgErr interface{ SQLState() string }
	if !errors.As(err, &pgErr) {
		return false
	}
	state := pgErr.SQLState()
	return state == sqlStateInvalidByteSequence || state == sqlStateUntranslatableChar
}

// New builds a typed error with a custom message.
func New(kind Kind, format string, args ...any) *Error {
	return &Error{Kind: kind, Message: fmt.Sprintf(format, args...)}
}

// Status returns the HTTP status code for the error.
func (e *Error) Status() int { return int(e.Kind) }

// From resolves an arbitrary error into (status, message). A wrapped *Error
// keeps its kind and message, text PostgreSQL cannot store is the client's
// mistake (400), and anything else degrades to 500 with a generic
// message so internals never leak to clients.
func From(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}

	var ae *Error
	if errors.As(err, &ae) {
		return ae.Status(), ae.Message
	}
	if isUnsupportedText(err) {
		return errUnsupportedText.Status(), errUnsupportedText.Message
	}

	return ErrInternal.Status(), ErrInternal.Message
}
