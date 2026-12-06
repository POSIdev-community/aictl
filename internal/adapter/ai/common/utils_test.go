package common_test

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
	"github.com/POSIdev-community/aictl/pkg/gitignore"
)

func TestPrepareArchive_noFiltersPacksAllFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main.go"), []byte("package main"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("# readme"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "cache.tmp"), []byte("tmp"), 0o644))

	archivePath, err := common.PrepareArchive(context.Background(), root, gitignore.Filters{}, "")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(archivePath)
	}()

	names := zipNames(t, archivePath)

	assert.Contains(t, names, "src/")
	assert.Contains(t, names, "src/main.go")
	assert.Contains(t, names, "README.md")
	assert.Contains(t, names, "cache.tmp")
}

func TestPrepareArchive_excludesPatterns(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, ".git"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, ".git", "config"), []byte("git"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(root, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main.go"), []byte("package main"), 0o644))

	archivePath, err := common.PrepareArchive(context.Background(), root, gitignore.Filters{
		Exclude: gitignore.Exclusions{Patterns: []string{".git"}},
	}, "")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(archivePath)
	}()

	names := zipNames(t, archivePath)

	assert.Contains(t, names, "src/main.go")
	assert.NotContains(t, names, ".git/config")
	assert.NotContains(t, names, ".git/")
}

func TestPrepareArchive_multipleExcludeFromFiles(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "app.go"), []byte("package main"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "cache.tmp"), []byte("tmp"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(root, "build"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "build", "out.bin"), []byte("bin"), 0o644))

	first := filepath.Join(root, "first.ignore")
	second := filepath.Join(root, "second.ignore")
	require.NoError(t, os.WriteFile(first, []byte("*.tmp\n"), 0o644))
	require.NoError(t, os.WriteFile(second, []byte("build/\n"), 0o644))

	archivePath, err := common.PrepareArchive(context.Background(), root, gitignore.Filters{
		Exclude: gitignore.Exclusions{FromFiles: []string{first, second}},
	}, "")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(archivePath)
	}()

	names := zipNames(t, archivePath)

	assert.Contains(t, names, "app.go")
	assert.NotContains(t, names, "cache.tmp")
	assert.NotContains(t, names, "build/out.bin")
}

func TestPrepareArchive_includeOnly(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main.go"), []byte("package main"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main_test.go"), []byte("package main"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("# readme"), 0o644))

	archivePath, err := common.PrepareArchive(context.Background(), root, gitignore.Filters{
		Include: gitignore.Exclusions{Patterns: []string{"*.go"}},
	}, "")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(archivePath)
	}()

	names := zipNames(t, archivePath)

	assert.Contains(t, names, "src/main.go")
	assert.Contains(t, names, "src/main_test.go")
	assert.NotContains(t, names, "README.md")
}

func TestPrepareArchive_includeThenExclude(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "src"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main.go"), []byte("package main"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "src", "main_test.go"), []byte("package main"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("# readme"), 0o644))

	archivePath, err := common.PrepareArchive(context.Background(), root, gitignore.Filters{
		Include: gitignore.Exclusions{Patterns: []string{"*.go"}},
		Exclude: gitignore.Exclusions{Patterns: []string{"*_test.go"}},
	}, "")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(archivePath)
	}()

	names := zipNames(t, archivePath)

	assert.Contains(t, names, "src/main.go")
	assert.NotContains(t, names, "src/main_test.go")
	assert.NotContains(t, names, "README.md")
}

func TestPrepareArchive_includeFromFile(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "app.go"), []byte("package main"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "notes.txt"), []byte("txt"), 0o644))

	includeFile := filepath.Join(root, "include.txt")
	require.NoError(t, os.WriteFile(includeFile, []byte("*.go\n"), 0o644))

	archivePath, err := common.PrepareArchive(context.Background(), root, gitignore.Filters{
		Include: gitignore.Exclusions{FromFiles: []string{includeFile}},
	}, "")
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(archivePath)
	}()

	names := zipNames(t, archivePath)
	assert.Contains(t, names, "app.go")
	assert.NotContains(t, names, "notes.txt")
}

func TestPrepareArchive_includeEmptyResult(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "notes.txt"), []byte("txt"), 0o644))
	require.NoError(t, os.Mkdir(filepath.Join(root, "empty"), 0o755))

	_, err := common.PrepareArchive(context.Background(), root, gitignore.Filters{
		Include: gitignore.Exclusions{Patterns: []string{"*.go"}},
	}, "")
	require.Error(t, err)

	var validationErr *validation.Error
	require.ErrorAs(t, err, &validationErr)
	assert.Contains(t, validationErr.Error(), "no files to archive")
}

func TestPrepareArchive_zipSourceUnchanged(t *testing.T) {
	// Not parallel: temporarily replaces os.Stderr.
	root := t.TempDir()
	zipPath := filepath.Join(root, "sources.zip")
	zipFile, err := os.Create(zipPath)
	require.NoError(t, err)

	writer := zip.NewWriter(zipFile)
	fileWriter, err := writer.Create("main.go")
	require.NoError(t, err)
	_, err = io.WriteString(fileWriter, "package main")
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	require.NoError(t, zipFile.Close())

	stderr := captureStderr(t, func() {
		archivePath, err := common.PrepareArchive(context.Background(), zipPath, gitignore.Filters{
			Exclude: gitignore.Exclusions{Patterns: []string{".git"}},
		}, "")
		require.NoError(t, err)
		assert.Equal(t, zipPath, archivePath)
	})
	assert.Contains(t, stderr, "Warning: include/exclude filters are ignored")
}

func TestPrepareArchive_singleFileWarnsOnFilters(t *testing.T) {
	// Not parallel: temporarily replaces os.Stderr.
	root := t.TempDir()
	filePath := filepath.Join(root, "main.go")
	require.NoError(t, os.WriteFile(filePath, []byte("package main"), 0o644))

	var archivePath string
	stderr := captureStderr(t, func() {
		var err error
		archivePath, err = common.PrepareArchive(context.Background(), filePath, gitignore.Filters{
			Include: gitignore.Exclusions{Patterns: []string{"*.txt"}},
		}, "")
		require.NoError(t, err)
	})
	defer func() {
		_ = os.Remove(archivePath)
	}()

	assert.Contains(t, stderr, "Warning: include/exclude filters are ignored")
	names := zipNames(t, archivePath)
	assert.Contains(t, names, "main.go")
}

func TestPrepareArchive_tempDir(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("package main"), 0o644))

	tempDir := t.TempDir()
	archivePath, err := common.PrepareArchive(context.Background(), root, gitignore.Filters{}, tempDir)
	require.NoError(t, err)
	defer func() {
		_ = os.Remove(archivePath)
	}()

	assert.Equal(t, tempDir, filepath.Dir(archivePath))
}

func zipNames(t *testing.T, archivePath string) []string {
	t.Helper()

	reader, err := zip.OpenReader(archivePath)
	require.NoError(t, err)
	defer func() {
		_ = reader.Close()
	}()

	var names []string
	for _, file := range reader.File {
		names = append(names, file.Name)
	}
	return names
}

func captureStderr(t *testing.T, fn func()) string {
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
