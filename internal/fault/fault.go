// Package fault carries errors meant for the user. A message never contains a value.
package fault

import (
	"errors"
	"time"
)

// Error is an expected failure, with a stable code and a French message.
type Error struct {
	Code       string        `json:"code"`
	Message    string        `json:"message"`
	RetryAfter time.Duration `json:"-"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// New returns an expected failure.
func New(code, message string) *Error { return &Error{Code: code, Message: message} }

// Is reports whether err carries the given code.
func Is(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}

// Codes shared between packages.
const (
	Invalid      = "invalid"
	NotFound     = "not_found"
	Conflict     = "conflict"
	Unauthorized = "unauthorized"
	WrongCode    = "wrong_code"
	WrongPass    = "wrong_password"
	Blocked      = "blocked"
	Confirm      = "confirm" // the second factor is needed again
	Forbidden    = "forbidden"
)
