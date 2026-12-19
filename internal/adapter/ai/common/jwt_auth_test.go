package common

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/core/apperror"
)

func TestRefreshOrReauth_RefreshOK(t *testing.T) {
	t.Parallel()

	var reauthCalls atomic.Int32
	err := RefreshOrReauth(t.Context(), func(context.Context) error {
		return nil
	}, func(context.Context) error {
		reauthCalls.Add(1)

		return nil
	})
	require.NoError(t, err)
	require.Equal(t, int32(0), reauthCalls.Load())
}

func TestRefreshOrReauth_RefreshNonAuthPropagates(t *testing.T) {
	t.Parallel()

	want := errors.New("network down")
	var reauthCalls atomic.Int32
	err := RefreshOrReauth(t.Context(), func(context.Context) error {
		return want
	}, func(context.Context) error {
		reauthCalls.Add(1)

		return nil
	})
	require.ErrorIs(t, err, want)
	require.Equal(t, int32(0), reauthCalls.Load())
}

func TestRefreshOrReauth_RefreshAuthThenReauthOK(t *testing.T) {
	t.Parallel()

	var reauthCalls atomic.Int32
	err := RefreshOrReauth(t.Context(), func(context.Context) error {
		return apperror.NewAuthenticationError()
	}, func(context.Context) error {
		reauthCalls.Add(1)

		return nil
	})
	require.NoError(t, err)
	require.Equal(t, int32(1), reauthCalls.Load())
}

func TestRefreshOrReauth_Reauth401FailFast(t *testing.T) {
	t.Parallel()

	var reauthCalls atomic.Int32
	err := RefreshOrReauth(t.Context(), func(context.Context) error {
		return apperror.NewAuthenticationError()
	}, func(context.Context) error {
		reauthCalls.Add(1)

		return apperror.NewAuthenticationError()
	})
	require.Error(t, err)

	var authErr *apperror.AuthenticationError
	require.ErrorAs(t, err, &authErr)
	require.Equal(t, int32(1), reauthCalls.Load())
}

func TestRefreshOrReauth_Reauth500FailFast(t *testing.T) {
	t.Parallel()

	var reauthCalls atomic.Int32
	err := RefreshOrReauth(t.Context(), func(context.Context) error {
		return apperror.NewAuthenticationError()
	}, func(context.Context) error {
		reauthCalls.Add(1)

		return apperror.NewServerError(500, "boom")
	})
	require.Error(t, err)

	var serverErr *apperror.ServerResponseError
	require.ErrorAs(t, err, &serverErr)
	require.Equal(t, int32(1), reauthCalls.Load())
}

func TestRefreshOrReauth_Reauth503FailFast(t *testing.T) {
	t.Parallel()

	var reauthCalls atomic.Int32
	err := RefreshOrReauth(t.Context(), func(context.Context) error {
		return apperror.NewAuthenticationError()
	}, func(context.Context) error {
		reauthCalls.Add(1)

		return apperror.NewServerError(503, "unavailable")
	})
	require.Error(t, err)

	var serverErr *apperror.ServerResponseError
	require.ErrorAs(t, err, &serverErr)
	require.Equal(t, int32(1), reauthCalls.Load())
}
