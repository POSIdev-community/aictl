package v6_5

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	"github.com/POSIdev-community/aictl/internal/core/domain/scan"
	"github.com/POSIdev-community/aictl/pkg/clientai/v6_5"
)

func (a *ClientAI65) ImportSarif(ctx context.Context, projectId, branchId uuid.UUID, sarifPath string) (scan.SarifImportResult, error) {
	var fields []common.MultipartField
	if branchId != uuid.Nil {
		fields = append(fields, common.MultipartField{Key: "branchId", Value: branchId.String()})
	}

	body, contentType, err := common.PrepareMultipartBodyWithFileField(ctx, sarifPath, "file", false, fields...)
	if err != nil {
		return scan.SarifImportResult{}, err
	}
	defer func() { _ = body.Close() }()

	resp, err := a.PostApiProjectsProjectIdSarifWithBodyWithResponse(ctx, projectId, contentType, body, a.AddJWTToHeader)
	if err != nil {
		return scan.SarifImportResult{}, fmt.Errorf("import sarif request: %w", err)
	}

	errModel := resp.JSON400
	if errModel == nil {
		errModel = resp.JSON409
	}
	if errModel == nil {
		errModel = resp.JSON413
	}
	if err = CheckResponseByModel(resp.StatusCode(), string(resp.Body), errModel); err != nil {
		return scan.SarifImportResult{}, fmt.Errorf("import sarif: %w", err)
	}
	if resp.JSON200 == nil || resp.JSON200.ScanResultId == nil {
		return scan.SarifImportResult{}, fmt.Errorf("import sarif: empty response")
	}

	return mapSarifImportResult(resp.JSON200), nil
}

func mapSarifImportResult(m *v6_5.SarifImportResultModel) scan.SarifImportResult {
	result := scan.SarifImportResult{ScanResultId: *m.ScanResultId}
	if m.BranchId != nil {
		result.BranchId = *m.BranchId
	}
	if m.Warnings == nil {
		return result
	}

	for _, w := range *m.Warnings {
		warning := scan.SarifImportWarning{Details: map[string]string{}}
		if w.ErrorCode != nil {
			warning.Code = string(*w.ErrorCode)
		}
		if w.Details != nil {
			for k, v := range *w.Details {
				if v != nil {
					warning.Details[k] = *v
				}
			}
		}
		result.Warnings = append(result.Warnings, warning)
	}

	return result
}
