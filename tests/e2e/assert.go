//go:build e2e

package e2e

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

type pipelineMeta struct {
	ProjectID  string `json:"project_id"`
	BranchID   string `json:"branch_id"`
	ScanID     string `json:"scan_id"`
	AIEVersion string `json:"aie_version"`
}

func loadMeta(t *testing.T, path string) pipelineMeta {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err, "read meta.json")

	var meta pipelineMeta
	require.NoError(t, json.Unmarshal(data, &meta), "parse meta.json")

	return meta
}

func assertUUID(t *testing.T, value string) {
	t.Helper()

	_, err := uuid.Parse(strings.TrimSpace(value))
	require.NoError(t, err, "expected UUID, got %q", value)
}

func assertVersionMajorMinor(t *testing.T, version, expectedMajorMinor string) {
	t.Helper()

	version = strings.TrimSpace(version)
	require.NotEmpty(t, version, "aie version is empty")

	parts := strings.Split(version, ".")
	require.GreaterOrEqual(t, len(parts), 2, "aie version %q must contain major.minor", version)
	require.NotEmpty(t, parts[0], "aie version major in %q", version)
	require.NotEmpty(t, parts[1], "aie version minor in %q", version)

	actual := parts[0] + "." + parts[1]
	require.Equal(t, expectedMajorMinor, actual, "aie version major.minor")
}

// RequireStandServerVersion fails fast when stands.local.yaml name/aiproj do not match the live server.
func RequireStandServerVersion(t *testing.T, bin string, stand Stand, standName string, env []string) {
	t.Helper()

	expected, err := StandVersion(standName)
	require.NoError(t, err)

	got := strings.TrimSpace(RunAictl(t, bin, stand, env, "get", "version"))
	parts := strings.Split(got, ".")
	require.GreaterOrEqual(t, len(parts), 2, "stand %q: get version returned %q", standName, got)
	actual := parts[0] + "." + parts[1]
	require.Equal(t, expected, actual,
		"stand %q URL reports AIE %s (full %q), but stand name expects %s — fix url/token or rename the stand; aiproj_version must match the server",
		standName, actual, got, expected)
}

func assertSARIF(t *testing.T, path string) {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err, "read sarif.json")
	require.NotEmpty(t, data, "sarif.json is empty")

	var doc struct {
		Version string            `json:"version"`
		Schema  string            `json:"$schema"`
		Runs    []json.RawMessage `json:"runs"`
	}
	require.NoError(t, json.Unmarshal(data, &doc), "parse sarif.json")
	require.NotEmpty(t, doc.Version, "sarif.version")
	require.NotEmpty(t, doc.Schema, "sarif.$schema")
	require.NotEmpty(t, doc.Runs, "sarif.runs")
}

func AssertPipelineArtifacts(t *testing.T, workDir, standName string) {
	t.Helper()

	expectedVersion, err := StandVersion(standName)
	require.NoError(t, err)

	meta := loadMeta(t, filepath.Join(workDir, "meta.json"))
	assertUUID(t, meta.ProjectID)
	assertUUID(t, meta.BranchID)
	assertUUID(t, meta.ScanID)
	assertVersionMajorMinor(t, meta.AIEVersion, expectedVersion)
	assertSARIF(t, filepath.Join(workDir, "sarif.json"))

	switch standName {
	case standOrder64:
		AssertAiproj112Settings(t, filepath.Join(workDir, "aiproj-after-set.json"))
	case standOrder65:
		AssertAiproj113Settings(t, filepath.Join(workDir, "aiproj-after-set.json"))
	}
}

// AssertAiproj112Settings checks that AIE ≥ 6.4 / aiproj 1.12 fields persisted after set project settings.
func AssertAiproj112Settings(t *testing.T, path string) {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err, "read aiproj-after-set.json")
	require.NotEmpty(t, data, "aiproj-after-set.json is empty")

	var doc struct {
		Version     string   `json:"Version"`
		ScanModules []string `json:"ScanModules"`
	}
	require.NoError(t, json.Unmarshal(data, &doc), "parse aiproj-after-set.json")
	require.Equal(t, "1.12", doc.Version)
	require.Contains(t, doc.ScanModules, "RaceConditionDetection")
	require.Contains(t, doc.ScanModules, "Asint")
	require.Contains(t, doc.ScanModules, "StaticCodeAnalysis")
	// AutomatedAiTriage / AsintSettings.UseNaira are stand-dependent (global integrations); do not assert them.
}

// AssertAiproj113Settings checks that AIE ≥ 6.5 / aiproj 1.13 fields persisted after set project settings.
func AssertAiproj113Settings(t *testing.T, path string) {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err, "read aiproj-after-set.json")
	require.NotEmpty(t, data, "aiproj-after-set.json is empty")

	var doc struct {
		Version              string   `json:"Version"`
		ProgrammingLanguages []string `json:"ProgrammingLanguages"`
		ScanModules          []string `json:"ScanModules"`
		UseWeaknessDetection *bool    `json:"UseWeaknessDetection"`
	}
	require.NoError(t, json.Unmarshal(data, &doc), "parse aiproj-after-set.json")
	require.Equal(t, "1.13", doc.Version)
	require.Contains(t, doc.ProgrammingLanguages, "Perl")
	require.Contains(t, doc.ScanModules, "RaceConditionDetection")
	require.Contains(t, doc.ScanModules, "Asint")
	require.Contains(t, doc.ScanModules, "StaticCodeAnalysis")
	// AutomatedAiTriage / AsintSettings.UseNaira are stand-dependent (global integrations); do not assert them.
	require.NotNil(t, doc.UseWeaknessDetection)
	require.True(t, *doc.UseWeaknessDetection)
}

func AssertSbomPipelineArtifacts(t *testing.T, workDir, standName string) {
	t.Helper()

	expectedVersion, err := StandVersion(standName)
	require.NoError(t, err)

	meta := loadMeta(t, filepath.Join(workDir, "meta.json"))
	assertUUID(t, meta.ProjectID)
	assertUUID(t, meta.ScanID)
	assertVersionMajorMinor(t, meta.AIEVersion, expectedVersion)
}
