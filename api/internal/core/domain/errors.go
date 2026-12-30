// Package domain holds the entities and rules of SlipLedger. It imports only
// the standard library.
package domain

import (
	"errors"
	"fmt"
)

// Domain errors. Use Errorf to add a message for people.
var (
	// ErrNotFound means the entity does not exist, or is not the caller's.
	ErrNotFound = errors.New("not found")
	// ErrInvalid means the input breaks a rule.
	ErrInvalid = errors.New("invalid input")
	// ErrConflict means the entity's state does not allow the change.
	ErrConflict = errors.New("conflict")
	// ErrUnauthorized means the login or session is not good.
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden means the caller may not do this.
	ErrForbidden = errors.New("forbidden")
	// ErrLimited means a daily or rate limit is used up.
	ErrLimited = errors.New("limit reached")
	// ErrUnavailable means another system did not answer; retrying may work.
	ErrUnavailable = errors.New("unavailable")
)

// Error is a domain error with a message for people. The message is written
// in Indonesian and translated when it is shown.
type Error struct {
	Kind   error // one of the errors above
	Format string
	Args   []any
}

// Errorf returns an Error. format must be in the catalog of lang.go.
func Errorf(kind error, format string, args ...any) error {
	return &Error{Kind: kind, Format: format, Args: args}
}

// Error is for logs.
func (e *Error) Error() string { return e.Kind.Error() + ": " + fmt.Sprintf(e.Format, e.Args...) }

// Unwrap returns the kind.
func (e *Error) Unwrap() error { return e.Kind }

// In returns the message in a language. Arguments that are in the catalog,
// like "buku", are translated too.
func (e *Error) In(l Lang) string {
	args := make([]any, len(e.Args))
	for i, a := range e.Args {
		if s, ok := a.(string); ok && catalog[s] != "" {
			a = l.T(s)
		}
		args[i] = a
	}
	return l.T(e.Format, args...)
}
