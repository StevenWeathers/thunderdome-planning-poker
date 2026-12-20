package authapi

import (
	"errors"

	"github.com/StevenWeathers/thunderdome-planning-poker/thunderdome"
)

// errorCodeOf is the code of the first sign in refusal the error is, for telling the client which
func errorCodeOf(err error) string {
	for _, sentinel := range []error{thunderdome.ErrEmailNotVerified, thunderdome.ErrSSORequired} {
		if errors.Is(err, sentinel) {
			return sentinel.Error()
		}
	}

	return err.Error()
}
