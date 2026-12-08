//go:build e2e

package e2e

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// TestUpdateSourcesBusyBranch covers the four busy-check cases for update sources:
// queued/active target branch → exit 2 + SCAN_ALREADY_SCHEDULED (no upload);
// other branch busy / idle → upload succeeds.
func TestUpdateSourcesBusyBranch(t *testing.T) {
	configPath, err := ConfigPath()
	if err != nil {
		t.Fatalf("config path: %v", err)
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Skip("e2e: create tests/e2e/stands.local.yaml (task e2e-config)")
	}

	stands, err := LoadStands(configPath)
	if err != nil {
		t.Skipf("e2e: %v", err)
	}

	root, err := RepoRoot()
	require.NoError(t, err)

	aictlBin, err := ResolveAictlBin(root)
	require.NoError(t, err, "build aictl for e2e")

	fixturesDir := filepath.Join(root, "tests", "e2e", "fixtures")
	sourcesPath := filepath.Join(fixturesDir, "project")

	for _, standName := range OrderedStandNames(stands) {
		stand := stands[standName]
		t.Run("AIE_"+standName, func(t *testing.T) {
			t.Parallel()

			workDir := t.TempDir()
			xdgConfig := filepath.Join(workDir, "xdg-config")
			require.NoError(t, os.MkdirAll(xdgConfig, 0o755))
			env := []string{"XDG_CONFIG_HOME=" + xdgConfig}

			RequireStandServerVersion(t, aictlBin, stand, standName, env)

			aiprojVersion, err := stand.ResolveAiprojVersion(standName)
			require.NoError(t, err)

			projectName := fmt.Sprintf("aictl-e2e-srcbusy-%s-%s", standName, uuid.NewString())
			aiprojPath := filepath.Join(workDir, "aiproj.json")
			writePatchedAiproj(t, AiprojFixturePath(fixturesDir, aiprojVersion), aiprojPath, projectName)

			run := func(args ...string) string {
				return RunAictl(t, aictlBin, stand, env, args...)
			}

			projectID := run("create", "project", projectName, "--safe")
			assertUUID(t, projectID)
			t.Cleanup(func() {
				_, _ = runAictl(t, aictlBin, stand, env, "delete", "projects", projectID)
			})

			run("set", "project", "settings", "-p", projectID, "-f", aiprojPath)

			branchID := run("create", "branch", "default", "-p", projectID, "--safe")
			assertUUID(t, branchID)
			run("update", "sources", sourcesPath, "-p", projectID, "-b", branchID, "--update-languages")

			otherBranchID := run("create", "branch", "other", "-p", projectID, "--safe")
			assertUUID(t, otherBranchID)
			run("update", "sources", sourcesPath, "-p", projectID, "-b", otherBranchID)

			t.Run("target_branch_busy_blocks_upload", func(t *testing.T) {
				scanID := run("scan", "branch", branchID, "-p", projectID)
				assertUUID(t, scanID)
				t.Cleanup(func() {
					_, _ = runAictl(t, aictlBin, stand, env, "scan", "stop", scanID)
					_, _ = runAictl(t, aictlBin, stand, env, "scan", "await", scanID, "-p", projectID)
				})

				requireBranchBusy(t, aictlBin, stand, env, projectID, branchID, scanID)

				res := RunAictlExpectExit(t, aictlBin, stand, env, 2,
					"update", "sources", sourcesPath, "-p", projectID, "-b", branchID)
				require.Contains(t, res.Stderr, "SCAN_ALREADY_SCHEDULED")

				run("scan", "stop", scanID)
				run("scan", "await", scanID, "-p", projectID)
			})

			t.Run("other_branch_busy_allows_upload", func(t *testing.T) {
				scanID := run("scan", "branch", otherBranchID, "-p", projectID)
				assertUUID(t, scanID)
				t.Cleanup(func() {
					_, _ = runAictl(t, aictlBin, stand, env, "scan", "stop", scanID)
					_, _ = runAictl(t, aictlBin, stand, env, "scan", "await", scanID, "-p", projectID)
				})

				requireBranchBusy(t, aictlBin, stand, env, projectID, otherBranchID, scanID)

				run("update", "sources", sourcesPath, "-p", projectID, "-b", branchID)

				run("scan", "stop", scanID)
				run("scan", "await", scanID, "-p", projectID)
			})

			t.Run("idle_branch_uploads", func(t *testing.T) {
				run("update", "sources", sourcesPath, "-p", projectID, "-b", branchID)
			})
		})
	}
}

func requireBranchBusy(t *testing.T, bin string, stand Stand, env []string, projectID, branchID, scanID string) {
	t.Helper()

	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		queueOut := RunAictl(t, bin, stand, env, "get", "queue", "-p", projectID)
		scanningOut := RunAictl(t, bin, stand, env, "get", "scanning", "-p", projectID)
		if strings.Contains(queueOut, branchID) || strings.Contains(scanningOut, branchID) {
			return
		}

		stage := strings.TrimSpace(RunAictl(t, bin, stand, env, "get", "scan", "stage", scanID, "-p", projectID))
		switch stage {
		case "Done", "Failed", "Aborted":
			t.Fatalf("scan %s reached terminal stage %q before branch %s appeared in queue/scanning", scanID, stage, branchID)
		}

		time.Sleep(250 * time.Millisecond)
	}

	t.Fatalf("timed out waiting for branch %s to appear in queue or scanning (scan %s)", branchID, scanID)
}
