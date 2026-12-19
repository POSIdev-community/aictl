package common

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"sync"
	"time"
)

const (
	RetryMinDelay = time.Second

	ServerErrorRetryAttempts = 10
	ServerErrorRetryDelay    = 3 * time.Second

	EmptyScanResultRetryInterval = 3 * time.Second
	EmptyScanResultRetryTimeout  = 60 * time.Second
)

var (
	serverErrorRetryWaitMu sync.RWMutex
	serverErrorRetryWait   = ServerErrorRetryDelay
)

// SetServerErrorRetryWait overrides the HTTP 500 retry delay. Tests use it to avoid multi-second sleeps.
func SetServerErrorRetryWait(d time.Duration) {
	serverErrorRetryWaitMu.Lock()
	serverErrorRetryWait = d
	serverErrorRetryWaitMu.Unlock()
}

func currentServerErrorRetryWait() time.Duration {
	serverErrorRetryWaitMu.RLock()
	defer serverErrorRetryWaitMu.RUnlock()

	return serverErrorRetryWait
}

// waitRetry sleeps for d with ±20% jitter, or until ctx is cancelled.
func waitRetry(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		d = RetryMinDelay
	}

	jitter := time.Duration(float64(d) * (0.8 + 0.4*rand.Float64()))
	timer := time.NewTimer(jitter)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// retryUntilTimeout calls op until it succeeds, retryable(err) is false, timeout elapses, or ctx is cancelled.
// Waits use a fixed interval with jitter.
func retryUntilTimeout[T any](
	ctx context.Context,
	interval, timeout time.Duration,
	retryable func(error) bool,
	op func(context.Context) (T, error),
) (T, error) {
	var zero T
	started := time.Now()

	for {
		if err := ctx.Err(); err != nil {
			return zero, err
		}

		value, err := op(ctx)
		if err == nil {
			return value, nil
		}
		if retryable == nil || !retryable(err) {
			return zero, err
		}
		if time.Since(started) >= timeout {
			return zero, err
		}
		if waitErr := waitRetry(ctx, interval); waitErr != nil {
			return zero, waitErr
		}
	}
}

type retryHandler func(context.Context, *http.Request) error

func NewRetryRoundTripper(rt http.RoundTripper, onCode int, method retryHandler) *RetryRoundTripper {
	return &RetryRoundTripper{rt: rt, onCode: onCode, method: method}
}

type RetryRoundTripper struct {
	rt     http.RoundTripper
	onCode int
	method retryHandler
}

func (rrt *RetryRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if rrt.rt == nil {
		rrt.rt = http.DefaultTransport
	}

	bodyBytes, err := bufferRequestBody(req)
	if err != nil {
		return nil, err
	}

	resp, err := rrt.rt.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != rrt.onCode {
		return resp, nil
	}

	_ = resp.Body.Close()

	clonedReq := cloneRequest(req, bodyBytes)
	if rrt.method != nil {
		if err := rrt.method(req.Context(), clonedReq); err != nil {
			return nil, fmt.Errorf("call retry handler: %w", err)
		}
	}

	return rrt.rt.RoundTrip(clonedReq)
}

// NewServerErrorRetryRoundTripper retries HTTP 500 up to ServerErrorRetryAttempts times.
// Other statuses, including 502/503/504, are returned immediately.
func NewServerErrorRetryRoundTripper(rt http.RoundTripper) *ServerErrorRetryRoundTripper {
	return &ServerErrorRetryRoundTripper{
		rt:       rt,
		attempts: ServerErrorRetryAttempts,
		delay:    currentServerErrorRetryWait(),
	}
}

type ServerErrorRetryRoundTripper struct {
	rt       http.RoundTripper
	attempts int
	delay    time.Duration
}

func (rrt *ServerErrorRetryRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if rrt.rt == nil {
		rrt.rt = http.DefaultTransport
	}

	attempts := rrt.attempts
	if attempts <= 0 {
		attempts = ServerErrorRetryAttempts
	}

	bodyBytes, err := bufferRequestBody(req)
	if err != nil {
		return nil, err
	}

	var resp *http.Response
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := req.Context().Err(); err != nil {
			return nil, err
		}

		resp, err = rrt.rt.RoundTrip(cloneRequest(req, bodyBytes))
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusInternalServerError {
			return resp, nil
		}
		if attempt == attempts {
			return resp, nil
		}

		_ = resp.Body.Close()
		if waitErr := waitRetry(req.Context(), rrt.delay); waitErr != nil {
			return nil, waitErr
		}
	}

	return resp, nil
}

func bufferRequestBody(req *http.Request) ([]byte, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return nil, nil
	}

	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, fmt.Errorf("read request body: %w", err)
	}
	req.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	return bodyBytes, nil
}

func cloneRequest(req *http.Request, bodyBytes []byte) *http.Request {
	clonedReq := req.Clone(req.Context())
	if bodyBytes != nil {
		clonedReq.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	} else {
		clonedReq.Body = nil
	}

	return clonedReq
}
