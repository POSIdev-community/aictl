package common

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/POSIdev-community/aictl/internal/core/domain/validation"
	"github.com/POSIdev-community/aictl/pkg/gitignore"
	"github.com/POSIdev-community/aictl/pkg/logger"
)

// ReadErrorBody reads an HTTP error response body for user-facing messages.
// Returns "" if r is nil or the read fails.
func ReadErrorBody(r io.Reader) string {
	if r == nil {
		return ""
	}

	b, err := io.ReadAll(r)
	if err != nil {
		return ""
	}

	return string(b)
}

type MultipartField struct {
	Key   string
	Value string
}

func PrepareMultipartBody(
	ctx context.Context,
	archivePath string,
	reportProgress bool,
	fields ...MultipartField,
) (io.ReadCloser, string, error) {
	return PrepareMultipartBodyWithFileField(ctx, archivePath, "file", reportProgress, fields...)
}

// PrepareMultipartBodyWithFileField is like PrepareMultipartBody but uses the given multipart file field name.
// AIE 6.4+ store upload APIs expect "files"; older APIs use "file".
func PrepareMultipartBodyWithFileField(
	ctx context.Context,
	archivePath string,
	fileField string,
	reportProgress bool,
	fields ...MultipartField,
) (io.ReadCloser, string, error) {
	if fileField == "" {
		fileField = "file"
	}

	log := logger.FromContext(ctx)
	progress := createProgressReporter(log, reportProgress, "updating sources")

	file, err := os.Open(archivePath)
	if err != nil {
		return nil, "", fmt.Errorf("open file: %w", err)
	}

	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)
	contentType := writer.FormDataContentType()

	go func() {

		defer func() {
			_ = writer.Close()
			_ = pw.Close()
		}()

		done := make(chan struct{})
		defer close(done)
		go func() {
			select {
			case <-ctx.Done():
				_ = pw.CloseWithError(ctx.Err())
			case <-done:
			}
		}()

		filename := filepath.Base(archivePath)
		part, err := writer.CreateFormFile(fileField, filename)
		if err != nil {
			_ = pw.CloseWithError(fmt.Errorf("create form file: %w", err))
			return
		}

		fi, err := file.Stat()
		if err != nil {
			_ = pw.CloseWithError(fmt.Errorf("stat file: %w", err))
			return
		}
		totalSize := fi.Size()
		if totalSize == 0 {
			_ = pw.CloseWithError(errors.New("archive is empty"))
			return
		}

		buf := make([]byte, 1*1024*1024)
		uploaded := int64(0)

		bytesPerPercent := totalSize / 100
		if bytesPerPercent == 0 {
			bytesPerPercent = 1 // на случай очень маленьких файлов
		}

		progress(0)
		for {
			n, readErr := file.Read(buf)
			if n > 0 {
				// Пишем чанк в multipart
				if _, writeErr := part.Write(buf[:n]); writeErr != nil {
					_ = pw.CloseWithError(fmt.Errorf("write to multipart part: %w", writeErr))
					return
				}
				uploaded += int64(n)

				currentPercent := int(uploaded / bytesPerPercent)
				if currentPercent > 100 {
					currentPercent = 100
				}

				progress(currentPercent)
			}

			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				_ = pw.CloseWithError(fmt.Errorf("read archive: %w", readErr))
				return
			}
		}

		if progress != nil {
			progress(100)
		}

		// Поля (после файла — стандарт для multipart)
		for _, field := range fields {
			if err := writer.WriteField(field.Key, field.Value); err != nil {
				_ = pw.CloseWithError(fmt.Errorf("write field %q: %w", field.Key, err))
				return
			}
		}
	}()

	return &multipartReadCloser{Reader: pr, pw: pw, file: file}, contentType, nil
}

type multipartReadCloser struct {
	io.Reader
	pw   *io.PipeWriter
	file *os.File
}

func (mrc *multipartReadCloser) Close() error {
	_ = mrc.pw.CloseWithError(errors.New("body closed by caller"))
	return mrc.file.Close()
}

