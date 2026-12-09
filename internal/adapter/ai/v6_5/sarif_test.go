package v6_5

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/core/domain/scan"
)

const (
	sarifProjectID = "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	sarifBranchID  = "11111111-1111-1111-1111-111111111111"
	sarifScanID    = "22222222-2222-2222-2222-222222222222"
	sarifPath      = "/api/projects/" + sarifProjectID + "/sarif"
	sarifReport    = `{"version":"2.1.0","runs":[]}`

	goodSarifBody = `{"branchId": "` + sarifBranchID + `", "scanResultId": "` + sarifScanID + `",
		"warnings": [{"errorCode": "SARIF_NO_IDENTITY_FIELDS", "details": {"missingIdentityCount": "3"}}]}`
)

func TestImportSarifSuccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		branchID uuid.UUID
	}{
		{name: "explicit_branch", branchID: uuid.MustParse(sarifBranchID)},
		{name: "server_picks_branch", branchID: uuid.Nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := newTestClient6x(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, sarifPath, r.URL.Path)

				f, hdr, err := r.FormFile("file")
				if !assert.NoError(t, err) {
					return
				}
				content, _ := io.ReadAll(f)
				assert.Equal(t, "report.sarif", hdr.Filename)
				assert.Equal(t, sarifReport, string(content))

				_, sent := r.MultipartForm.Value["branchId"]
				assert.Equal(t, tt.branchID != uuid.Nil, sent)
				if sent {
					assert.Equal(t, sarifBranchID, r.FormValue("branchId"))
				}

				writeJSON(w, http.StatusOK, goodSarifBody)
			}))

			result, err := client.ImportSarif(t.Context(), uuid.MustParse(sarifProjectID), tt.branchID, writeSarif(t))
			require.NoError(t, err)
			assert.Equal(t, scan.SarifImportResult{
				BranchId:     uuid.MustParse(sarifBranchID),
				ScanResultId: uuid.MustParse(sarifScanID),
				Warnings: []scan.SarifImportWarning{
					{Code: "SARIF_NO_IDENTITY_FIELDS", Details: map[string]string{"missingIdentityCount": "3"}},
				},
			}, result)
		})
	}
}

func TestImportSarifErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status int
		code   string
	}{
		{name: "invalid_report", status: http.StatusBadRequest, code: "SARIF_INVALID_JSON"},
		{name: "scan_in_progress", status: http.StatusConflict, code: "IMPORT_SCAN_IN_PROGRESS"},
		{name: "file_too_large", status: http.StatusRequestEntityTooLarge, code: "SARIF_FILE_TOO_LARGE"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := newTestClient6x(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				writeJSON(w, tt.status, `{"errorCode": "`+tt.code+`"}`)
			}))

			_, err := client.ImportSarif(t.Context(), uuid.MustParse(sarifProjectID), uuid.Nil, writeSarif(t))
			require.ErrorContains(t, err, tt.code)
		})
	}
}

func writeSarif(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "report.sarif")
	require.NoError(t, os.WriteFile(path, []byte(sarifReport), 0o600))

	return path
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}
