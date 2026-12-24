package policies

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"

	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/securitypolicies"
	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
	usecaseutils "github.com/POSIdev-community/aictl/internal/core/usecase/.utils"
)

type AI interface {
	GetProjectPolicies(ctx context.Context, projectId uuid.UUID) (io.ReadCloser, error)
	SetProjectPolicies(ctx context.Context, projectId uuid.UUID, rawJSON []byte) error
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

// Execute replaces project security policies.
// When check is nil, the current checkSecurityPoliciesAccordance value is preserved.
func (u *UseCase) Execute(ctx context.Context, policiesJSON []byte, check *bool) error {
	enabled := false
	if check != nil {
		enabled = *check
	} else {
		current, err := usecaseutils.LoadProjectPolicies(ctx, u.aiAdapter, u.cfg.ProjectId())
		if err != nil {
			return err
		}
		enabled = current.CheckAccordance
	}

	raw, err := securitypolicies.Encode(securitypolicies.Model{
		CheckAccordance: enabled,
		Policies:        string(policiesJSON),
	})
	if err != nil {
		return fmt.Errorf("encode security policies: %w", err)
	}

	if err := u.aiAdapter.SetProjectPolicies(ctx, u.cfg.ProjectId(), raw); err != nil {
		return fmt.Errorf("set project policies: %w", err)
	}

	return nil
}
