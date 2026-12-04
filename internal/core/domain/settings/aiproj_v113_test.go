package settings_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	v113 "github.com/POSIdev-community/aiproj/model/v1_13"

	"github.com/POSIdev-community/aictl/internal/core/domain/settings"
)

func TestUpdateFromV113_UseWeaknessDetectionAndPerl(t *testing.T) {
	t.Parallel()

	enabled := true
	s := settings.ScanSettings{}
	err := s.UpdateFromV113(&v113.AIProj{
		ProjectName:          "demo",
		ProgrammingLanguages: []v113.AIProjProgrammingLanguagesElem{v113.AIProjProgrammingLanguagesElemPerl},
		ScanModules:          []v113.AIProjScanModulesElem{v113.AIProjScanModulesElemStaticCodeAnalysis},
		UseWeaknessDetection: &enabled,
	})
	require.NoError(t, err)
	require.Equal(t, []string{"Perl"}, s.Languages)
	require.True(t, s.WhiteBoxSettings.UseWeaknessDetection)
	require.True(t, s.WhiteBoxSettings.StaticCodeAnalysisEnabled)
}

func TestUpdateFromV113_KeepsWeaknessFalseWhenAbsent(t *testing.T) {
	t.Parallel()

	s := settings.ScanSettings{}
	err := s.UpdateFromV113(&v113.AIProj{
		ProjectName:          "demo",
		ProgrammingLanguages: []v113.AIProjProgrammingLanguagesElem{v113.AIProjProgrammingLanguagesElemGo},
		ScanModules:          []v113.AIProjScanModulesElem{v113.AIProjScanModulesElemStaticCodeAnalysis},
	})
	require.NoError(t, err)
	require.False(t, s.WhiteBoxSettings.UseWeaknessDetection)
}
