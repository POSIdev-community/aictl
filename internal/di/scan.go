package di

import (
	"github.com/POSIdev-community/aictl/internal/core/usecase/scan/await"
	"github.com/POSIdev-community/aictl/internal/core/usecase/scan/checkpolicies"
	"github.com/POSIdev-community/aictl/internal/core/usecase/scan/sarif"
	startBranch "github.com/POSIdev-community/aictl/internal/core/usecase/scan/start/branch"
	startProject "github.com/POSIdev-community/aictl/internal/core/usecase/scan/start/project"
	startSbom "github.com/POSIdev-community/aictl/internal/core/usecase/scan/start/sbom"
	"github.com/POSIdev-community/aictl/internal/core/usecase/scan/stop"
	"github.com/POSIdev-community/aictl/internal/core/usecase/session"
	scanPresenter "github.com/POSIdev-community/aictl/internal/presenter/scan"
)

func buildScanCmd(a *adapters) (*scanPresenter.CmdScan, error) {
	awaitUC, err := await.NewUseCase(a.ai, a.cli, a.cfg, await.DefaultPollInterval)
	if err != nil {
		return nil, err
	}
	cmdAwait := scanPresenter.NewScanAwaitCmd(a.cfg, session.WrapUUIDBool(a.ai, awaitUC))

	checkPoliciesUC, err := checkpolicies.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	cmdCheckPolicies := scanPresenter.NewScanCheckPoliciesCmd(a.cfg, session.WrapUUIDBool(a.ai, checkPoliciesUC))

	branchUC, err := startBranch.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	wrappedBranch := session.WrapScanStart(a.ai, branchUC)
	cmdStartBranch := scanPresenter.NewScanStartBranchCmd(a.cfg, wrappedBranch)
	cmdBranch := scanPresenter.NewScanBranchCmd(a.cfg, wrappedBranch)

	projectUC, err := startProject.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	wrappedProject := session.WrapScanStart(a.ai, projectUC)
	cmdStartProject := scanPresenter.NewScanStartProjectCmd(a.cfg, wrappedProject)
	cmdProject := scanPresenter.NewScanProjectCmd(a.cfg, wrappedProject)

	sbomUC, err := startSbom.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	cmdSbom := scanPresenter.NewScanSbomCmd(a.cfg, session.WrapString(a.ai, sbomUC))

	sarifUC, err := sarif.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	cmdSarif := scanPresenter.NewScanSarifCmd(a.cfg, session.WrapSarif(a.ai, sarifUC))

	persistentPreRunEScanCmd := scanPresenter.NewPersistentPreRunEScanCmd(a.cfg)
	persistentPreRunEScanStartCmd := scanPresenter.NewPersistentPreRunEScanStartCmd(persistentPreRunEScanCmd)

	cmdStart := scanPresenter.NewScanStartCmd(persistentPreRunEScanStartCmd, cmdStartBranch, cmdStartProject)

	stopUC, err := stop.NewUseCase(a.ai)
	if err != nil {
		return nil, err
	}
	cmdStop := scanPresenter.NewScanStopCmd(session.WrapUUID(a.ai, stopUC))

	return scanPresenter.NewScanCmd(
		persistentPreRunEScanCmd,
		cmdAwait,
		cmdCheckPolicies,
		cmdBranch,
		cmdProject,
		cmdSbom,
		cmdSarif,
		cmdStart,
		cmdStop,
	), nil
}
