package integration

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/adapter/ai"
	"github.com/POSIdev-community/aictl/internal/core/domain/scan"
)

const (
	sarifProjectID = "11111111-1111-1111-1111-111111111111"
	sarifBranchID  = "22222222-2222-2222-2222-222222222222"
	sarifScanID    = "33333333-3333-3333-3333-333333333333"
	sarifPath      = "/api/projects/" + sarifProjectID + "/sarif"
	sarifReport    = `{"version":"2.1.0","runs":[]}`

	goodSarifBody = `{"branchId": "` + sarifBranchID + `", "scanResultId": "` + sarifScanID + `",
		"warnings": [{"errorCode": "SARIF_NO_IDENTITY_FIELDS", "details": {"missingIdentityCount": "2"}}]}`
	badSarifBody = `{"errorCode": "SARIF_INVALID_JSON", "details": {"line": "1", "position": "10"}}`
)

// TestAdapterImportSarif checks that the server version picks the client: only AIE 6.5+ reaches the SARIF endpoint.
func TestAdapterImportSarif(t *testing.T) {
	t.Parallel()

	const apiToken = "api-token-for-tests"

	tests := []struct {
		name      string
		version   string
		status    int
		body      string
		wantCalls int32
		wantErr   string
	}{
		{
			name:      "aie_6_5_accepted",
			version:   "6.5.0",
			status:    http.StatusOK,
			body:      goodSarifBody,
			wantCalls: 1,
		},
		{
			name:      "aie_6_5_rejected",
			version:   "6.5.0",
			status:    http.StatusBadRequest,
			body:      badSarifBody,
			wantCalls: 1,
			wantErr:   "SARIF_INVALID_JSON",
		},
		{
			name:    "aie_6_4_unsupported",
			version: "6.4.0",
			wantErr: scan.ErrSarifUnsupported,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			initSrv := NewInitServer(t, InitServerConfig{
				APIToken: apiToken,
				Version:  tt.version,
				Signin:   []Step{OKSignin("access-1", "refresh-1")},
				License:  []LicenseStep{LicenseOK()},
			})

			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != sarifPath {
					initSrv.Config.Handler.ServeHTTP(w, r)

					return
				}

				calls.Add(1)
				assert.Equal(t, "Bearer access-1", r.Header.Get("Authorization"))
				assert.Equal(t, sarifBranchID, r.FormValue("branchId"))

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			t.Cleanup(srv.Close)

			report := filepath.Join(t.TempDir(), "report.sarif")
			require.NoError(t, os.WriteFile(report, []byte(sarifReport), 0o600))

			adapter, err := ai.NewAdapter(mustConfig(t, srv.URL, apiToken))
			require.NoError(t, err)
			require.NoError(t, adapter.Initialize(t.Context()))

			result, err := adapter.ImportSarif(t.Context(), uuid.MustParse(sarifProjectID), uuid.MustParse(sarifBranchID), report)
			require.Equal(t, tt.wantCalls, calls.Load())

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)

				return
			}

			require.NoError(t, err)
			require.Equal(t, scan.SarifImportResult{
				BranchId:     uuid.MustParse(sarifBranchID),
				ScanResultId: uuid.MustParse(sarifScanID),
				Warnings: []scan.SarifImportWarning{
					{Code: "SARIF_NO_IDENTITY_FIELDS", Details: map[string]string{"missingIdentityCount": "2"}},
				},
			}, result)
		})
	}
}
