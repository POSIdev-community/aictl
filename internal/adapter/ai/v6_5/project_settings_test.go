package v6_5

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	"github.com/POSIdev-community/aictl/internal/core/domain/settings"
	"github.com/POSIdev-community/aictl/pkg/clientai/v6_5"
)

func TestMapProjectSettingsFromModel_AsintAndAiTriage(t *testing.T) {
	t.Parallel()

	useNaira := true
	triageEnabled := true
	minSeverity := v6_5.IssueLevelMedium
	asintEnabled := true
	raceEnabled := true
	weaknessEnabled := true

	got := mapProjectSettingsFromModel(v6_5.ProjectSettingsModel{
		WhiteBoxSettings: &v6_5.WhiteBoxSettingsModel{
			AsintEnabled:                   &asintEnabled,
			SearchForRaceConditionsEnabled: &raceEnabled,
			UseWeaknessDetection:           &weaknessEnabled,
		},
		AsintSettings: &v6_5.AsintSettingsModel{
			UseNaira: &useNaira,
		},
		AutomatedAiTriageEnabled:     &triageEnabled,
		AutomatedAiTriageMinSeverity: &minSeverity,
	})

	require.True(t, got.WhiteBoxSettings.AsintEnabled)
	require.True(t, got.WhiteBoxSettings.SearchForRaceConditionsEnabled)
	require.True(t, got.WhiteBoxSettings.UseWeaknessDetection)
	require.True(t, got.AsintSettings.UseNaira)
	require.True(t, got.AutomatedAiTriageEnabled)
	require.Equal(t, string(v6_5.IssueLevelMedium), got.AutomatedAiTriageMinSeverity)
}

func TestMapProjectSettingsFromModel_AsintAndAiTriageDefaults(t *testing.T) {
	t.Parallel()

	got := mapProjectSettingsFromModel(v6_5.ProjectSettingsModel{})
	require.False(t, got.AsintSettings.UseNaira)
	require.False(t, got.AutomatedAiTriageEnabled)
	require.Empty(t, got.AutomatedAiTriageMinSeverity)
}

func TestMapProjectSettingsToModel_AsintAndAiTriage(t *testing.T) {
	t.Parallel()

	got := mapProjectSettingsToModel(&settings.ScanSettings{
		ProjectName: "demo",
		WhiteBoxSettings: settings.WhiteBoxSettings{
			SearchForRaceConditionsEnabled: true,
			AsintEnabled:                   true,
			UseWeaknessDetection:           true,
		},
		AsintSettings: settings.AsintSettings{
			UseNaira: true,
		},
		AutomatedAiTriageEnabled:     true,
		AutomatedAiTriageMinSeverity: "High",
	})

	require.NotNil(t, got.WhiteBoxSettings)
	require.NotNil(t, got.WhiteBoxSettings.SearchForRaceConditionsEnabled)
	require.True(t, *got.WhiteBoxSettings.SearchForRaceConditionsEnabled)
	require.NotNil(t, got.WhiteBoxSettings.AsintEnabled)
	require.True(t, *got.WhiteBoxSettings.AsintEnabled)
	require.NotNil(t, got.WhiteBoxSettings.UseWeaknessDetection)
	require.True(t, *got.WhiteBoxSettings.UseWeaknessDetection)
	require.NotNil(t, got.AsintSettings)
	require.NotNil(t, got.AsintSettings.UseNaira)
	require.True(t, *got.AsintSettings.UseNaira)
	require.NotNil(t, got.AutomatedAiTriageEnabled)
	require.True(t, *got.AutomatedAiTriageEnabled)
	require.NotNil(t, got.AutomatedAiTriageMinSeverity)
	require.Equal(t, v6_5.IssueLevelHigh, *got.AutomatedAiTriageMinSeverity)
}

func TestMapProjectSettingsToModel_OmitsEmptyTriageSeverity(t *testing.T) {
	t.Parallel()

	got := mapProjectSettingsToModel(&settings.ScanSettings{
		AutomatedAiTriageEnabled: true,
	})

	require.NotNil(t, got.AutomatedAiTriageEnabled)
	require.True(t, *got.AutomatedAiTriageEnabled)
	require.Nil(t, got.AutomatedAiTriageMinSeverity)
	require.NotNil(t, got.AsintSettings)
	require.NotNil(t, got.AsintSettings.UseNaira)
	require.False(t, *got.AsintSettings.UseNaira)
}

func TestMapProjectSettingsToModel_OmitsEmptyEnums(t *testing.T) {
	t.Parallel()

	got := mapProjectSettingsToModel(&settings.ScanSettings{})
	require.Nil(t, got.DotNetSettings.ProjectType)
	require.Nil(t, got.JavaSettings.Version)

	got = mapProjectSettingsToModel(&settings.ScanSettings{
		DotNetSettings: settings.DotNetSettings{ProjectType: string(v6_5.DotNetProjectTypeSolution)},
		JavaSettings:   settings.JavaSettings{Version: string(v6_5.V111)},
	})
	require.NotNil(t, got.DotNetSettings.ProjectType)
	require.Equal(t, v6_5.DotNetProjectTypeSolution, *got.DotNetSettings.ProjectType)
	require.NotNil(t, got.JavaSettings.Version)
	require.Equal(t, v6_5.V111, *got.JavaSettings.Version)
}

func TestMapProjectSettingsToModel_MappedFields(t *testing.T) {
	t.Parallel()

	profileID := "66666666-6666-6666-6666-666666666666"
	got := mapProjectSettingsToModel(&settings.ScanSettings{
		ProjectName:        "demo",
		SkipGitIgnoreFiles: true,
		GoSettings: settings.GoSettings{
			DownloadDependencies: false,
			DslRulesRelativePath: "rules/go",
		},
		DotNetSettings: settings.DotNetSettings{DslRulesRelativePath: "rules/dotnet"},
		ReportAfterScan: settings.ReportAfterScan{
			Enabled:         true,
			MailProfileId:   profileID,
			EmailRecipients: []string{"dev@example.com"},
		},
	})

	require.NotNil(t, got.SkipGitIgnoreFiles)
	require.True(t, *got.SkipGitIgnoreFiles)
	require.NotNil(t, got.GoSettings)
	require.NotNil(t, got.GoSettings.DownloadDependencies)
	require.False(t, *got.GoSettings.DownloadDependencies)
	require.NotNil(t, got.GoSettings.DslRulesRelativePath)
	require.Equal(t, "rules/go", *got.GoSettings.DslRulesRelativePath)
	require.NotNil(t, got.DotNetSettings.DslRulesRelativePath)
	require.Equal(t, "rules/dotnet", *got.DotNetSettings.DslRulesRelativePath)
	require.NotNil(t, got.ReportAfterScan)
	require.NotNil(t, got.ReportAfterScan.Enabled)
	require.True(t, *got.ReportAfterScan.Enabled)
	require.NotNil(t, got.ReportAfterScan.MailProfileId)
	require.Equal(t, profileID, got.ReportAfterScan.MailProfileId.String())
}

func TestToBlackBoxAuthentication_SetsType(t *testing.T) {
	t.Parallel()

	authType := "Http"
	login := "user"
	password := "pass"
	got := toBlackBoxAuthentication(&common.BlackBoxAuth{
		Type: &authType,
		Http: &common.BlackBoxAuthHTTP{Login: &login, Password: &password},
	})

	require.NotNil(t, got)
	require.NotNil(t, got.Type)
	require.Equal(t, v6_5.AuthTypeHttp, *got.Type)
	require.NotNil(t, got.Http)
	require.Equal(t, &login, got.Http.Login)
}
