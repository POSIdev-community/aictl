package scan

import "github.com/google/uuid"

const ErrSarifUnsupported = "SARIF import is supported starting from AIE 6.5"

// SarifImportWarning is a non-fatal server remark about an accepted SARIF report.
type SarifImportWarning struct {
	Code    string
	Details map[string]string
}

// SarifImportResult is the server answer for an accepted SARIF report; the import itself runs asynchronously.
type SarifImportResult struct {
	BranchId     uuid.UUID
	ScanResultId uuid.UUID
	Warnings     []SarifImportWarning
}
