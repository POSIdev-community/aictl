package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/adapter/ai"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	"github.com/POSIdev-community/aictl/internal/core/apperror"
	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	usecase "github.com/POSIdev-community/aictl/internal/core/usecase/update/sources"
	"github.com/POSIdev-community/aictl/pkg/gitignore"
)

type noopUpdateSourcesCLI struct{}

func (noopUpdateSourcesCLI) ShowText(context.Context, string) {}

func TestUpdateSources_BusyBranchCheck(t *testing.T) {
	t.Parallel()

	projectID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	branchID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	otherBranchID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	scanID := uuid.MustParse("44444444-4444-4444-4444-444444444444")
	sourcePath := writeSourcesTree(t)

	t.Run("queued_scan_blocks_upload", func(t *testing.T) {
		t.Parallel()

		srv := NewUpdateSourcesBusyServer(t, UpdateSourcesBusyServerConfig{
			ProjectID:  projectID,
			BranchID:   branchID,
			QueueJSON:  queueItemJSON(projectID, branchID, scanID),
			ActiveJSON: "[]",
		})
		err := runUpdateSources(t, srv.URL, projectID, branchID, sourcePath)
		require.Error(t, err)
		require.True(t, apperror.IsApiErrorCode(err, "SCAN_ALREADY_SCHEDULED"))
		require.Equal(t, 0, srv.UploadCalls)
		require.Equal(t, 1, srv.QueueCalls)
		require.Equal(t, 0, srv.ActiveCalls)
	})

	t.Run("active_scan_blocks_upload", func(t *testing.T) {
		t.Parallel()

		srv := NewUpdateSourcesBusyServer(t, UpdateSourcesBusyServerConfig{
			ProjectID:  projectID,
			BranchID:   branchID,
			QueueJSON:  "[]",
			ActiveJSON: activeScanJSON(projectID, branchID, scanID),
		})
		err := runUpdateSources(t, srv.URL, projectID, branchID, sourcePath)
		require.Error(t, err)
		require.True(t, apperror.IsApiErrorCode(err, "SCAN_ALREADY_SCHEDULED"))
		require.Equal(t, 0, srv.UploadCalls)
		require.Equal(t, 1, srv.QueueCalls)
		require.Equal(t, 1, srv.ActiveCalls)
	})

	t.Run("other_branch_scan_allows_upload", func(t *testing.T) {
		t.Parallel()

		srv := NewUpdateSourcesBusyServer(t, UpdateSourcesBusyServerConfig{
			ProjectID:  projectID,
			BranchID:   branchID,
			QueueJSON:  queueItemJSON(projectID, otherBranchID, scanID),
			ActiveJSON: activeScanJSON(projectID, otherBranchID, scanID),
		})
		require.NoError(t, runUpdateSources(t, srv.URL, projectID, branchID, sourcePath))
		require.Equal(t, 1, srv.UploadCalls)
	})

	t.Run("idle_branch_uploads", func(t *testing.T) {
		t.Parallel()

		srv := NewUpdateSourcesBusyServer(t, UpdateSourcesBusyServerConfig{
			ProjectID:  projectID,
			BranchID:   branchID,
			QueueJSON:  "[]",
			ActiveJSON: "[]",
		})
		require.NoError(t, runUpdateSources(t, srv.URL, projectID, branchID, sourcePath))
		require.Equal(t, 1, srv.UploadCalls)
		require.Equal(t, 1, srv.QueueCalls)
		require.Equal(t, 1, srv.ActiveCalls)
	})

	t.Run("queue_read_error_aborts_upload", func(t *testing.T) {
		t.Parallel()

		srv := NewUpdateSourcesBusyServer(t, UpdateSourcesBusyServerConfig{
			ProjectID:   projectID,
			BranchID:    branchID,
			QueueStatus: 500,
		})
		err := runUpdateSources(t, srv.URL, projectID, branchID, sourcePath)
		require.ErrorContains(t, err, "get scan queue")
		require.Equal(t, 0, srv.UploadCalls)
		require.Equal(t, common.ServerErrorRetryAttempts, srv.QueueCalls)
		require.False(t, apperror.IsApiErrorCode(err, "SCAN_ALREADY_SCHEDULED"))
	})

	t.Run("active_scans_read_error_aborts_upload", func(t *testing.T) {
		t.Parallel()

		srv := NewUpdateSourcesBusyServer(t, UpdateSourcesBusyServerConfig{
			ProjectID:    projectID,
			BranchID:     branchID,
			QueueJSON:    "[]",
			ActiveStatus: 500,
		})
		err := runUpdateSources(t, srv.URL, projectID, branchID, sourcePath)
		require.ErrorContains(t, err, "get active scans")
		require.Equal(t, 0, srv.UploadCalls)
		require.Equal(t, 1, srv.QueueCalls)
		require.Equal(t, common.ServerErrorRetryAttempts, srv.ActiveCalls)
		require.False(t, apperror.IsApiErrorCode(err, "SCAN_ALREADY_SCHEDULED"))
	})
}

func runUpdateSources(t *testing.T, serverURL string, projectID, branchID uuid.UUID, sourcePath string) error {
	t.Helper()

	uri, err := config.NewUri(serverURL)
	require.NoError(t, err)
	cfg := config.NewConfig(uri, "api-token", true, projectID, branchID)

	adapter, err := ai.NewAdapter(cfg)
	require.NoError(t, err)
	require.NoError(t, adapter.InitializeWithRetry(t.Context()))

	uc, err := usecase.NewUseCase(adapter, noopUpdateSourcesCLI{}, cfg)
	require.NoError(t, err)

	return uc.Execute(t.Context(), sourcePath, gitignore.Filters{}, "")
}
