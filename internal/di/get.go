package di

import (
	getBranch "github.com/POSIdev-community/aictl/internal/core/usecase/get/branch"
	getBranches "github.com/POSIdev-community/aictl/internal/core/usecase/get/branches"
	getHealthchech "github.com/POSIdev-community/aictl/internal/core/usecase/get/healthcheck"
	projectAiproj "github.com/POSIdev-community/aictl/internal/core/usecase/get/project/aiproj"
	getProjectExclusions "github.com/POSIdev-community/aictl/internal/core/usecase/get/project/exclusions"
	getProjectPolicies "github.com/POSIdev-community/aictl/internal/core/usecase/get/project/policies"
	getProjectPolicyCheck "github.com/POSIdev-community/aictl/internal/core/usecase/get/project/policycheck"
	getProjectSettings "github.com/POSIdev-community/aictl/internal/core/usecase/get/project/settings"
	getProjects "github.com/POSIdev-community/aictl/internal/core/usecase/get/projects"
	getQueue "github.com/POSIdev-community/aictl/internal/core/usecase/get/queue"
	getReportTemplates "github.com/POSIdev-community/aictl/internal/core/usecase/get/reporttemplates"
	getScaFeeds "github.com/POSIdev-community/aictl/internal/core/usecase/get/scafeeds"
	getScaFeedsDownload "github.com/POSIdev-community/aictl/internal/core/usecase/get/scafeeds/download"
	"github.com/POSIdev-community/aictl/internal/core/usecase/get/scan"
	scanAiproj "github.com/POSIdev-community/aictl/internal/core/usecase/get/scan/aiproj"
	scanErrors "github.com/POSIdev-community/aictl/internal/core/usecase/get/scan/errors"
	"github.com/POSIdev-community/aictl/internal/core/usecase/get/scan/logs"
	"github.com/POSIdev-community/aictl/internal/core/usecase/get/scan/report"
	defaultreport "github.com/POSIdev-community/aictl/internal/core/usecase/get/scan/report/defaultreport"
	"github.com/POSIdev-community/aictl/internal/core/usecase/get/scan/sbom"
	"github.com/POSIdev-community/aictl/internal/core/usecase/get/scan/state"
	"github.com/POSIdev-community/aictl/internal/core/usecase/get/scan/statistic"
	getScanAgents "github.com/POSIdev-community/aictl/internal/core/usecase/get/scanagents"
	getScanning "github.com/POSIdev-community/aictl/internal/core/usecase/get/scanning"
	getScans "github.com/POSIdev-community/aictl/internal/core/usecase/get/scans"
	getScansSbomProject "github.com/POSIdev-community/aictl/internal/core/usecase/get/scans/sbomproject"
	getVersion "github.com/POSIdev-community/aictl/internal/core/usecase/get/version"
	"github.com/POSIdev-community/aictl/internal/core/usecase/session"
	"github.com/POSIdev-community/aictl/internal/presenter/get"
)

