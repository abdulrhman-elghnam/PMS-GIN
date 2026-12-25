package exception

import (
	"net/http"

	"app/source/language"
)

type Error struct {
	Status  int
	Code    string
	Message language.Message
	Fields  map[string]string
}

func (e *Error) Error() string { return e.Message.In(language.English) }

func BadRequest(message language.Message) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "bad_request", Message: message}
}

func Unauthenticated(message language.Message) *Error {
	return &Error{Status: http.StatusUnauthorized, Code: "unauthenticated", Message: message}
}

func Forbidden(message language.Message) *Error {
	return &Error{Status: http.StatusForbidden, Code: "forbidden", Message: message}
}

func NotFound(message language.Message) *Error {
	return &Error{Status: http.StatusNotFound, Code: "not_found", Message: message}
}

func Conflict(message language.Message) *Error {
	return &Error{Status: http.StatusConflict, Code: "conflict", Message: message}
}

func TooManyRequests(message language.Message) *Error {
	return &Error{Status: http.StatusTooManyRequests, Code: "too_many_requests", Message: message}
}

func Unavailable(message language.Message) *Error {
	return &Error{Status: http.StatusServiceUnavailable, Code: "unavailable", Message: message}
}
