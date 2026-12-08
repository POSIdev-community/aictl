package scan

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/spf13/cobra"

	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
	"github.com/POSIdev-community/aictl/pkg/fshelper"
)

type CmdScanSarif struct {
	*cobra.Command
}

type UseCaseScanSarif interface {
	Execute(ctx context.Context, sarifPath string, branchId uuid.UUID) error
}

func NewScanSarifCmd(cfg *config.Config, uc UseCaseScanSarif) CmdScanSarif {
	var (
		projectIdFlag string
		branchIdFlag  string
		path          string
		branchId      uuid.UUID
	)

	cmd := &cobra.Command{
		Use:   "sarif <path>",
		Short: "Import SARIF report as a scan",
		Long: `Upload a SARIF 2.1.0 report of an external analyzer into a project (AIE 6.5+).
Each upload becomes a separate scan; the import runs asynchronously, so pipe the printed scan id to 'aictl scan await'.
Project id comes from context or -p. Without -b the server picks or creates the target branch.`,
		Example: `  aictl scan sarif ./report.sarif -p <project-id>
  aictl scan sarif ./report.sarif -p <project-id> -b <branch-id>
  aictl scan sarif ./report.sarif | aictl scan await`,
		Args: cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			if err := cfg.UpdateProjectId(projectIdFlag); err != nil {
				return err
			}

			// Context branch is ignored on purpose: it may belong to another project, and the server picks a branch itself.
			if branchIdFlag != "" {
				id, err := uuid.Parse(branchIdFlag)
				if err != nil {
					return validation.NewFieldError("branch-id", fmt.Sprintf("'%s' invalid uuid", branchIdFlag))
				}
				branchId = id
			}

			path = strings.TrimSpace(args[0])
			if path == "" {
				return validation.NewError("empty sarif path")
			}

			if !fshelper.PathExists(path) {
				return validation.NewError("path does not exist")
			}

			if !fshelper.IsFile(path) {
				return validation.NewError("path is not a file")
			}

			// The shared upload helper would fail on an empty file with a misleading "archive is empty".
			if info, err := os.Stat(path); err == nil && info.Size() == 0 {
				return validation.NewError("sarif file is empty")
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			if err := uc.Execute(ctx, path, branchId); err != nil {
				cmd.SilenceUsage = true

				return fmt.Errorf("'scan sarif' usecase call: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&projectIdFlag, "project-id", "p", "", "Project id (overrides context)")
	cmd.Flags().StringVarP(&branchIdFlag, "branch-id", "b", "", "Target branch id (default: chosen by the server)")

	return CmdScanSarif{cmd}
}