func buildGetCmd(a *adapters) (*get.CmdGet, error) {
	healthcheckUC, err := getHealthchech.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	cmdHealthcheck := get.NewGetHealthcheckCmd(session.Wrap0(a.ai, healthcheckUC))

	projectsUC, err := getProjects.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	cmdProjects := get.NewGetProjectsCmd(session.WrapFilterQuiet(a.ai, projectsUC))

	cmdProject, err := buildGetProjectCmd(a)
	if err != nil {
		return nil, err
	}

	branchesUC, err := getBranches.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	cmdBranches := get.NewGetBranchesCmd(a.cfg, session.WrapFilterQuiet(a.ai, branchesUC))

	cmdBranch, err := buildGetBranchCmd(a)
	if err != nil {
		return nil, err
	}

	scansUC, err := getScans.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	scansSbomProjectUC, err := getScansSbomProject.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	cmdScansSbomProject := get.NewGetScansSbomProjectCmd(a.cfg, session.WrapScans(a.ai, scansSbomProjectUC))
	cmdScans := get.NewGetScansCmd(a.cfg, session.WrapScans(a.ai, scansUC), cmdScansSbomProject)

	cmdScan, err := buildGetScanCmd(a)
	if err != nil {
		return nil, err
	}

	versionUC, err := getVersion.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	cmdVersion := get.NewGetVersionCmd(session.Wrap0(a.ai, versionUC))

	scanAgentsUC, err := getScanAgents.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	cmdAgents := get.NewGetAgentsCmd(session.WrapQuiet(a.ai, scanAgentsUC))

	queueUC, err := getQueue.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	cmdQueue := get.NewGetQueueCmd(session.WrapUUIDPtr(a.ai, queueUC))

	scanningUC, err := getScanning.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	cmdScanning := get.NewGetScanningCmd(session.WrapUUIDPtr(a.ai, scanningUC))

	reportTemplatesUC, err := getReportTemplates.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	cmdReportTemplates := get.NewGetReportTemplatesCmd(session.WrapReportTemplates(a.ai, reportTemplatesUC))

	scaFeedsListUC, err := getScaFeeds.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	scaFeedsDownloadUC, err := getScaFeedsDownload.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	cmdScaFeeds := get.NewGetScaFeedsCmd(session.WrapScaFeeds(a.ai, scaFeedsListUC), session.WrapPathVersion(a.ai, scaFeedsDownloadUC))

	persistentPreRunEGetCmd := get.NewPersistentPreRunEGetCmd(a.cfg)

	return get.NewGetCmd(persistentPreRunEGetCmd, cmdHealthcheck, cmdProjects, cmdProject, cmdBranches, cmdBranch, cmdScans, cmdScan, cmdAgents, cmdVersion, cmdQueue, cmdScanning, cmdReportTemplates, cmdScaFeeds), nil
}

func buildGetBranchCmd(a *adapters) (get.CmdGetBranch, error) {
	branchUC, err := getBranch.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetBranch{}, err
	}

	persistentPreRunEGetCmd := get.NewPersistentPreRunEGetCmd(a.cfg)
	persistentPreRunEGetBranchCmd := get.NewPersistentPreRunEGetBranchCmd(persistentPreRunEGetCmd)

	return get.NewGetBranchCmd(persistentPreRunEGetBranchCmd, session.WrapUUID(a.ai, branchUC)), nil
}

func buildGetProjectCmd(a *adapters) (get.CmdGetProject, error) {
	projectAiprojUC, err := projectAiproj.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetProject{}, err
	}
	cmdAiproj := get.NewGetProjectAiprojCmd(session.WrapPath(a.ai, projectAiprojUC))

	projectSettingsUC, err := getProjectSettings.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetProject{}, err
	}
	cmdSettings := get.NewGetProjectSettingsCmd(session.WrapBool(a.ai, projectSettingsUC))

	projectPoliciesUC, err := getProjectPolicies.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetProject{}, err
	}
	cmdPolicies := get.NewGetProjectPoliciesCmd(session.Wrap0(a.ai, projectPoliciesUC))

	projectPolicyCheckUC, err := getProjectPolicyCheck.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetProject{}, err
	}
	cmdPolicyCheck := get.NewGetProjectPolicyCheckCmd(session.Wrap0(a.ai, projectPolicyCheckUC))

	projectExclusionsUC, err := getProjectExclusions.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetProject{}, err
	}
	cmdExclusions := get.NewGetProjectExclusionsCmd(session.Wrap0(a.ai, projectExclusionsUC))

	persistentPreRunEGetCmd := get.NewPersistentPreRunEGetCmd(a.cfg)
	persistentPreRunEGetProjectCmd := get.NewPersistentPreRunEGetProjectCmd(a.cfg, persistentPreRunEGetCmd)

	return get.NewGetProjectCmd(persistentPreRunEGetProjectCmd, cmdAiproj, cmdSettings, cmdPolicies, cmdPolicyCheck, cmdExclusions), nil
}

