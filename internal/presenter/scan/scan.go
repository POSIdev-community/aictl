package scan

import (
	"github.com/spf13/cobra"

	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/presenter/.utils"
)

type PersistentPreRunEScanCmd _utils.RunE

type CmdScan struct {
	*cobra.Command
}

func NewPersistentPreRunEScanCmd(cfg *config.Config) PersistentPreRunEScanCmd {
	return _utils.ChainRunE(_utils.InitializeLogger, _utils.UpdateConfig(cfg))
}

func NewScanCmd(
	persistentPreRunE PersistentPreRunEScanCmd,
	cmdScanAwait CmdScanAwait,
	cmdScanCheckPolicies CmdScanCheckPolicies,
	cmdScanBranch CmdScanBranch,
	cmdScanProject CmdScanProject,
	cmdScanSbom CmdScanSbom,
	cmdScanSarif CmdScanSarif,
	cmdScanStart CmdScanStart,
	cmdScanStop CmdScanStop) *CmdScan {

	cmd := &cobra.Command{
		Use:               "scan",
		Short:             "Manage scans",
		Long:              `Start, stop, await, and check security scans on the server.`,
		PersistentPreRunE: persistentPreRunE,
	}

	cmd.AddCommand(cmdScanAwait.Command)
	cmd.AddCommand(cmdScanCheckPolicies.Command)
	cmd.AddCommand(cmdScanBranch.Command)
	cmd.AddCommand(cmdScanProject.Command)
	cmd.AddCommand(cmdScanSbom.Command)
	cmd.AddCommand(cmdScanSarif.Command)
	cmd.AddCommand(cmdScanStart.Command)
	cmd.AddCommand(cmdScanStop.Command)

	_utils.AddConnectionPersistentFlags(cmd)

	return &CmdScan{cmd}
}
