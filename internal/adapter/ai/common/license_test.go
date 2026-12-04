package common_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	domainlicense "github.com/POSIdev-community/aictl/internal/core/domain/license"
	"github.com/POSIdev-community/aictl/internal/core/domain/settings"
)

func TestLicenseFromAPI_LegacyVsNew(t *testing.T) {
	t.Parallel()

	legacy := common.LicenseFromAPI([]settings.Language{settings.LanguageGo}, nil, false, nil)
	require.Nil(t, legacy.LicensedModules)
	require.ElementsMatch(t, domainlicense.LicensedScanModuleTypes(), legacy.AllowedScanModules())

	emptyNew := common.LicenseFromAPI([]settings.Language{settings.LanguageGo}, nil, true, nil)
	require.NotNil(t, emptyNew.LicensedModules)
	require.Empty(t, emptyNew.AllowedScanModules())

	withModules := common.LicenseFromAPI([]settings.Language{settings.LanguageGo}, []common.LicensedModuleInput{
		{ID: "Sca", Enabled: true, ScanModuleTypes: []string{domainlicense.ScanModuleSoftwareCompositionAnalysis}},
	}, true, nil)
	require.Equal(t, []string{domainlicense.ScanModuleSoftwareCompositionAnalysis}, withModules.AllowedScanModules())

	auto := true
	withAuto := common.LicenseFromAPI([]settings.Language{settings.LanguageGo}, nil, false, &auto)
	require.NotNil(t, withAuto.AiAssistantAuto)
	require.True(t, *withAuto.AiAssistantAuto)
}

func TestMapLanguageGroups(t *testing.T) {
	t.Parallel()

	require.Nil(t, common.MapLanguageGroups[string](nil))
	langs := []string{"Go", "Java"}
	require.Equal(t, []settings.Language{settings.LanguageGo, settings.LanguageJava}, common.MapLanguageGroups(&langs))
}