func buildGetScanCmd(a *adapters) (get.CmdGetScan, error) {
	scanUC, err := scan.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetScan{}, err
	}

	aiprojUC, err := scanAiproj.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetScan{}, err
	}
	cmdAiproj := get.NewGetScanAiprojCmd(session.WrapUUIDPath(a.ai, aiprojUC))

	logsUC, err := logs.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetScan{}, err
	}
	cmdLogs := get.NewGetScanLogsCmd(session.WrapUUIDPath(a.ai, logsUC))

	errorsUC, err := scanErrors.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetScan{}, err
	}
	cmdErrors := get.NewGetScanErrorsCmd(session.WrapUUID(a.ai, errorsUC))

	cmdReport, err := buildGetScanReportCmd(a)
	if err != nil {
		return get.CmdGetScan{}, err
	}

	getSbomUC, err := sbom.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetScan{}, err
	}
	cmdSbom := get.NewGetScanSbomCmd(session.WrapUUIDPath(a.ai, getSbomUC))

	stateUC, err := state.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetScan{}, err
	}
	cmdState := get.NewGetScanStateCmd(session.WrapUUIDBool(a.ai, stateUC))

	statisticUC, err := statistic.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetScan{}, err
	}
	cmdStatistic := get.NewGetScanStatisticCmd(session.WrapStatistic(a.ai, statisticUC))

	persistentPreRunEGetCmd := get.NewPersistentPreRunEGetCmd(a.cfg)
	persistentPreRunEGetScanCmd := get.NewPersistentPreRunEGetScanCmd(a.cfg, persistentPreRunEGetCmd)

	return get.NewGetScanCmd(persistentPreRunEGetScanCmd, session.WrapUUID(a.ai, scanUC), cmdAiproj, cmdLogs, cmdErrors, cmdReport, cmdSbom, cmdState, cmdStatistic), nil
}

func buildGetScanReportCmd(a *adapters) (get.CmdGetScanReport, error) {
	defaultReportUC, err := defaultreport.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetScanReport{}, err
	}

	wrappedDefault := session.WrapDefaultReport(a.ai, defaultReportUC)
	cmdReportAutocheck := get.NewGetScanReportAutocheckCmd(wrappedDefault)
	cmdReportGitlab := get.NewGetScanReportGitlabCmd(wrappedDefault)
	cmdReportJson := get.NewGetScanReportJsonCmd(wrappedDefault)
	cmdReportJsonV2 := get.NewGetScanReportJsonV2Cmd(wrappedDefault)
	cmdReportMarkdown := get.NewGetScanReportMarkdownCmd(wrappedDefault)
	cmdReportNist := get.NewGetScanReportNistCmd(wrappedDefault)
	cmdReportOud4 := get.NewGetScanReportOud4Cmd(wrappedDefault)
	cmdReportOwasp := get.NewGetScanReportOwaspCmd(wrappedDefault)
	cmdReportOwaspm := get.NewGetScanReportOwaspmCmd(wrappedDefault)
	cmdReportPcidss := get.NewGetScanReportPcidssCmd(wrappedDefault)
	cmdReportPlain := get.NewGetScanReportPlainCmd(wrappedDefault)
	cmdReportSans := get.NewGetScanReportSansCmd(wrappedDefault)
	cmdReportSarif := get.NewGetScanReportSarifCmd(wrappedDefault)
	cmdReportXml := get.NewGetScanReportXmlCmd(wrappedDefault)

	persistentPreRunEGetCmd := get.NewPersistentPreRunEGetCmd(a.cfg)
	persistentPreRunEGetScanCmd := get.NewPersistentPreRunEGetScanCmd(a.cfg, persistentPreRunEGetCmd)
	persistentPreRunEGetScanReportCmd := get.NewPersistentPreRunEGetScanReportCmd(persistentPreRunEGetScanCmd)
	persistentPreRunEWithFilters := get.NewPersistentPreRunEGetScanReportWithFiltersCmd(persistentPreRunEGetScanReportCmd)

	customReportUC, err := report.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return get.CmdGetScanReport{}, err
	}
	wrappedCustom := session.WrapCustomReport(a.ai, customReportUC)

	cmdReportWithFilters := get.NewGetScanReportWithFiltersCmd(wrappedCustom, wrappedDefault, persistentPreRunEWithFilters)

	return get.NewGetScanReportCmd(wrappedCustom, persistentPreRunEGetScanReportCmd, cmdReportWithFilters,
		cmdReportAutocheck, cmdReportGitlab, cmdReportJson, cmdReportJsonV2, cmdReportMarkdown, cmdReportNist,
		cmdReportOud4, cmdReportOwasp, cmdReportOwaspm, cmdReportPcidss, cmdReportPlain, cmdReportSans,
		cmdReportSarif, cmdReportXml), nil
}
