package sarif

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/scan"
)

type fakeAI struct {
	result   scan.SarifImportResult
	err      error
	branchId uuid.UUID
	path     string
}

func (f *fakeAI) InitializeWithRetry(context.Context) error { return nil }

func (f *fakeAI) ImportSarif(_ context.Context, _, branchId uuid.UUID, path string) (scan.SarifImportResult, error) {
	f.branchId, f.path = branchId, path

	return f.result, f.err
}

type fakeCLI struct {
	shown    []string
	returned []string
}

func (f *fakeCLI) ShowTextf(_ context.Context, format string, a ...any) {
	f.shown = append(f.shown, fmt.Sprintf(format, a...))
}

func (f *fakeCLI) ReturnText(_ context.Context, text string) { f.returned = append(f.returned, text) }

func TestExecutePrintsWarningsAndReturnsScanId(t *testing.T) {
	scanID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	branchID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	ai := &fakeAI{result: scan.SarifImportResult{
		BranchId:     branchID,
		ScanResultId: scanID,
		Warnings: []scan.SarifImportWarning{
			{Code: "SARIF_RESULTS_SKIPPED", Details: map[string]string{"skippedCount": "2", "a": "b"}},
			{Code: "SARIF_NO_IDENTITY_FIELDS"},
		},
	}}
	cli := &fakeCLI{}
	uc, err := NewUseCase(ai, cli, &config.Config{})
	require.NoError(t, err)

	require.NoError(t, uc.Execute(t.Context(), "r.sarif", branchID))

	assert.Equal(t, branchID, ai.branchId)
	assert.Equal(t, "r.sarif", ai.path)
	assert.Contains(t, cli.shown, "warning: SARIF_RESULTS_SKIPPED (a=b, skippedCount=2)")
	assert.Contains(t, cli.shown, "warning: SARIF_NO_IDENTITY_FIELDS")
	assert.Equal(t, []string{scanID.String()}, cli.returned)
}

func TestExecuteReturnsImportError(t *testing.T) {
	importErr := errors.New("boom")
	cli := &fakeCLI{}
	uc, err := NewUseCase(&fakeAI{err: importErr}, cli, &config.Config{})
	require.NoError(t, err)

	require.ErrorIs(t, uc.Execute(t.Context(), "r.sarif", uuid.Nil), importErr)
	assert.Empty(t, cli.returned)
}
