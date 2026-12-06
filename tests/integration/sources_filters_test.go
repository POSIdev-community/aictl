package integration

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v5_x"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_0"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_1"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_3"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_4"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_5"
	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
	"github.com/POSIdev-community/aictl/pkg/gitignore"
)

type sourcesClient interface {
	Initialize(ctx context.Context, cfg *config.Config) error
	UpdateSources(ctx context.Context, projectId, branchId uuid.UUID, scanTargetPath string, filters gitignore.Filters, tempDir string) error
	CreateBranch(ctx context.Context, projectId uuid.UUID, branchName, scanTargetPath string, filters gitignore.Filters, tempDir string) (*uuid.UUID, error)
}

func TestSourcesFilters_UpdateSources(t *testing.T) {
	t.Parallel()

	for _, tc := range sourcesClientFactories() {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runUpdateSourcesFilterMatrix(t, tc.newClient)
		})
	}
}

func TestSourcesFilters_CreateBranch(t *testing.T) {
	t.Parallel()

	for _, tc := range sourcesClientFactories() {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runCreateBranchFilterMatrix(t, tc.newClient)
		})
	}
}

func TestSourcesFilters_EmptyInclude(t *testing.T) {
	t.Parallel()

	for _, tc := range sourcesClientFactories() {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			srv := NewSourcesUploadServer(t)
			client := tc.newClient(common.NewBaseClient())
			cfg := mustConfig(t, srv.URL, "api-token")
			require.NoError(t, client.Initialize(t.Context(), cfg))

			root := writeSourcesTree(t)
			err := client.UpdateSources(
				t.Context(),
				uuid.MustParse("11111111-1111-1111-1111-111111111111"),
				srv.BranchID(),
				root,
				gitignore.Filters{Include: gitignore.Exclusions{Patterns: []string{"*.rs"}}},
				"",
			)
			require.Error(t, err)
			var validationErr *validation.Error
			require.ErrorAs(t, err, &validationErr)
			assert.Contains(t, validationErr.Error(), "no files to archive")
			assert.Equal(t, 0, srv.UploadCalls)
		})
	}
}

func TestSourcesFilters_ZipWarnsAndUploadsAsIs(t *testing.T) {
	// Not parallel across stderr capture; subtests still cover all clients sequentially.
	for _, tc := range sourcesClientFactories() {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			srv := NewSourcesUploadServer(t)
			client := tc.newClient(common.NewBaseClient())
			cfg := mustConfig(t, srv.URL, "api-token")
			require.NoError(t, client.Initialize(t.Context(), cfg))

			zipPath := writePrebuiltZip(t, map[string]string{
				"keep.go":  "package keep",
				"skip.tmp": "tmp",
			})

			stderr := captureIntegrationStderr(t, func() {
				err := client.UpdateSources(
					t.Context(),
					uuid.MustParse("11111111-1111-1111-1111-111111111111"),
					srv.BranchID(),
					zipPath,
					gitignore.Filters{Exclude: gitignore.Exclusions{Patterns: []string{"*.tmp"}}},
					"",
				)
				require.NoError(t, err)
			})

			assert.Contains(t, stderr, "Warning: include/exclude filters are ignored")
			require.Equal(t, 1, srv.UploadCalls)
			assert.Contains(t, srv.ZipNames, "keep.go")
			assert.Contains(t, srv.ZipNames, "skip.tmp")
		})
	}
}

type sourcesClientFactory struct {
	name      string
	newClient func(*common.BaseClient) sourcesClient
}

func sourcesClientFactories() []sourcesClientFactory {
	return []sourcesClientFactory{
		{name: "v5_x", newClient: func(base *common.BaseClient) sourcesClient { return v5_x.NewAiClient(base) }},
		{name: "v6_0", newClient: func(base *common.BaseClient) sourcesClient { return v6_0.NewAiClient(base) }},
		{name: "v6_1", newClient: func(base *common.BaseClient) sourcesClient { return v6_1.NewAiClient(base) }},
		{name: "v6_3", newClient: func(base *common.BaseClient) sourcesClient { return v6_3.NewAiClient(base) }},
		{name: "v6_4", newClient: func(base *common.BaseClient) sourcesClient { return v6_4.NewAiClient(base) }},
		{name: "v6_5", newClient: func(base *common.BaseClient) sourcesClient { return v6_5.NewAiClient(base) }},
	}
}

