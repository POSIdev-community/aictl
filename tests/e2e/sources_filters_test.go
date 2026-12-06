//go:build e2e

package e2e

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestSourcesIncludeExcludeFilters(t *testing.T) {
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

	for _, standName := range OrderedStandNames(stands) {
		stand := stands[standName]
		t.Run("AIE_"+standName, func(t *testing.T) {
			t.Parallel()

			workDir := t.TempDir()
			xdgConfig := filepath.Join(workDir, "xdg-config")
			require.NoError(t, os.MkdirAll(xdgConfig, 0o755))
			env := []string{"XDG_CONFIG_HOME=" + xdgConfig}

			RequireStandServerVersion(t, aictlBin, stand, standName, env)

			sourcesDir := writeE2ESourcesTree(t, workDir)
			includeFrom := filepath.Join(workDir, "include.txt")
			require.NoError(t, os.WriteFile(includeFrom, []byte("*.go\n"), 0o644))

			projectName := fmt.Sprintf("aictl-e2e-srcfilt-%s-%s", standName, uuid.NewString())
			projectID := RunAictl(t, aictlBin, stand, env, "create", "project", projectName, "--safe")
			assertUUID(t, projectID)
			t.Cleanup(func() {
				_, _ = runAictl(t, aictlBin, stand, env, "delete", "projects", projectID)
			})

			t.Run("update sources matrix", func(t *testing.T) {
				cases := []struct {
					name           string
					args           []string
					wantContain    []string
					wantNotContain []string
				}{
					{
						name:        "no_filters",
						args:        []string{"update", "sources", sourcesDir},
						wantContain: []string{"src/main.go", "src/main_test.go", "README.md", "cache.tmp"},
					},
					{
						name:           "include_only",
						args:           []string{"update", "sources", sourcesDir, "-i", "*.go"},
						wantContain:    []string{"src/main.go", "src/main_test.go"},
						wantNotContain: []string{"README.md", "cache.tmp"},
					},
					{
						name:           "exclude_only",
						args:           []string{"update", "sources", sourcesDir, "-e", "*.tmp", "-e", "*_test.go"},
						wantContain:    []string{"src/main.go", "README.md"},
						wantNotContain: []string{"cache.tmp", "src/main_test.go"},
					},
					{
						name:           "include_and_exclude",
						args:           []string{"update", "sources", sourcesDir, "-i", "*.go", "-e", "*_test.go"},
						wantContain:    []string{"src/main.go"},
						wantNotContain: []string{"src/main_test.go", "README.md", "cache.tmp"},
					},
					{
						name:           "include_from",
						args:           []string{"update", "sources", sourcesDir, "--include-from", includeFrom},
						wantContain:    []string{"src/main.go", "src/main_test.go"},
						wantNotContain: []string{"README.md", "cache.tmp"},
					},
				}

				for _, c := range cases {
					c := c
					t.Run(c.name, func(t *testing.T) {
						branchName := "upd-" + c.name
						branchID := RunAictl(t, aictlBin, stand, env, "create", "branch", branchName, "-p", projectID, "--safe")
						assertUUID(t, branchID)

						args := append(append([]string{}, c.args...), "-p", projectID, "-b", branchID)
						RunAictl(t, aictlBin, stand, env, args...)
						requireBranchFiles(t, stand, projectID, branchID, c.wantContain, c.wantNotContain)
					})
				}
			})

			t.Run("create branch -s matrix", func(t *testing.T) {
				cases := []struct {
					name           string
					filterArgs     []string
					wantContain    []string
					wantNotContain []string
				}{
					{
						name:        "no_filters",
						wantContain: []string{"src/main.go", "src/main_test.go", "README.md", "cache.tmp"},
					},
					{
						name:           "include_only",
						filterArgs:     []string{"-i", "*.go"},
						wantContain:    []string{"src/main.go", "src/main_test.go"},
						wantNotContain: []string{"README.md", "cache.tmp"},
					},
					{
						name:           "exclude_only",
						filterArgs:     []string{"-e", "*.tmp"},
						wantContain:    []string{"src/main.go", "src/main_test.go", "README.md"},
						wantNotContain: []string{"cache.tmp"},
					},
					{
						name:           "include_and_exclude",
						filterArgs:     []string{"-i", "*.go", "-e", "*_test.go"},
						wantContain:    []string{"src/main.go"},
						wantNotContain: []string{"src/main_test.go", "README.md", "cache.tmp"},
					},
				}

				for _, c := range cases {
					c := c
					t.Run(c.name, func(t *testing.T) {
						branchName := "crt-" + c.name
						args := []string{"create", "branch", branchName, "-p", projectID, "-s", sourcesDir}
						args = append(args, c.filterArgs...)
						branchID := RunAictl(t, aictlBin, stand, env, args...)
						assertUUID(t, branchID)
						requireBranchFiles(t, stand, projectID, branchID, c.wantContain, c.wantNotContain)
					})
				}
			})

			t.Run("fail empty include", func(t *testing.T) {
				branchID := RunAictl(t, aictlBin, stand, env, "create", "branch", "fail-empty", "-p", projectID, "--safe")
				assertUUID(t, branchID)
				res, err := runAictl(t, aictlBin, stand, env,
					"update", "sources", sourcesDir, "-p", projectID, "-b", branchID, "-i", "*.rs")
				require.Error(t, err)
				require.Contains(t, res.Stderr+res.Stdout, "no files to archive")
			})

			t.Run("fail create branch filters without scan-target", func(t *testing.T) {
				res, err := runAictl(t, aictlBin, stand, env,
					"create", "branch", "fail-no-s", "-p", projectID, "-i", "*.go")
				require.Error(t, err)
				require.Contains(t, res.Stderr+res.Stdout, "--scan-target")
			})

			t.Run("zip filters warn and upload as-is", func(t *testing.T) {
				branchID := RunAictl(t, aictlBin, stand, env, "create", "branch", "zip-warn", "-p", projectID, "--safe")
				assertUUID(t, branchID)

				zipPath := filepath.Join(workDir, "prebuilt.zip")
				writeZip(t, zipPath, map[string]string{
					"keep.go":  "package keep",
					"skip.tmp": "tmp",
				})

				res, err := runAictl(t, aictlBin, stand, env,
					"update", "sources", zipPath, "-p", projectID, "-b", branchID, "-e", "*.tmp")
				require.NoError(t, err)
				require.Contains(t, res.Stderr, "Warning: include/exclude filters are ignored")
				requireBranchFiles(t, stand, projectID, branchID,
					[]string{"keep.go", "skip.tmp"},
					nil,
				)
			})
		})
	}
}

func writeE2ESourcesTree(t *testing.T, workDir string) string {
	t.Helper()

	root := filepath.Join(workDir, "sources")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main.go"), []byte("package main\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main_test.go"), []byte("package main\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("# readme\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "cache.tmp"), []byte("tmp\n"), 0o644))
	return root
}

func writeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()

	file, err := os.Create(path)
	require.NoError(t, err)
	writer := zip.NewWriter(file)
	for name, content := range files {
		w, err := writer.Create(name)
		require.NoError(t, err)
		_, err = io.WriteString(w, content)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	require.NoError(t, file.Close())
}
