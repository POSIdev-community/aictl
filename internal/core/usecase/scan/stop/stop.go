package stop

import (
	"context"

	"github.com/google/uuid"

	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
)

type AI interface {
	StopScan(ctx context.Context, scanResultId uuid.UUID) error
}

type UseCase struct {
	aiAdapter AI
}

func NewUseCase(aiAdapter AI) (*UseCase, error) {
	if aiAdapter == nil {
		return nil, validation.NewRequiredError("aiAdapter")
	}

	return &UseCase{aiAdapter}, nil
}

func (u *UseCase) Execute(ctx context.Context, scanResultId uuid.UUID) error {
	return u.aiAdapter.StopScan(ctx, scanResultId)
}
