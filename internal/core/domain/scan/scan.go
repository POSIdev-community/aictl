package scan

import (
	"time"

	"github.com/google/uuid"
)

type ImportKind string

const (
	ImportKindTriageTransfer ImportKind = "TriageTransfer"
	ImportKindSarif          ImportKind = "Sarif"
)

type FullScanReason string

const (
	FullScanReasonNone                                    FullScanReason = "None"
	FullScanReasonUserRequirement                         FullScanReason = "UserRequirement"
	FullScanReasonNoPreviousScan                          FullScanReason = "NoPreviousScan"
	FullScanReasonLegacyPreviousScan                      FullScanReason = "LegacyPreviousScan"
	FullScanReasonPreviousScanIsNotInDoneStatus           FullScanReason = "PreviousScanIsNotInDoneStatus"
	FullScanReasonPreviousScanWithoutStaticAnalyzers      FullScanReason = "PreviousScanWithoutStaticAnalyzers"
	FullScanReasonScanEnvironmentIsNotTheSame             FullScanReason = "ScanEnvironmentIsNotTheSame"
	FullScanReasonPreviousScanWithCriticalErrors          FullScanReason = "PreviousScanWithCriticalErrors"
	FullScanReasonPreviousScanWithIncrementBlockingErrors FullScanReason = "PreviousScanWithIncrementBlockingErrors"
	FullScanReasonIncompatibleScanSettings                FullScanReason = "IncompatibleScanSettings"
	FullScanReasonHasNewFiles                             FullScanReason = "HasNewFiles"
	FullScanReasonIgnoredFilesListHasChanged              FullScanReason = "IgnoredFilesListHasChanged"
	FullScanReasonSyncedFromPlugins                       FullScanReason = "SyncedFromPlugins"
	FullScanReasonPreviousScanIsSarifImported             FullScanReason = "PreviousScanIsSarifImported"
	FullScanReasonSarifIsImported                         FullScanReason = "SarifIsImported"
)

type Scan struct {
	Id             uuid.UUID
	SettingsId     uuid.UUID
	ScanDate       time.Time
	ScanLabel      string
	FullScanReason FullScanReason
	ImportKind     ImportKind
}

func NewScan(id, settingsId uuid.UUID, scanDate *time.Time, scanLabel *string) Scan {
	label := ""
	if scanLabel != nil {
		label = *scanLabel
	}

	date := time.Time{}
	if scanDate != nil {
		date = *scanDate
	}

	return Scan{
		Id:         id,
		SettingsId: settingsId,
		ScanDate:   date,
		ScanLabel:  label,
	}
}

func (s *Scan) WithFullScanReason(reason *string) *Scan {
	if s == nil || reason == nil || *reason == "" {
		return s
	}
	s.FullScanReason = FullScanReason(*reason)
	return s
}

func (s *Scan) WithImportKind(kind *string) *Scan {
	if s == nil || kind == nil || *kind == "" {
		return s
	}
	s.ImportKind = ImportKind(*kind)
	return s
}
