package integration

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/adapter/ai"
)

func TestAdapterInitialize_SignsOutUnmatchedClients(t *testing.T) {
	t.Parallel()

	const apiToken = "api-token-for-tests"

	srv := NewInitServer(t, InitServerConfig{
		APIToken: apiToken,
		Version:  "6.1.0",
		Signin:   []Step{OKSignin("access-1", "refresh-1")},
		License:  []LicenseStep{LicenseOK()},
	})

	adapter, err := ai.NewAdapter(mustConfig(t, srv.URL, apiToken))
	require.NoError(t, err)
	require.NoError(t, adapter.Initialize(t.Context()))

	// v6_5 reads version 6.1, then Reset without Signout: AIE < 6.3 signout would
	// invalidate the v6_1 session that is opened next.
	require.Equal(t, 2, srv.SigninCalls)
	require.Equal(t, 0, srv.SignoutCalls)

	require.NoError(t, adapter.Signout(t.Context()))
	require.Equal(t, 1, srv.SignoutCalls)
}

func TestAdapterInitialize_SignsOutUnmatchedSessionScopedClient(t *testing.T) {
	t.Parallel()

	const apiToken = "api-token-for-tests"

	srv := NewInitServer(t, InitServerConfig{
		APIToken: apiToken,
		Version:  "6.4.0",
		Signin:   []Step{OKSignin("access-1", "refresh-1")},
		License:  []LicenseStep{LicenseOK()},
	})

	adapter, err := ai.NewAdapter(mustConfig(t, srv.URL, apiToken))
	require.NoError(t, err)
	require.NoError(t, adapter.Initialize(t.Context()))

	// v6_5 reads version 6.4, then signs out and Reset before v6_4 re-auth.
	require.Equal(t, 2, srv.SigninCalls)
	require.Equal(t, 1, srv.SignoutCalls)

	require.NoError(t, adapter.Signout(t.Context()))
	require.Equal(t, 2, srv.SignoutCalls)
}

func TestAdapterInitialize_MatchedClientKeepsSession(t *testing.T) {
	t.Parallel()

	const apiToken = "api-token-for-tests"

	srv := NewInitServer(t, InitServerConfig{
		APIToken: apiToken,
		Version:  "6.5.0",
		Signin:   []Step{OKSignin("access-1", "refresh-1")},
		License:  []LicenseStep{LicenseOK()},
	})

	adapter, err := ai.NewAdapter(mustConfig(t, srv.URL, apiToken))
	require.NoError(t, err)
	require.NoError(t, adapter.Initialize(t.Context()))
	require.Equal(t, 1, srv.SigninCalls)
	require.Equal(t, 0, srv.SignoutCalls)

	require.NoError(t, adapter.Signout(t.Context()))
	require.Equal(t, 1, srv.SignoutCalls)
}

func TestAdapterInitialize_UnsupportedVersionSignsOutProbe(t *testing.T) {
	t.Parallel()

	const apiToken = "api-token-for-tests"

	srv := NewInitServer(t, InitServerConfig{
		APIToken: apiToken,
		Version:  "7.0.0",
		Signin:   []Step{OKSignin("access-1", "refresh-1")},
		License:  []LicenseStep{LicenseOK()},
	})

	adapter, err := ai.NewAdapter(mustConfig(t, srv.URL, apiToken))
	require.NoError(t, err)

	err = adapter.Initialize(t.Context())
	require.ErrorContains(t, err, "unsupported server version")
	require.Equal(t, 1, srv.SigninCalls)
	require.Equal(t, 1, srv.SignoutCalls)
	require.Equal(t, 0, srv.LicenseCalls)
}
