// Package apierr turns domain errors into go-corekit errs errors, which the
// HTTP layer turns into status codes and safe messages.
package apierr

import (
	"errors"

	"github.com/AndreeJait/go-corekit/errs"

	"github.com/AndreeJait/open-bot-transaction/api/internal/core/domain"
)

// From returns err with the errs kind of its domain error. Other errors are
// returned as they are and become 500 Internal, with no details shown.
func From(err error, l domain.Lang) error {
	if err == nil {
		return nil
	}
	for _, m := range []struct {
		target error
		kind   errs.Kind
	}{
		{domain.ErrNotFound, errs.NotFound},
		{domain.ErrInvalid, errs.Invalid},
		{domain.ErrConflict, errs.Conflict},
		{domain.ErrUnauthorized, errs.Unauthorized},
		{domain.ErrForbidden, errs.Forbidden},
		{domain.ErrLimited, errs.RateLimited},
		{domain.ErrUnavailable, errs.Unavailable},
	} {
		if errors.Is(err, m.target) {
			return errs.Wrap(err, m.kind, message(err, m.target, l))
		}
	}
	return err
}

// message is what a person gets to read, in their language.
func message(err, target error, l domain.Lang) string {
	if e, ok := errors.AsType[*domain.Error](err); ok {
		return e.In(l)
	}
	return target.Error()
}
