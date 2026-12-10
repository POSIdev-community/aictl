package v6_0

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	"github.com/POSIdev-community/aictl/internal/core/domain/settings"
	"github.com/POSIdev-community/aictl/pkg/clientai/v6_0"
)

// resolveMailProfileSettings returns a copy of s whose ReportAfterScan.MailProfileId is a UUID string
// (or empty when no profile is configured). A profile name is resolved via the mailing API.
func (a *ClientAI60) resolveMailProfileSettings(ctx context.Context, s *settings.ScanSettings) (*settings.ScanSettings, error) {
	resolved := *s

	value := s.ReportAfterScan.MailProfileId
	if !common.NeedsMailProfileLookup(value) {
		if id := common.ParseMailProfileID(value); id != nil {
			resolved.ReportAfterScan.MailProfileId = id.String()
		} else {
			resolved.ReportAfterScan.MailProfileId = ""
		}

		return &resolved, nil
	}

	res, err := a.GetApiMailingMailProfilesLightWithResponse(ctx, a.AddJWTToHeader)
	if err != nil {
		return nil, fmt.Errorf("get mail profiles request: %w", err)
	}

	if err = CheckResponseByModel(res.StatusCode(), string(res.Body), res.JSON400); err != nil {
		return nil, fmt.Errorf("get mail profiles: %w", err)
	}

	var profiles []common.MailProfileRef
	if res.JSON200 != nil {
		for _, profile := range *res.JSON200 {
			if profile.Id == nil || profile.ProfileName == nil {
				continue
			}
			profiles = append(profiles, common.MailProfileRef{Id: uuid.UUID(*profile.Id), Name: *profile.ProfileName})
		}
	}

	id, err := common.ResolveMailProfileID(value, profiles)
	if err != nil {
		return nil, err
	}

	if id != nil {
		resolved.ReportAfterScan.MailProfileId = id.String()
	}

	return &resolved, nil
}

func toReportAfterScanModel(r settings.ReportAfterScan) *v6_0.MailingProjectSettingsModel {
	recipients := append([]string{}, r.EmailRecipients...)
	enabled := r.Enabled

	model := &v6_0.MailingProjectSettingsModel{
		Enabled:         &enabled,
		EmailRecipients: &recipients,
	}

	if id := common.ParseMailProfileID(r.MailProfileId); id != nil {
		profileId := openapi_types.UUID(*id)
		model.MailProfileId = &profileId
	}

	return model
}

func (a *ClientAI60) resolvePMGroupIDs(ctx context.Context, names []string) ([]uuid.UUID, error) {
	groupsRes, err := a.GetApiConfigsPmGroupsWithResponse(ctx, a.AddJWTToHeader)
	if err != nil {
		return nil, fmt.Errorf("get pm groups request: %w", err)
	}

	if err = CheckResponseByModel(groupsRes.StatusCode(), string(groupsRes.Body), nil); err != nil {
		return nil, fmt.Errorf("get pm groups: %w", err)
	}

	var groups []common.PMGroupRef
	if groupsRes.JSON200 != nil {
		for _, group := range *groupsRes.JSON200 {
			groups = append(groups, common.PMGroupRef{Id: uuid.UUID(group.Id), Name: group.Name})
		}
	}

	return common.ResolvePMGroupIDs(names, groups)
}

func (a *ClientAI60) putAnalysisRules(ctx context.Context, projectId uuid.UUID, applyAll bool, groupIds []uuid.UUID) error {
	pmGroupIds := make([]openapi_types.UUID, len(groupIds))
	for i, id := range groupIds {
		pmGroupIds[i] = openapi_types.UUID(id)
	}

	body := v6_0.PutApiProjectsProjectIdAnalysisRulesJSONRequestBody{
		ApplyAllPmRules: applyAll,
		PmGroupIds:      pmGroupIds,
	}

	res, err := a.PutApiProjectsProjectIdAnalysisRulesWithResponse(ctx, projectId, body, a.AddJWTToHeader)
	if err != nil {
		return fmt.Errorf("put analysis rules request: %w", err)
	}

	if err = CheckResponseByModel(res.StatusCode(), string(res.Body), nil); err != nil {
		return fmt.Errorf("put analysis rules: %w", err)
	}

	return nil
}

func fromReportAfterScanModel(model *v6_0.MailingProjectSettingsModel) settings.ReportAfterScan {
	if model == nil {
		return settings.ReportAfterScan{}
	}

	result := settings.ReportAfterScan{
		Enabled:         common.GetOrDefault(model.Enabled, false),
		EmailRecipients: append([]string{}, common.GetOrDefault(model.EmailRecipients, nil)...),
	}

	if model.MailProfileId != nil {
		result.MailProfileId = uuid.UUID(*model.MailProfileId).String()
	}

	return result
}