func runUpdateSourcesFilterMatrix(t *testing.T, newClient func(*common.BaseClient) sourcesClient) {
	t.Helper()

	projectID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	cases := []struct {
		name     string
		filters  gitignore.Filters
		want     []string
		wantNot  []string
		setupDir func(t *testing.T) string
	}{
		{
			name:     "no_filters",
			filters:  gitignore.Filters{},
			setupDir: writeSourcesTree,
			want:     []string{"src/main.go", "src/main_test.go", "README.md", "cache.tmp"},
		},
		{
			name:     "include_only",
			filters:  gitignore.Filters{Include: gitignore.Exclusions{Patterns: []string{"*.go"}}},
			setupDir: writeSourcesTree,
			want:     []string{"src/main.go", "src/main_test.go"},
			wantNot:  []string{"README.md", "cache.tmp"},
		},
		{
			name:     "exclude_only",
			filters:  gitignore.Filters{Exclude: gitignore.Exclusions{Patterns: []string{"*.tmp", "*_test.go"}}},
			setupDir: writeSourcesTree,
			want:     []string{"src/main.go", "README.md"},
			wantNot:  []string{"cache.tmp", "src/main_test.go"},
		},
		{
			name: "include_and_exclude",
			filters: gitignore.Filters{
				Include: gitignore.Exclusions{Patterns: []string{"*.go"}},
				Exclude: gitignore.Exclusions{Patterns: []string{"*_test.go"}},
			},
			setupDir: writeSourcesTree,
			want:     []string{"src/main.go"},
			wantNot:  []string{"src/main_test.go", "README.md", "cache.tmp"},
		},
		{
			name:    "include_from_file",
			filters: gitignore.Filters{},
			setupDir: func(t *testing.T) string {
				root := writeSourcesTree(t)
				includeFile := filepath.Join(root, "include.txt")
				require.NoError(t, os.WriteFile(includeFile, []byte("*.go\n"), 0o644))
				return root
			},
			want:    []string{"src/main.go", "src/main_test.go"},
			wantNot: []string{"README.md", "cache.tmp"},
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			srv := NewSourcesUploadServer(t)
			client := newClient(common.NewBaseClient())
			require.NoError(t, client.Initialize(t.Context(), mustConfig(t, srv.URL, "api-token")))

			root := c.setupDir(t)
			filters := c.filters
			if c.name == "include_from_file" {
				filters = gitignore.Filters{
					Include: gitignore.Exclusions{FromFiles: []string{filepath.Join(root, "include.txt")}},
				}
			}

			require.NoError(t, client.UpdateSources(t.Context(), projectID, srv.BranchID(), root, filters, ""))
			require.Equal(t, 1, srv.UploadCalls)
			assertContainsAll(t, srv.ZipNames, c.want)
			assertContainsNone(t, srv.ZipNames, c.wantNot)
		})
	}
}

func runCreateBranchFilterMatrix(t *testing.T, newClient func(*common.BaseClient) sourcesClient) {
	t.Helper()

	projectID := uuid.MustParse("11111111-1111-1111-1111-111111111111")

	cases := []struct {
		name    string
		filters gitignore.Filters
		want    []string
		wantNot []string
	}{
		{
			name:    "no_filters",
			filters: gitignore.Filters{},
			want:    []string{"src/main.go", "src/main_test.go", "README.md", "cache.tmp"},
		},
		{
			name:    "include_only",
			filters: gitignore.Filters{Include: gitignore.Exclusions{Patterns: []string{"*.go"}}},
			want:    []string{"src/main.go", "src/main_test.go"},
			wantNot: []string{"README.md", "cache.tmp"},
		},
		{
			name:    "exclude_only",
			filters: gitignore.Filters{Exclude: gitignore.Exclusions{Patterns: []string{"*.tmp"}}},
			want:    []string{"src/main.go", "src/main_test.go", "README.md"},
			wantNot: []string{"cache.tmp"},
		},
		{
			name: "include_and_exclude",
			filters: gitignore.Filters{
				Include: gitignore.Exclusions{Patterns: []string{"*.go"}},
				Exclude: gitignore.Exclusions{Patterns: []string{"*_test.go"}},
			},
			want:    []string{"src/main.go"},
			wantNot: []string{"src/main_test.go", "README.md", "cache.tmp"},
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			srv := NewSourcesUploadServer(t)
			client := newClient(common.NewBaseClient())
			require.NoError(t, client.Initialize(t.Context(), mustConfig(t, srv.URL, "api-token")))

			root := writeSourcesTree(t)
			branchID, err := client.CreateBranch(t.Context(), projectID, "feature", root, c.filters, "")
			require.NoError(t, err)
			require.NotNil(t, branchID)
			require.Equal(t, srv.BranchID(), *branchID)
			require.Equal(t, 1, srv.UploadCalls)
			assertContainsAll(t, srv.ZipNames, c.want)
			assertContainsNone(t, srv.ZipNames, c.wantNot)
		})
	}
}

func writeSourcesTree(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main.go"), []byte("package main"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main_test.go"), []byte("package main"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("# readme"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "cache.tmp"), []byte("tmp"), 0o644))
	return root
}

func writePrebuiltZip(t *testing.T, files map[string]string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "sources.zip")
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
	return path
}

func assertContainsAll(t *testing.T, names, want []string) {
	t.Helper()
	for _, item := range want {
		assert.Contains(t, names, item)
	}
}

func assertContainsNone(t *testing.T, names, wantNot []string) {
	t.Helper()
	for _, item := range wantNot {
		assert.NotContains(t, names, item)
	}
}

func captureIntegrationStderr(t *testing.T, fn func()) string {
	t.Helper()

	old := os.Stderr
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stderr = w

	done := make(chan string)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	fn()

	require.NoError(t, w.Close())
	os.Stderr = old
	output := <-done
	_ = r.Close()
	return strings.TrimSpace(output)
}
