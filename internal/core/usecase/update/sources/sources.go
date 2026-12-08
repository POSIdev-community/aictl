package sources

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/POSIdev-community/aictl/internal/core/apperror"
	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/project"
	domainqueue "github.com/POSIdev-community/aictl/internal/core/domain/queue"
	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
	usecaseutils "github.com/POSIdev-community/aictl/internal/core/usecase/.utils"
	"github.com/POSIdev-community/aictl/pkg/gitignore"
)

const scanAlreadyScheduled = "SCAN_ALREADY_SCHEDULED"

type AI interface {
	Initialize(ctx context.Context) error
	GetProject(ctx context.Context, projectId uuid.UUID) (*project.Project, error)
	GetScanQueue(ctx context.Context) ([]domainqueue.Entry, error)
	GetActiveScans(ctx context.Context) ([]domainqueue.Entry, error)
	UpdateSources(ctx context.Context, projectId, branchId uuid.UUID, sourcePath string, filters gitignore.Filters, tempDir string) error
}

type CLI interface {
	ShowText(ctx context.Context, text string)
}

type UseCase struct {
	aiAdapter  AI
	cliAdapter CLI
	cfg        *config.Config
}

func NewUseCase(aiAdapter AI, cliAdapter CLI, cfg *config.Config) (*UseCase, error) {
	if aiAdapter == nil {
		return nil, validation.NewRequiredError("aiAdapter")
	}

	if cliAdapter == nil {
		return nil, validation.NewRequiredError("cliAdapter")
	}

	return &UseCase{aiAdapter, cliAdapter, cfg}, nil
}

func (u *UseCase) Execute(ctx context.Context, sourcePath string, filters gitignore.Filters, tempDir string) error {
	err := u.aiAdapter.Initialize(ctx)
	if err != nil {
		return fmt.Errorf("initialize: %w", err)
	}

	if err = usecaseutils.RequireSourceProject(ctx, u.aiAdapter, u.cfg.ProjectId(), project.ErrCannotUpdateSourcesOnSbom); err != nil {
		return err
	}

	if err = u.ensureBranchIdle(ctx); err != nil {
		return err
	}

	u.cliAdapter.ShowText(ctx, "start updating sources")

	err = u.aiAdapter.UpdateSources(ctx, u.cfg.ProjectId(), u.cfg.BranchId(), sourcePath, filters, tempDir)
	if err != nil {
		return err
	}

	u.cliAdapter.ShowText(ctx, "sources updated")

	return nil
}

func (u *UseCase) ensureBranchIdle(ctx context.Context) error {
	projectID := u.cfg.ProjectId()
	branchID := u.cfg.BranchId()

	queued, err := u.aiAdapter.GetScanQueue(ctx)
	if err != nil {
		return fmt.Errorf("get scan queue: %w", err)
	}
	if containsBranchScan(queued, projectID, branchID) {
		return apperror.NewBadRequestApiErrorModelError(scanAlreadyScheduled, nil)
	}

	active, err := u.aiAdapter.GetActiveScans(ctx)
	if err != nil {
		return fmt.Errorf("get active scans: %w", err)
	}
	if containsBranchScan(active, projectID, branchID) {
		return apperror.NewBadRequestApiErrorModelError(scanAlreadyScheduled, nil)
	}

	return nil
}

func containsBranchScan(entries []domainqueue.Entry, projectID, branchID uuid.UUID) bool {
	for _, e := range entries {
		if e.ProjectId == projectID && e.BranchId == branchID {
			return true
		}
	}

	return false
}
