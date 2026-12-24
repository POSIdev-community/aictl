package di

import (
	"github.com/POSIdev-community/aictl/internal/core/usecase/session"
	updateProjectLanguages "github.com/POSIdev-community/aictl/internal/core/usecase/update/project/languages"
	updateProjectSettings "github.com/POSIdev-community/aictl/internal/core/usecase/update/project/settings"
	"github.com/POSIdev-community/aictl/internal/core/usecase/update/sbom"
	"github.com/POSIdev-community/aictl/internal/core/usecase/update/scafeeds"
	scaFeedsRollback "github.com/POSIdev-community/aictl/internal/core/usecase/update/scafeeds/rollback"
	"github.com/POSIdev-community/aictl/internal/core/usecase/update/sources"
	"github.com/POSIdev-community/aictl/internal/presenter/update"
)

func buildUpdateCmd(a *adapters) (*update.CmdUpdate, error) {
	sourcesUC, err := sources.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}

	languagesUC, err := updateProjectLanguages.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}

	composite, err := sources.NewComposite(sourcesUC, languagesUC)
	if err != nil {
		return nil, err
	}
	cmdSources := update.NewUpdateSourcesCmd(a.cfg, session.WrapUpdateSources(a.ai, composite))

	sbomUC, err := sbom.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return nil, err
	}
	cmdSbom := update.NewUpdateSbomCmd(a.cfg, session.WrapPath(a.ai, sbomUC))

	scaFeedsUC, err := scafeeds.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	rollbackUC, err := scaFeedsRollback.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	cmdScaFeeds := update.NewUpdateScaFeedsCmd(session.WrapPathVersion(a.ai, scaFeedsUC), session.WrapBool(a.ai, rollbackUC))

	cmdProject, err := buildUpdateProjectCmd(a, languagesUC)
	if err != nil {
		return nil, err
	}

	return update.NewUpdateCmd(a.cfg, cmdSources, cmdSbom, cmdScaFeeds, cmdProject), nil
}

func buildUpdateProjectCmd(a *adapters, languagesUC *updateProjectLanguages.UseCase) (update.CmdUpdateProject, error) {
	settingsUC, err := updateProjectSettings.NewUseCase(a.ai, a.cli, a.cfg)
	if err != nil {
		return update.CmdUpdateProject{}, err
	}
	cmdSettings := update.NewUpdateProjectSettingsCmd(session.WrapSettingsPatch(a.ai, settingsUC))

	cmdLanguages := update.NewUpdateProjectLanguagesCmd(session.Wrap0(a.ai, languagesUC))

	persistentPreRunEUpdateCmd := update.NewPersistentPreRunEUpdateCmd(a.cfg)
	persistentPreRunEUpdateProjectCmd := update.NewPersistentPreRunEUpdateProjectCmd(a.cfg, persistentPreRunEUpdateCmd)

	return update.NewUpdateProjectCmd(persistentPreRunEUpdateProjectCmd, cmdSettings, cmdLanguages), nil
}
