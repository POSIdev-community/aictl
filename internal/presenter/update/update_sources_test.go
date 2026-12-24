package update

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	domainsettings "github.com/POSIdev-community/aictl/internal/core/domain/settings"
	"github.com/POSIdev-community/aictl/internal/presenter/cmdtest"
	"github.com/POSIdev-community/aictl/pkg/gitignore"
)

func resetUpdateFlags() {
	projectIdFlag = ""
	branchIdFlag = ""
}

type fakeUpdateSourcesUC struct {
	called          int
	sourcePath      string
	filters         gitignore.Filters
	tempDir         string
	updateLanguages bool
	err             error
}

func (f *fakeUpdateSourcesUC) Execute(_ context.Context, sourcePath string, filters gitignore.Filters, tempDir string, updateLanguages bool) error {
	f.called++
	f.sourcePath, f.filters, f.tempDir, f.updateLanguages = sourcePath, filters, tempDir, updateLanguages
	return f.err
}

type noopUpdateSettingsUC struct{}

func (noopUpdateSettingsUC) Execute(context.Context, domainsettings.ProjectSettingsPatch) error {
	return nil
}

type noopUpdateLanguagesUC struct{}

func (noopUpdateLanguagesUC) Execute(context.Context) error { return nil }

type noopUpdateSbomUC struct{}

func (noopUpdateSbomUC) Execute(context.Context, string) error { return nil }

type noopUpdateScaFeedsUC struct{}

func (noopUpdateScaFeedsUC) Execute(context.Context, string, string) error { return nil }

type noopRollbackScaFeedsUC struct{}

func (noopRollbackScaFeedsUC) Execute(context.Context, bool) error { return nil }

func newUpdateSourcesRoot(t *testing.T, cfg *config.Config, sourcesUC UseCaseUpdateSources) *CmdUpdate {
	t.Helper()
	projectCmd := NewUpdateProjectCmd(
		NewPersistentPreRunEUpdateProjectCmd(cfg, NewPersistentPreRunEUpdateCmd(cfg)),
		NewUpdateProjectSettingsCmd(noopUpdateSettingsUC{}),
		NewUpdateProjectLanguagesCmd(noopUpdateLanguagesUC{}),
	)
	return NewUpdateCmd(cfg, NewUpdateSourcesCmd(cfg, sourcesUC), NewUpdateSbomCmd(cfg, noopUpdateSbomUC{}), NewUpdateScaFeedsCmd(noopUpdateScaFeedsUC{}, noopRollbackScaFeedsUC{}), projectCmd)
}

func TestUpdateSourcesCmd(t *testing.T) {
	t.Cleanup(resetUpdateFlags)
	projectID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	branchID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	srcDir := t.TempDir()
	excludeFile := filepath.Join(srcDir, "ignore.txt")
	includeFile := filepath.Join(srcDir, "include.txt")
	require.NoError(t, os.WriteFile(excludeFile, []byte("*.tmp\n"), 0o644))
	require.NoError(t, os.WriteFile(includeFile, []byte("*.go\n"), 0o644))
	tempDir := t.TempDir()

	t.Run("all_flags", func(t *testing.T) {
		resetUpdateFlags()
		cfg := cmdtest.MustCfg(t)
		uc := &fakeUpdateSourcesUC{}
		root := newUpdateSourcesRoot(t, cfg, uc)
		require.NoError(t, cmdtest.Execute(t, root.Command,
			"sources", srcDir,
			"-p", projectID.String(),
			"-b", branchID.String(),
			"-i", "*.go",
			"--include-from", includeFile,
			"-e", "*.log",
			"--exclude-from", excludeFile,
			"--temp-dir", tempDir,
		))
		require.Equal(t, 1, uc.called)
		require.False(t, uc.updateLanguages)
		require.Equal(t, srcDir, uc.sourcePath)
		require.Equal(t, []string{"*.go"}, uc.filters.Include.Patterns)
		require.Equal(t, []string{includeFile}, uc.filters.Include.FromFiles)
		require.Equal(t, []string{"*.log"}, uc.filters.Exclude.Patterns)
		require.Equal(t, []string{excludeFile}, uc.filters.Exclude.FromFiles)
		require.Equal(t, tempDir, uc.tempDir)
		require.Equal(t, projectID, cfg.ProjectId())
		require.Equal(t, branchID, cfg.BranchId())
	})

	t.Run("update_languages_off_by_default", func(t *testing.T) {
		resetUpdateFlags()
		uc := &fakeUpdateSourcesUC{}
		root := newUpdateSourcesRoot(t, cmdtest.MustCfg(t), uc)
		require.NoError(t, cmdtest.Execute(t, root.Command,
			"sources", srcDir,
			"-p", projectID.String(),
			"-b", branchID.String(),
		))
		require.Equal(t, 1, uc.called)
		require.False(t, uc.updateLanguages)
	})

	t.Run("update_languages_flag_passed", func(t *testing.T) {
		resetUpdateFlags()
		uc := &fakeUpdateSourcesUC{}
		root := newUpdateSourcesRoot(t, cmdtest.MustCfg(t), uc)
		require.NoError(t, cmdtest.Execute(t, root.Command,
			"sources", srcDir,
			"-p", projectID.String(),
			"-b", branchID.String(),
			"--update-languages",
		))
		require.Equal(t, 1, uc.called)
		require.True(t, uc.updateLanguages)
	})

	t.Run("usecase_error", func(t *testing.T) {
		resetUpdateFlags()
		uc := &fakeUpdateSourcesUC{err: errors.New("upload failed")}
		root := newUpdateSourcesRoot(t, cmdtest.MustCfg(t), uc)
		err := cmdtest.Execute(t, root.Command,
			"sources", srcDir,
			"-p", projectID.String(),
			"-b", branchID.String(),
			"--update-languages",
		)
		require.Error(t, err)
		require.Contains(t, err.Error(), "update sources")
		require.Equal(t, 1, uc.called)
	})

	t.Run("path_missing", func(t *testing.T) {
		resetUpdateFlags()
		uc := &fakeUpdateSourcesUC{}
		root := newUpdateSourcesRoot(t, cmdtest.MustCfgWithIDs(t, projectID, branchID), uc)
		require.Error(t, cmdtest.Execute(t, root.Command, "sources", "/no/such/path"))
		require.Equal(t, 0, uc.called)
	})

	t.Run("include_from_missing", func(t *testing.T) {
		resetUpdateFlags()
		uc := &fakeUpdateSourcesUC{}
		root := newUpdateSourcesRoot(t, cmdtest.MustCfgWithIDs(t, projectID, branchID), uc)
		err := cmdtest.Execute(t, root.Command, "sources", srcDir, "--include-from", "/no/such/include")
		require.Error(t, err)
		require.Contains(t, err.Error(), "include-from")
		require.Equal(t, 0, uc.called)
	})
}
