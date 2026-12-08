package v6_3

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/POSIdev-community/aictl/internal/core/domain/scan"
)

func (a *ClientAI63) ImportSarif(ctx context.Context, projectId, branchId uuid.UUID, sarifPath string) (scan.SarifImportResult, error) {
	return scan.SarifImportResult{}, errors.New(scan.ErrSarifUnsupported)
}
