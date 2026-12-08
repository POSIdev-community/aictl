package sources_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/core/apperror"
	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/project"
	domainqueue "github.com/POSIdev-community/aictl/internal/core/domain/queue"
	usecase "github.com/POSIdev-community/aictl/internal/core/usecase/update/sources"
	"github.com/POSIdev-community/aictl/pkg/gitignore"
)

func TestUseCase_Execute_BusyBranch(t *testing.T) {
	t.Parallel()

	projectID := uuid.New()
	branchID := uuid.New()
	otherBranchID := uuid.New()
	sourcePath := "./src"
	filters := gitignore.Filters{}
	proj := project.NewProject(projectID, "demo")

	busyEntry := domainqueue.Entry{
		ProjectId: projectID,
		BranchId:  branchID,
		ScanId:    uuid.New(),
		Stage:     "Queued",
	}
	otherBranchEntry := domainqueue.Entry{
		ProjectId: projectID,
		BranchId:  otherBranchID,
		ScanId:    uuid.New(),
		Stage:     "Scanning",
	}

	t.Run("queued_scan_blocks_upload", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := config.NewConfig(config.Uri{}, "", true, projectID, branchID)
		ai := usecase.NewMockAI(t)
		cli := usecase.NewMockCLI(t)

		ai.On("Initialize", ctx).Return(nil).Once()
		ai.On("GetProject", ctx, projectID).Return(&proj, nil).Once()
		ai.On("GetScanQueue", ctx).Return([]domainqueue.Entry{busyEntry}, nil).Once()

		uc, err := usecase.NewUseCase(ai, cli, cfg)
		require.NoError(t, err)

		err = uc.Execute(ctx, sourcePath, filters, "")
		require.Error(t, err)
		require.True(t, apperror.IsApiErrorCode(err, "SCAN_ALREADY_SCHEDULED"))
		require.Equal(t, "Bad request: 'SCAN_ALREADY_SCHEDULED'", err.Error())
	})

	t.Run("active_scan_blocks_upload", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := config.NewConfig(config.Uri{}, "", true, projectID, branchID)
		ai := usecase.NewMockAI(t)
		cli := usecase.NewMockCLI(t)

		ai.On("Initialize", ctx).Return(nil).Once()
		ai.On("GetProject", ctx, projectID).Return(&proj, nil).Once()
		ai.On("GetScanQueue", ctx).Return(nil, nil).Once()
		ai.On("GetActiveScans", ctx).Return([]domainqueue.Entry{busyEntry}, nil).Once()

		uc, err := usecase.NewUseCase(ai, cli, cfg)
		require.NoError(t, err)

		err = uc.Execute(ctx, sourcePath, filters, "")
		require.Error(t, err)
		require.True(t, apperror.IsApiErrorCode(err, "SCAN_ALREADY_SCHEDULED"))
	})

	t.Run("other_branch_scan_allows_upload", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := config.NewConfig(config.Uri{}, "", true, projectID, branchID)
		ai := usecase.NewMockAI(t)
		cli := usecase.NewMockCLI(t)

		ai.On("Initialize", ctx).Return(nil).Once()
		ai.On("GetProject", ctx, projectID).Return(&proj, nil).Once()
		ai.On("GetScanQueue", ctx).Return([]domainqueue.Entry{otherBranchEntry}, nil).Once()
		ai.On("GetActiveScans", ctx).Return([]domainqueue.Entry{otherBranchEntry}, nil).Once()
		cli.On("ShowText", ctx, "start updating sources").Return().Once()
		ai.On("UpdateSources", ctx, projectID, branchID, sourcePath, filters, "").Return(nil).Once()
		cli.On("ShowText", ctx, "sources updated").Return().Once()

		uc, err := usecase.NewUseCase(ai, cli, cfg)
		require.NoError(t, err)
		require.NoError(t, uc.Execute(ctx, sourcePath, filters, ""))
	})

	t.Run("idle_branch_uploads", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := config.NewConfig(config.Uri{}, "", true, projectID, branchID)
		ai := usecase.NewMockAI(t)
		cli := usecase.NewMockCLI(t)

		ai.On("Initialize", ctx).Return(nil).Once()
		ai.On("GetProject", ctx, projectID).Return(&proj, nil).Once()
		ai.On("GetScanQueue", ctx).Return(nil, nil).Once()
		ai.On("GetActiveScans", ctx).Return(nil, nil).Once()
		cli.On("ShowText", ctx, "start updating sources").Return().Once()
		ai.On("UpdateSources", ctx, projectID, branchID, sourcePath, filters, "").Return(nil).Once()
		cli.On("ShowText", ctx, "sources updated").Return().Once()

		uc, err := usecase.NewUseCase(ai, cli, cfg)
		require.NoError(t, err)
		require.NoError(t, uc.Execute(ctx, sourcePath, filters, ""))
	})

	t.Run("aie_scan_already_scheduled_on_upload", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := config.NewConfig(config.Uri{}, "", true, projectID, branchID)
		ai := usecase.NewMockAI(t)
		cli := usecase.NewMockCLI(t)

		ai.On("Initialize", ctx).Return(nil).Once()
		ai.On("GetProject", ctx, projectID).Return(&proj, nil).Once()
		ai.On("GetScanQueue", ctx).Return(nil, nil).Once()
		ai.On("GetActiveScans", ctx).Return(nil, nil).Once()
		cli.On("ShowText", ctx, "start updating sources").Return().Once()
		ai.On("UpdateSources", ctx, projectID, branchID, sourcePath, filters, "").
			Return(apperror.NewBadRequestApiErrorModelError("SCAN_ALREADY_SCHEDULED", nil)).Once()

		uc, err := usecase.NewUseCase(ai, cli, cfg)
		require.NoError(t, err)

		err = uc.Execute(ctx, sourcePath, filters, "")
		require.Error(t, err)
		require.True(t, apperror.IsApiErrorCode(err, "SCAN_ALREADY_SCHEDULED"))
	})

	t.Run("queue_read_error_aborts_upload", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := config.NewConfig(config.Uri{}, "", true, projectID, branchID)
		ai := usecase.NewMockAI(t)
		cli := usecase.NewMockCLI(t)

		ai.On("Initialize", ctx).Return(nil).Once()
		ai.On("GetProject", ctx, projectID).Return(&proj, nil).Once()
		ai.On("GetScanQueue", ctx).Return(nil, errors.New("queue unavailable")).Once()

		uc, err := usecase.NewUseCase(ai, cli, cfg)
		require.NoError(t, err)

		err = uc.Execute(ctx, sourcePath, filters, "")
		require.ErrorContains(t, err, "get scan queue")
		require.ErrorContains(t, err, "queue unavailable")
		require.False(t, apperror.IsApiErrorCode(err, "SCAN_ALREADY_SCHEDULED"))
	})

	t.Run("active_scans_read_error_aborts_upload", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := config.NewConfig(config.Uri{}, "", true, projectID, branchID)
		ai := usecase.NewMockAI(t)
		cli := usecase.NewMockCLI(t)

		ai.On("Initialize", ctx).Return(nil).Once()
		ai.On("GetProject", ctx, projectID).Return(&proj, nil).Once()
		ai.On("GetScanQueue", ctx).Return(nil, nil).Once()
		ai.On("GetActiveScans", ctx).Return(nil, errors.New("active unavailable")).Once()

		uc, err := usecase.NewUseCase(ai, cli, cfg)
		require.NoError(t, err)

		err = uc.Execute(ctx, sourcePath, filters, "")
		require.ErrorContains(t, err, "get active scans")
		require.ErrorContains(t, err, "active unavailable")
		require.False(t, apperror.IsApiErrorCode(err, "SCAN_ALREADY_SCHEDULED"))
	})
}

func TestUseCase_NewUseCase_NilAdapters(t *testing.T) {
	t.Parallel()

	cfg := config.NewConfig(config.Uri{}, "", true, uuid.New(), uuid.New())

	_, err := usecase.NewUseCase(nil, usecase.NewMockCLI(t), cfg)
	require.Error(t, err)

	_, err = usecase.NewUseCase(usecase.NewMockAI(t), nil, cfg)
	require.Error(t, err)
}
