package v6_5

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/core/apperror"
	"github.com/POSIdev-community/aictl/internal/core/domain/scan"
	clientai "github.com/POSIdev-community/aictl/pkg/clientai/v6_5"
)

const sarifBody = `{"version":"2.1.0","runs":[]}`

func writeSarif(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "report.sarif")
	require.NoError(t, os.WriteFile(path, []byte(sarifBody), 0o600))

	return path
}

func writeAPIError(w http.ResponseWriter, status int, code clientai.ApiErrorType) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(clientai.ApiErrorModel{ErrorCode: &code})
}

func TestImportSarifSuccess(t *testing.T) {
	t.Parallel()

	projectID := uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	branchID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	scanID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	client := newTestClient6x(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/projects/"+projectID.String()+"/sarif", r.URL.Path)
		require.NoError(t, r.ParseMultipartForm(1<<20))
		assert.Equal(t, branchID.String(), r.FormValue("branchId"))

		f, hdr, err := r.FormFile("file")
		require.NoError(t, err)
		content, _ := io.ReadAll(f)
		assert.Equal(t, "report.sarif", hdr.Filename)
		assert.Equal(t, sarifBody, string(content))

		code := clientai.ApiErrorTypeSARIFNOIDENTITYFIELDS
		count := "3"
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(clientai.SarifImportResultModel{
			BranchId:     &branchID,
			ScanResultId: &scanID,
			Warnings: &[]clientai.SarifImportWarningModel{
				{ErrorCode: &code, Details: &map[string]*string{"missingIdentityCount": &count}},
			},
		})
	}))

	result, err := client.ImportSarif(t.Context(), projectID, branchID, writeSarif(t))
	require.NoError(t, err)
	assert.Equal(t, scan.SarifImportResult{
		BranchId:     branchID,
		ScanResultId: scanID,
		Warnings: []scan.SarifImportWarning{
			{Code: "SARIF_NO_IDENTITY_FIELDS", Details: map[string]string{"missingIdentityCount": "3"}},
		},
	}, result)
}

func TestImportSarifWithoutBranchOmitsField(t *testing.T) {
	t.Parallel()

	scanID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	client := newTestClient6x(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, r.ParseMultipartForm(1<<20))
		_, ok := r.MultipartForm.Value["branchId"]
		assert.False(t, ok)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(clientai.SarifImportResultModel{ScanResultId: &scanID})
	}))

	result, err := client.ImportSarif(t.Context(), uuid.New(), uuid.Nil, writeSarif(t))
	require.NoError(t, err)
	assert.Equal(t, scanID, result.ScanResultId)
	assert.Empty(t, result.Warnings)
}

func TestImportSarifErrors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		status int
		code   clientai.ApiErrorType
		check  func(t *testing.T, err error)
	}{
		{
			name:   "invalid report",
			status: http.StatusBadRequest,
			code:   clientai.ApiErrorTypeSARIFINVALIDJSON,
			check: func(t *testing.T, err error) {
				assert.True(t, apperror.IsApiErrorCode(err, string(clientai.ApiErrorTypeSARIFINVALIDJSON)))
			},
		},
		{
			name:   "scan in progress",
			status: http.StatusConflict,
			code:   clientai.ApiErrorTypeIMPORTSCANINPROGRESS,
			check: func(t *testing.T, err error) {
				assert.Contains(t, err.Error(), "IMPORT_SCAN_IN_PROGRESS")
			},
		},
		{
			name:   "file too large",
			status: http.StatusRequestEntityTooLarge,
			code:   clientai.ApiErrorTypeSARIFFILETOOLARGE,
			check: func(t *testing.T, err error) {
				assert.Contains(t, err.Error(), "SARIF_FILE_TOO_LARGE")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := newTestClient6x(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				writeAPIError(w, tc.status, tc.code)
			}))

			_, err := client.ImportSarif(t.Context(), uuid.New(), uuid.Nil, writeSarif(t))
			require.Error(t, err)
			tc.check(t, err)
		})
	}
}