func PrepareArchive(ctx context.Context, sourcePath string, filters gitignore.Filters, tempDir string) (archivePath string, err error) {
	info, err := os.Stat(sourcePath)
	if err != nil {
		return "", fmt.Errorf("get file info: %w", err)
	}

	if !info.IsDir() {
		if !filters.IsEmpty() {
			_, _ = fmt.Fprintln(os.Stderr, "Warning: include/exclude filters are ignored for a pre-built zip or a single file")
		}

		if strings.HasSuffix(strings.ToLower(sourcePath), ".zip") {
			return sourcePath, nil
		}
	}

	includeMatcher, err := gitignore.NewMatcher(filters.Include)
	if err != nil {
		return "", fmt.Errorf("compile include patterns: %w", err)
	}

	excludeMatcher, err := gitignore.NewMatcher(filters.Exclude)
	if err != nil {
		return "", fmt.Errorf("compile exclude patterns: %w", err)
	}

	includeActive := !filters.Include.IsEmpty()

	logger.FromContext(ctx).StdErrf("preparing sources")

	var tmpFile *os.File
	if tempDir != "" {
		tmpFile, err = os.CreateTemp(tempDir, "archive_*.zip")
	} else {
		tmpFile, err = os.CreateTemp("", "archive_*.zip")
	}
	if err != nil {
		return "", fmt.Errorf("create temp file: %w", err)
	}
	defer func() {
		_ = tmpFile.Close()
	}()

	archivePath = tmpFile.Name()

	zipWriter := zip.NewWriter(tmpFile)
	defer func() {
		_ = zipWriter.Close()
	}()

	addFileToZip := func(filePath string, info os.FileInfo) error {
		file, err := os.Open(filePath)
		if err != nil {
			return err
		}
		defer func() {
			_ = file.Close()
		}()

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}

		header.Method = zip.Deflate

		relPath, err := filepath.Rel(sourcePath, filePath)
		if err != nil {
			relPath = filePath
		}

		header.Name = filepath.ToSlash(relPath)

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}

		_, err = io.Copy(writer, file)
		return err
	}

	addDirToZip := func(dirPath string, info os.FileInfo) error {
		relPath, err := filepath.Rel(sourcePath, dirPath)
		if err != nil {
			relPath = dirPath
		}

		header := &zip.FileHeader{
			Name:     filepath.ToSlash(relPath) + "/",
			Method:   zip.Deflate,
			Modified: info.ModTime(),
		}

		_, err = zipWriter.CreateHeader(header)
		return err
	}

	fileCount := 0

	if info.IsDir() {
		err = filepath.WalkDir(sourcePath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if path == sourcePath {
				return nil
			}

			relPath, err := filepath.Rel(sourcePath, path)
			if err != nil {
				relPath = path
			}

			if excludeMatcher.Match(relPath, d.IsDir()) {
				if d.IsDir() {
					return filepath.SkipDir
				}

				return nil
			}

			if d.IsDir() {
				if includeActive {
					return nil
				}

				info, err := d.Info()
				if err != nil {
					return err
				}
				return addDirToZip(path, info)
			}

			if d.Type().IsRegular() {
				if includeActive && !includeMatcher.Match(relPath, false) {
					return nil
				}

				info, err := d.Info()
				if err != nil {
					return err
				}
				if err := addFileToZip(path, info); err != nil {
					return err
				}
				fileCount++
			}

			return nil
		})

		if err != nil {
			_ = os.Remove(archivePath)
			return "", fmt.Errorf("walk directory: %w", err)
		}
	} else {
		filename := filepath.Base(sourcePath)

		header := &zip.FileHeader{
			Name:     filepath.ToSlash(filename),
			Method:   zip.Deflate,
			Modified: info.ModTime(),
		}
		header.SetMode(info.Mode())

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			_ = os.Remove(archivePath)
			return "", err
		}

		file, err := os.Open(sourcePath)
		if err != nil {
			_ = os.Remove(archivePath)
			return "", err
		}
		defer func() {
			_ = file.Close()
		}()

		if _, err = io.Copy(writer, file); err != nil {
			_ = os.Remove(archivePath)
			return "", err
		}
		fileCount++
	}

	if err := zipWriter.Close(); err != nil {
		_ = os.Remove(archivePath)
		return "", fmt.Errorf("failed to close zip writer: %w", err)
	}

	if fileCount == 0 {
		_ = os.Remove(archivePath)
		if filters.IsEmpty() {
			return "", validation.NewError("no files to archive")
		}
		return "", validation.NewError("no files to archive after applying include/exclude filters")
	}

	return archivePath, nil
}

func CreateStubScanTarget() (string, error) {
	tempDir, err := os.MkdirTemp("", "source_*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}

	exampleFile := filepath.Join(tempDir, "aictl.temp")
	if err := os.WriteFile(exampleFile, []byte("this is temporal file for creation not empty branch"), 0644); err != nil {
		return "", fmt.Errorf("failed to create example file: %w", err)
	}

	return tempDir, nil
}

func GetOrDefault[T any](value *T, defaultValue T) T {
	if value == nil {
		return defaultValue
	}

	return *value
}

func Reference[T any](value T) *T {
	return &value
}

// ReferenceNonEmpty returns nil when value is empty so API enum fields are omitted
// instead of being sent as "" (servers reject empty enum strings).
func ReferenceNonEmpty[T ~string](value string) *T {
	if value == "" {
		return nil
	}

	v := T(value)

	return &v
}

func createProgressReporter(log *logger.Logger, reportProgress bool, label string) func(int) {
	return NewProgressReporter(log, reportProgress, label)
}

// NewProgressReporter prints "<label>: N%" on stderr every 10% when enabled.
func NewProgressReporter(log *logger.Logger, enabled bool, label string) func(int) {
	if !enabled {
		return func(int) {}
	}

	var lastPrintedPercent = -1

	return func(sentPercent int) {
		percent := sentPercent / 10 * 10

		if percent > lastPrintedPercent {
			lastPrintedPercent = percent

			log.StdErrf("%s: %d%%", label, percent)
		}
	}
}
