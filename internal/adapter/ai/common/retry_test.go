package common

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetryRoundTripper_RoundTrip(t *testing.T) {
	t.Parallel()

	t.Run("should retry on error", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(
			func() http.Handler {
				var queryCount uint8

				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if queryCount == 0 {
						queryCount++
						w.WriteHeader(http.StatusUnauthorized)

						return
					}

					w.WriteHeader(http.StatusOK)
				})
			}(),
		)
		t.Cleanup(srv.Close)

		retryCh := make(chan struct{})

		rtt := NewRetryRoundTripper(&http.Transport{}, http.StatusUnauthorized, func(ctx context.Context, req *http.Request) error {
			close(retryCh)

			return nil
		})

		res, err := rtt.RoundTrip(httptest.NewRequest(http.MethodGet, srv.URL, nil))
		require.NoError(t, err)

		select {
		case <-retryCh:
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for retry")
		}

		assert.Equal(t, http.StatusOK, res.StatusCode)
	})

	t.Run("should retry with error", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
			}),
		)
		t.Cleanup(srv.Close)

		retryCh := make(chan struct{})

		rtt := NewRetryRoundTripper(&http.Transport{}, http.StatusUnauthorized, func(ctx context.Context, req *http.Request) error {
			close(retryCh)

			return http.ErrHandlerTimeout
		})

		res, err := rtt.RoundTrip(httptest.NewRequest(http.MethodGet, srv.URL, nil))
		require.Error(t, err)
		assert.ErrorIs(t, err, http.ErrHandlerTimeout)
		assert.Nil(t, res)

		select {
		case <-retryCh:
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for retry")
		}
	})

	t.Run("should not retry on success", func(t *testing.T) {
		t.Parallel()

		srv := httptest.NewServer(
			http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}),
		)
		t.Cleanup(srv.Close)

		retryCh := make(chan struct{})

		rtt := NewRetryRoundTripper(&http.Transport{}, http.StatusUnauthorized, func(ctx context.Context, req *http.Request) error {
			close(retryCh)

			return nil
		})

		res, err := rtt.RoundTrip(httptest.NewRequest(http.MethodGet, srv.URL, nil))
		require.NoError(t, err)

		select {
		case <-retryCh:
			t.Fatal("retry called, but shouldn't ")
		case <-time.After(time.Second):
		}

		assert.Equal(t, http.StatusOK, res.StatusCode)
	})
}

func TestDoJWTRefresh_WaitsForInFlightRefresh(t *testing.T) {
	t.Parallel()

	base := NewBaseClient()

	var calls atomic.Int32
	var wg sync.WaitGroup
	const n = 16

	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			err := base.DoJWTRefresh(func() error {
				calls.Add(1)
				time.Sleep(50 * time.Millisecond)

				return nil
			})
			assert.NoError(t, err)
		}()
	}
	wg.Wait()

	assert.Equal(t, int32(1), calls.Load())
}

func TestWaitRetry_RespectsCancel(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := waitRetry(ctx, time.Second)
	require.ErrorIs(t, err, context.Canceled)
}

func TestServerErrorRetryRoundTripper_Retries500ThenOK(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	rtt := NewServerErrorRetryRoundTripper(http.DefaultTransport)
	rtt.delay = time.Millisecond

	res, err := rtt.RoundTrip(httptest.NewRequest(http.MethodGet, srv.URL, nil))
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, int32(2), calls.Load())
}

func TestServerErrorRetryRoundTripper_DoesNotRetry503(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)

	rtt := NewServerErrorRetryRoundTripper(http.DefaultTransport)
	rtt.delay = time.Millisecond

	res, err := rtt.RoundTrip(httptest.NewRequest(http.MethodGet, srv.URL, nil))
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	assert.Equal(t, http.StatusServiceUnavailable, res.StatusCode)
	assert.Equal(t, int32(1), calls.Load())
}

func TestServerErrorRetryRoundTripper_StopsAfterMaxAttempts(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	rtt := NewServerErrorRetryRoundTripper(http.DefaultTransport)
	rtt.delay = time.Millisecond

	res, err := rtt.RoundTrip(httptest.NewRequest(http.MethodGet, srv.URL, nil))
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	assert.Equal(t, http.StatusInternalServerError, res.StatusCode)
	assert.Equal(t, int32(ServerErrorRetryAttempts), calls.Load())
}

func TestServerErrorRetryRoundTripper_RespectsCancel(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()

	rtt := NewServerErrorRetryRoundTripper(http.DefaultTransport)
	rtt.delay = time.Second

	req := httptest.NewRequest(http.MethodGet, srv.URL, nil).WithContext(ctx)
	_, err := rtt.RoundTrip(req)
	require.ErrorIs(t, err, context.Canceled)
}

func TestServerErrorRetryRoundTripper_ReplaysBody(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	var bodies []string
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(body))
		mu.Unlock()
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	rtt := NewServerErrorRetryRoundTripper(http.DefaultTransport)
	rtt.delay = time.Millisecond

	req := httptest.NewRequest(http.MethodPost, srv.URL, strings.NewReader("payload"))
	res, err := rtt.RoundTrip(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	assert.Equal(t, http.StatusOK, res.StatusCode)
	require.Equal(t, []string{"payload", "payload"}, bodies)
}

func TestRetryUntilTimeout_RetriesThenSucceeds(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	got, err := retryUntilTimeout(t.Context(), 5*time.Millisecond, time.Second, func(error) bool { return true }, func(context.Context) (string, error) {
		if calls.Add(1) == 1 {
			return "", errors.New("not ready")
		}

		return "ok", nil
	})
	require.NoError(t, err)
	require.Equal(t, "ok", got)
	require.Equal(t, int32(2), calls.Load())
}

func TestRetryUntilTimeout_StopsAfterTimeout(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	_, err := retryUntilTimeout(t.Context(), 5*time.Millisecond, 20*time.Millisecond, func(error) bool { return true }, func(context.Context) (string, error) {
		calls.Add(1)

		return "", errors.New("not ready")
	})
	require.EqualError(t, err, "not ready")
	require.GreaterOrEqual(t, calls.Load(), int32(1))
}

func TestRetryUntilTimeout_RespectsCancel(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := retryUntilTimeout(ctx, time.Second, time.Minute, func(error) bool { return true }, func(context.Context) (string, error) {
		return "", errors.New("not ready")
	})
	require.ErrorIs(t, err, context.Canceled)
}
