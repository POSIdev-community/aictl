package common

import (
	"context"
	"errors"

	"github.com/POSIdev-community/aictl/internal/core/apperror"
)

// RefreshOrReauth tries refresh first. On AuthenticationError it falls back to reauth
// (sign-in with API token). HTTP 500 responses are retried by the client transport.
func RefreshOrReauth(ctx context.Context, refresh, reauth func(context.Context) error) error {
	if err := refresh(ctx); err == nil {
		return nil
	} else if !isAuthenticationError(err) {
		return err
	}

	return reauth(ctx)
}

func isAuthenticationError(err error) bool {
	var authErr *apperror.AuthenticationError

	return errors.As(err, &authErr)
}
