package exclusions

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
)

type AI interface {
	SetProjectExclusions(ctx context.Context, projectId uuid.UUID, exclusions string) error
}

type CLI interface{}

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

func (u *UseCase) Execute(ctx context.Context, exclusions string) error {
	if err := u.aiAdapter.SetProjectExclusions(ctx, u.cfg.ProjectId(), exclusions); err != nil {
		return fmt.Errorf("set project exclusions: %w", err)
	}

	return nil
}
