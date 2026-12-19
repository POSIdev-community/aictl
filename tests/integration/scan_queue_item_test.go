package integration

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_0"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_1"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_3"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_4"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_5"
	"github.com/POSIdev-community/aictl/internal/core/apperror"
	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/queue"
)

type scanQueueClient interface {
	Initialize(ctx context.Context, cfg *config.Config) error
	GetScanItem(ctx context.Context, id uuid.UUID) (queue.Item, error)
}

func TestGetScanItem_V60(t *testing.T) {
	t.Parallel()
	runGetScanItemTests(t, func(base *common.BaseClient) scanQueueClient {
		return v6_0.NewAiClient(base)
	})
}

func TestGetScanItem_V61(t *testing.T) {
	t.Parallel()
	runGetScanItemTests(t, func(base *common.BaseClient) scanQueueClient {
		return v6_1.NewAiClient(base)
	})
}

func TestGetScanItem_V63(t *testing.T) {
	t.Parallel()
	runGetScanItemTests(t, func(base *common.BaseClient) scanQueueClient {
		return v6_3.NewAiClient(base)
	})
}

func TestGetScanItem_V64(t *testing.T) {
	t.Parallel()
	runGetScanItemTests(t, func(base *common.BaseClient) scanQueueClient {
		return v6_4.NewAiClient(base)
	})
}

func TestGetScanItem_V65(t *testing.T) {
	t.Parallel()
	runGetScanItemTests(t, func(base *common.BaseClient) scanQueueClient {
		return v6_5.NewAiClient(base)
	})
}

func runGetScanItemTests(t *testing.T, newClient func(base *common.BaseClient) scanQueueClient) {
	t.Helper()

	itemID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	scanID := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")

	t.Run("empty_scan_result_then_ok", func(t *testing.T) {
		t.Parallel()

		srv := NewScanQueueServer(t, itemID, []ScanQueueItemStep{
			emptyScanResult(),
			queueItemOK(itemID, scanID),
		})
		client := newClient(common.NewBaseClient())
		require.NoError(t, client.Initialize(t.Context(), mustConfig(t, srv.URL, "api-token-for-tests")))

		got, err := client.GetScanItem(t.Context(), itemID)
		require.NoError(t, err)
		require.Equal(t, scanID, got.ScanId)
		require.Equal(t, 2, got.Place)
		require.Equal(t, 1, srv.ListCalls)
		require.Equal(t, 2, srv.ItemCalls)
	})

	t.Run("empty_scan_result_respects_cancel", func(t *testing.T) {
		t.Parallel()

		srv := NewScanQueueServer(t, itemID, []ScanQueueItemStep{
			emptyScanResult(),
			emptyScanResult(),
			emptyScanResult(),
		})
		client := newClient(common.NewBaseClient())
		require.NoError(t, client.Initialize(t.Context(), mustConfig(t, srv.URL, "api-token-for-tests")))

		ctx, cancel := context.WithCancel(t.Context())
		go func() {
			time.Sleep(50 * time.Millisecond)
			cancel()
		}()

		_, err := client.GetScanItem(ctx, itemID)
		require.ErrorIs(t, err, context.Canceled)
		require.GreaterOrEqual(t, srv.ItemCalls, 1)
	})

	t.Run("queue_item_not_found_returns_scan_id", func(t *testing.T) {
		t.Parallel()

		srv := NewScanQueueServer(t, itemID, []ScanQueueItemStep{
			queueItemNotFound(),
		})
		client := newClient(common.NewBaseClient())
		require.NoError(t, client.Initialize(t.Context(), mustConfig(t, srv.URL, "api-token-for-tests")))

		got, err := client.GetScanItem(t.Context(), itemID)
		require.NoError(t, err)
		require.Equal(t, itemID, got.ScanId)
		require.Equal(t, 1, srv.ItemCalls)
	})

	t.Run("queue_item_already_assigned_returns_scan_id", func(t *testing.T) {
		t.Parallel()

		srv := NewScanQueueServer(t, itemID, []ScanQueueItemStep{
			queueItemAlreadyAssigned(),
		})
		client := newClient(common.NewBaseClient())
		require.NoError(t, client.Initialize(t.Context(), mustConfig(t, srv.URL, "api-token-for-tests")))

		got, err := client.GetScanItem(t.Context(), itemID)
		require.NoError(t, err)
		require.Equal(t, itemID, got.ScanId)
		require.Equal(t, 1, srv.ItemCalls)
	})

	t.Run("other_api_error_is_not_retried", func(t *testing.T) {
		t.Parallel()

		srv := NewScanQueueServer(t, itemID, []ScanQueueItemStep{
			{Status: 400, ErrorCode: "USER_NOT_FOUND"},
			queueItemOK(itemID, scanID),
		})
		client := newClient(common.NewBaseClient())
		require.NoError(t, client.Initialize(t.Context(), mustConfig(t, srv.URL, "api-token-for-tests")))

		_, err := client.GetScanItem(t.Context(), itemID)
		require.Error(t, err)
		require.True(t, apperror.IsApiErrorCode(err, "USER_NOT_FOUND"))
		require.Equal(t, 1, srv.ItemCalls)
	})
}
