package settings

import (
	"testing"

	"github.com/stretchr/testify/require"

	v110 "github.com/POSIdev-community/aiproj/model/v1_10"
)

func TestUpdateFromV110_NewSettingsFields(t *testing.T) {
	t.Parallel()

	applyAll := true
	skipGit := true
	goDownload := false
	dslPath := "rules/go"
	pmGroups := []string{"Semgrep", "Custom"}

	s := &ScanSettings{}
	err := s.UpdateFromV110(&v110.AIProj{
		ProjectName:          "demo",
		ProgrammingLanguages: []v110.AIProjProgrammingLanguagesElem{v110.AIProjProgrammingLanguagesElemGo},
		ScanModules: []v110.AIProjScanModulesElem{
			v110.AIProjScanModulesElemStaticCodeAnalysis,
			v110.AIProjScanModulesElemPatternMatching,
		},
		ApplyAllPMRules:    &applyAll,
		SkipGitIgnoreFiles: &skipGit,
		GoSettings: &v110.AIProjGoSettings{
			DownloadDependencies: &goDownload,
			DslRulesRelativePath: &dslPath,
		},
		PmTaintSettings: &v110.AIProjPmTaintSettings{
			PMGroups: pmGroups,
		},
		DotNetSettings: &v110.AIProjDotNetSettings{
			DslRulesRelativePath: ptr("rules/dotnet"),
		},
		JavaScriptSettings: &v110.AIProjJavaScriptSettings{
			DslRulesRelativePath: ptr("rules/js"),
		},
		JavaSettings: &v110.AIProjJavaSettings{
			DslRulesRelativePath: ptr("rules/java"),
		},
		PhpSettings: &v110.AIProjPhpSettings{
			DslRulesRelativePath: ptr("rules/php"),
		},
		PythonSettings: &v110.AIProjPythonSettings{
			DslRulesRelativePath: ptr("rules/python"),
		},
		RubySettings: &v110.AIProjRubySettings{
			DslRulesRelativePath: ptr("rules/ruby"),
		},
	})
	require.NoError(t, err)

	require.True(t, s.ApplyAllPMRules)
	require.True(t, s.SkipGitIgnoreFiles)
	require.False(t, s.GoSettings.DownloadDependencies)
	require.Equal(t, "rules/go", s.GoSettings.DslRulesRelativePath)
	require.Equal(t, []string{"Semgrep", "Custom"}, s.PmTaintSettings.PMGroups)
	require.Equal(t, "rules/dotnet", s.DotNetSettings.DslRulesRelativePath)
	require.Equal(t, "rules/js", s.JavaScriptSettings.DslRulesRelativePath)
	require.Equal(t, "rules/java", s.JavaSettings.DslRulesRelativePath)
	require.Equal(t, "rules/php", s.PhpSettings.DslRulesRelativePath)
	require.Equal(t, "rules/python", s.PythonSettings.DslRulesRelativePath)
	require.Equal(t, "rules/ruby", s.RubySettings.DslRulesRelativePath)
	require.False(t, s.BlackBoxEnabled)
}

func TestApplyScanModules_BlackBoxOnlyFromModules(t *testing.T) {
	t.Parallel()

	s := &ScanSettings{BlackBoxEnabled: true}
	err := applyScanModules(s, []string{string(v110.AIProjScanModulesElemStaticCodeAnalysis)})
	require.NoError(t, err)
	require.False(t, s.BlackBoxEnabled)

	err = applyScanModules(s, []string{
		string(v110.AIProjScanModulesElemStaticCodeAnalysis),
		string(v110.AIProjScanModulesElemBlackBox),
	})
	require.NoError(t, err)
	require.True(t, s.BlackBoxEnabled)
}

func TestApplyBlackBoxFromV110_DoesNotEnable(t *testing.T) {
	t.Parallel()

	site := "http://example.test"
	s := &ScanSettings{}
	s.applyBlackBoxFromV110(&v110.AIProjBlackBoxSettings{
		Site: &site,
	})
	require.False(t, s.BlackBoxEnabled)
	require.Equal(t, "http://example.test", s.BlackBoxSettings.Site)
}

func TestUpdateFromV110_EmptyEmailRecipientsClearsList(t *testing.T) {
	t.Parallel()

	enabled := false
	profile := "default"
	s := &ScanSettings{
		ReportAfterScan: ReportAfterScan{
			Enabled:         true,
			MailProfileId:   "old-profile",
			EmailRecipients: []string{"old@example.com"},
		},
	}
	err := s.UpdateFromV110(&v110.AIProj{
		ProjectName:          "demo",
		ProgrammingLanguages: []v110.AIProjProgrammingLanguagesElem{v110.AIProjProgrammingLanguagesElemGo},
		ScanModules:          []v110.AIProjScanModulesElem{v110.AIProjScanModulesElemStaticCodeAnalysis},
		MailingProjectSettings: &v110.AIProjMailingProjectSettings{
			Enabled:         &enabled,
			MailProfileName: &profile,
			EmailRecipients: []string{},
		},
	})
	require.NoError(t, err)
	require.False(t, s.ReportAfterScan.Enabled)
	require.Equal(t, "default", s.ReportAfterScan.MailProfileId)
	require.Empty(t, s.ReportAfterScan.EmailRecipients)
}

func ptr[T any](v T) *T {
	return &v
}
