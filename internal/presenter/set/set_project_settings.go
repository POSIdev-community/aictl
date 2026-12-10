package set

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	_utils "github.com/POSIdev-community/aictl/internal/presenter/.utils"
)

type CmdSetProjectSettings struct {
	*cobra.Command
}

type UseCaseSetProjectSettings interface {
	Execute(ctx context.Context, rawAiproj []byte) error
}

func NewSetProjectSettingsCmd(uc UseCaseSetProjectSettings) CmdSetProjectSettings {
	var (
		filePath  string
		rawAiproj []byte
	)

	cmd := &cobra.Command{
		Use:     "settings",
		Short:   "Set project settings",
		Long:    `Fully replace project settings from aiproj/JSON (-f, argument, or stdin). Writes settings, blackbox, and analysis rules; omitted aiproj fields overwrite server values with zero-values. Priority and preferred agents (AIE ≥ 6.0) are preserved from the current project (not in aiproj). Project id comes from context or -p. For a priority/agents patch only, use update project settings.`,
		Example: `  aictl set project settings -f aiproj.json -p <project-id>`,
		Args:    cobra.MaximumNArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			content, err := _utils.ReadAiprojInput(filePath, args)
			if err != nil {
				return err
			}

			rawAiproj = content

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			if err := uc.Execute(ctx, rawAiproj); err != nil {
				cmd.SilenceUsage = true

				return fmt.Errorf("'set project settings' usecase call: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&filePath, "file", "f", "", "Path to aiproj.json file")

	return CmdSetProjectSettings{cmd}
}
