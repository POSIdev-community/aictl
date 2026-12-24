package di

import (
	"github.com/POSIdev-community/aictl/internal/core/usecase/create/branch"
	"github.com/POSIdev-community/aictl/internal/core/usecase/create/project"
	"github.com/POSIdev-community/aictl/internal/core/usecase/create/sbomproject"
	"github.com/POSIdev-community/aictl/internal/core/usecase/session"
	"github.com/POSIdev-community/aictl/internal/presenter/create"
)

func buildCreateCmd(a *adapters) (*create.CmdCreate, error) {
	branchUC, err := branch.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	cmdBranch := create.NewCreateBranchCmd(a.cfg, session.WrapCreateBranch(a.ai, branchUC))

	projectUC, err := project.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	cmdProject := create.NewCreateProjectCmd(session.WrapCreateProject(a.ai, projectUC))

	sbomProjectUC, err := sbomproject.NewUseCase(a.ai, a.cli)
	if err != nil {
		return nil, err
	}
	cmdSbomProject := create.NewCreateSbomProjectCmd(session.WrapCreateSbomProject(a.ai, sbomProjectUC))

	return create.NewCreateCmd(a.cfg, cmdBranch, cmdProject, cmdSbomProject), nil
}
