package sarif

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/scan"
	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
)

type AI interface {
	InitializeWithRetry(ctx context.Context) error
	ImportSarif(ctx context.Context, projectId, branchId uuid.UUID, sarifPath string) (scan.SarifImportResult, error)
}

type CLI interface {
	ShowTextf(ctx context.Context, format string, a ...any)
	ReturnText(ctx context.Context, text string)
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

// Execute uploads the SARIF report; uuid.Nil branchId lets the server pick or create the branch.
func (u *UseCase) Execute(ctx context.Context, sarifPath string, branchId uuid.UUID) error {
	err := u.aiAdapter.InitializeWithRetry(ctx)
	if err != nil {
		return fmt.Errorf("initialize with retry: %w", err)
	}

	u.cliAdapter.ShowTextf(ctx, "importing sarif, project-id '%v'", u.cfg.ProjectId())

	result, err := u.aiAdapter.ImportSarif(ctx, u.cfg.ProjectId(), branchId, sarifPath)
	if err != nil {
		return err
	}

	for _, w := range result.Warnings {
		u.cliAdapter.ShowTextf(ctx, "warning: %s%s", w.Code, formatDetails(w.Details))
	}

	u.cliAdapter.ShowTextf(ctx, "sarif accepted, branch-id '%v', scan-id '%v'", result.BranchId, result.ScanResultId)
	u.cliAdapter.ReturnText(ctx, result.ScanResultId.String())

	return nil
}

func formatDetails(details map[string]string) string {
	if len(details) == 0 {
		return ""
	}

	pairs := make([]string, 0, len(details))
	for k, v := range details {
		pairs = append(pairs, k+"="+v)
	}
	sort.Strings(pairs)

	return " (" + strings.Join(pairs, ", ") + ")"
}
