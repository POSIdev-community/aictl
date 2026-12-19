package common

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/core/apperror"
	"github.com/POSIdev-community/aictl/internal/core/domain/queue"
)

func TestGetScanQueueItemByID_NotFoundReturnsScanID(t *testing.T) {
	t.Parallel()

	id := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	got, err := GetScanQueueItemByID(t.Context(), id, func(context.Context) (queue.Item, error) {
		return queue.Item{}, apperror.NewBadRequestApiErrorModelError(apiErrorQueueItemNotFound, nil)
	})
	require.NoError(t, err)
	require.Equal(t, id, got.ScanId)
}

func TestGetScanQueueItemByID_AlreadyAssignedReturnsScanID(t *testing.T) {
	t.Parallel()

	id := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	got, err := GetScanQueueItemByID(t.Context(), id, func(context.Context) (queue.Item, error) {
		return queue.Item{}, apperror.NewBadRequestApiErrorModelError(apiErrorQueueItemAlreadyAssigned, nil)
	})
	require.NoError(t, err)
	require.Equal(t, id, got.ScanId)
}

func TestGetScanQueueItemByID_OtherAPIErrorIsNotRetried(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	_, err := GetScanQueueItemByID(t.Context(), uuid.New(), func(context.Context) (queue.Item, error) {
		calls.Add(1)

		return queue.Item{}, apperror.NewBadRequestApiErrorModelError("USER_NOT_FOUND", nil)
	})
	require.Error(t, err)
	require.True(t, apperror.IsApiErrorCode(err, "USER_NOT_FOUND"))
	require.Equal(t, int32(1), calls.Load())
}

func TestGetScanQueueItemByID_TransportErrorIsNotRetried(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	want := errors.New("dial failed")
	_, err := GetScanQueueItemByID(t.Context(), uuid.New(), func(context.Context) (queue.Item, error) {
		calls.Add(1)

		return queue.Item{}, want
	})
	require.ErrorIs(t, err, want)
	require.Equal(t, int32(1), calls.Load())
}

func TestGetScanQueueItemByID_EmptyScanResultRespectsCancel(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	var calls atomic.Int32
	_, err := GetScanQueueItemByID(ctx, uuid.New(), func(context.Context) (queue.Item, error) {
		if calls.Add(1) == 1 {
			cancel()
		}

		return queue.Item{}, apperror.NewBadRequestApiErrorModelError(apiErrorEmptyScanResult, nil)
	})
	require.ErrorIs(t, err, context.Canceled)
	require.GreaterOrEqual(t, calls.Load(), int32(1))
}
