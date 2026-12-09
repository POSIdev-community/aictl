//go:build e2e

package e2e

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

const (
	sarifFixture         = "fixtures/sarif/report.sarif"
	sarifNotJSON         = "not json"
	sarifVersion200      = `{"version":"2.0.0","runs":[]}`
	sarifSchemaMismatch  = `{}`
	sarifFixtureFindings = "Total: 2"
)

var sarifAcceptedRe = regexp.MustCompile(`branch-id '([0-9a-f-]{36})', scan-id '([0-9a-f-]{36})'`)

// TestSarifImport imports a SARIF report into a project without sources on AIE 6.5: the first upload lets the server
// create the branch, the second targets it via -b, invalid reports are rejected without a scan.
func TestSarifImport(t *testing.T) {
	configPath, err := ConfigPath()
	require.NoError(t, err)
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Skip("e2e: create tests/e2e/stands.local.yaml (task e2e-config)")
	}

	stands, err := LoadStands(configPath)
	if err != nil {
		t.Skipf("e2e: %v", err)
	}
	stand, ok := stands[standOrder65]
	if !ok {
		t.Skip("e2e: stand 6.5 not configured")
	}

	root, err := RepoRoot()
	require.NoError(t, err)
	aictlBin, err := ResolveAictlBin(root)
	require.NoError(t, err, "build aictl for e2e")
	RequireStandServerVersion(t, aictlBin, stand, standOrder65, nil)

	run := func(args ...string) string { return RunAictl(t, aictlBin, stand, nil, args...) }
	report := filepath.Join(root, "tests", "e2e", sarifFixture)

	projectID := run("create", "project", "aictl-e2e-sarif-"+uuid.NewString(), "--safe")
	assertUUID(t, projectID)
	t.Cleanup(func() { _, _ = runAictl(t, aictlBin, stand, nil, "delete", "projects", projectID) })

	// importSarif returns the accepted branch and scan ids, parsed from the -v log line of the use case.
	importSarif := func(args ...string) (branchID, scanID string) {
		res, err := runAictl(t, aictlBin, stand, nil, append([]string{"scan", "sarif", report, "-p", projectID, "-v"}, args...)...)
		require.NoError(t, err, "scan sarif\nstderr:\n%s", res.Stderr)
		m := sarifAcceptedRe.FindStringSubmatch(res.Stderr)
		require.Len(t, m, 3, "accepted line in stderr:\n%s", res.Stderr)
		require.Equal(t, m[2], res.Stdout)
		run("scan", "await", m[2], "-p", projectID, "--fail-on-scan-failed")

		return m[1], m[2]
	}

	branchID, scanID := importSarif()
	statistic := run("get", "scan", "statistic", scanID, "-p", projectID)
	require.Contains(t, statistic, sarifFixtureFindings)
	require.Contains(t, statistic, "Import kind: Sarif")

	secondBranchID, secondScanID := importSarif("-b", branchID)
	require.Equal(t, branchID, secondBranchID)
	require.NotEqual(t, scanID, secondScanID)

	invalid := []struct {
		name    string
		content string
		wantErr string
	}{
		{name: "not_json", content: sarifNotJSON, wantErr: "SARIF_INVALID_JSON"},
		{name: "unsupported_version", content: sarifVersion200, wantErr: "SARIF_UNSUPPORTED_VERSION"},
		{name: "schema_mismatch", content: sarifSchemaMismatch, wantErr: "SARIF_SCHEMA_MISMATCH"},
		{name: "empty_file", content: "", wantErr: "sarif file is empty"},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tt.name+".sarif")
			require.NoError(t, os.WriteFile(path, []byte(tt.content), 0o600))

			res, err := runAictl(t, aictlBin, stand, nil, "scan", "sarif", path, "-p", projectID)
			require.Error(t, err)
			require.Contains(t, res.Stderr, tt.wantErr)
			require.Empty(t, res.Stdout, "no scan id expected")
		})
	}
}
