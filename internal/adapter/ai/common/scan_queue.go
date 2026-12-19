package common

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/POSIdev-community/aictl/internal/core/apperror"
	"github.com/POSIdev-community/aictl/internal/core/domain/queue"
)

const (
	apiErrorEmptyScanResult          = "EMPTY_SCAN_RESULT"
	apiErrorQueueItemNotFound        = "QUEUE_ITEM_NOT_FOUND"
	apiErrorQueueItemAlreadyAssigned = "QUEUE_ITEM_ALREADY_ASSIGNED_TO_AGENT"
)

// ScanQueueItemFetch loads one scan queue item by id.
// Transport errors should be returned unwrapped; the helper adds adapter context.
type ScanQueueItemFetch func(context.Context) (queue.Item, error)

// GetScanQueueItemByID fetches a queue item and retries EMPTY_SCAN_RESULT
// every ~3s until the result is ready, ctx is cancelled, or 60s elapse.
func GetScanQueueItemByID(ctx context.Context, id uuid.UUID, fetch ScanQueueItemFetch) (queue.Item, error) {
	item, err := retryUntilTimeout(ctx, EmptyScanResultRetryInterval, EmptyScanResultRetryTimeout, isEmptyScanResultError, func(ctx context.Context) (queue.Item, error) {
		item, fetchErr := fetch(ctx)
		if fetchErr == nil {
			return item, nil
		}
		if apperror.IsApiErrorCode(fetchErr, apiErrorQueueItemNotFound) ||
			apperror.IsApiErrorCode(fetchErr, apiErrorQueueItemAlreadyAssigned) {
			return queue.Item{ScanId: id}, nil
		}
		if isEmptyScanResultError(fetchErr) {
			return queue.Item{}, fetchErr
		}

		return queue.Item{}, wrapScanQueueItemError(fetchErr)
	})
	if err != nil && isEmptyScanResultError(err) {
		return queue.Item{}, fmt.Errorf("ai adapter get scan queue item: %w", err)
	}

	return item, err
}

func isEmptyScanResultError(err error) bool {
	return apperror.IsApiErrorCode(err, apiErrorEmptyScanResult)
}

func wrapScanQueueItemError(err error) error {
	if isScanQueueResponseError(err) {
		return fmt.Errorf("ai adapter get scan queue item: %w", err)
	}

	return fmt.Errorf("ai adapter get scan queue item request: %w", err)
}

func isScanQueueResponseError(err error) bool {
	var apiErr *apperror.BadRequestApiErrorModelError
	if errors.As(err, &apiErr) {
		return true
	}

	var empty *apperror.EmptyResponseError
	if errors.As(err, &empty) {
		return true
	}

	var serverErr *apperror.ServerResponseError
	if errors.As(err, &serverErr) {
		return true
	}

	var authErr *apperror.AuthenticationError
	if errors.As(err, &authErr) {
		return true
	}

	var authzErr *apperror.AuthorizationError
	if errors.As(err, &authzErr) {
		return true
	}

	var notFound *apperror.NotFoundError
	if errors.As(err, &notFound) {
		return true
	}

	var badReq *apperror.BadRequestError
	if errors.As(err, &badReq) {
		return true
	}

	var unknownAPI *apperror.UnknownApiErrorModelError
	if errors.As(err, &unknownAPI) {
		return true
	}

	var unknown *apperror.UnknownResponseError

	return errors.As(err, &unknown)
}
