package session

import (
	"context"

	"github.com/google/uuid"

	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/regexfilter"
	"github.com/POSIdev-community/aictl/internal/core/domain/report"
	"github.com/POSIdev-community/aictl/internal/core/domain/scafeeds"
	"github.com/POSIdev-community/aictl/internal/core/domain/scantype"
	"github.com/POSIdev-community/aictl/internal/core/domain/settings"
	"github.com/POSIdev-community/aictl/pkg/gitignore"
)

type exec0 interface {
	Execute(ctx context.Context) error
}

type wrap0 struct {
	ai    AISession
	inner exec0
}

func Wrap0(ai AISession, inner exec0) exec0 {
	return wrap0{ai: ai, inner: inner}
}

func (w wrap0) Execute(ctx context.Context) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx) })
}

type execFilterQuiet interface {
	Execute(ctx context.Context, filter regexfilter.RegexFilter, quiet bool) error
}

type wrapFilterQuiet struct {
	ai    AISession
	inner execFilterQuiet
}

func WrapFilterQuiet(ai AISession, inner execFilterQuiet) execFilterQuiet {
	return wrapFilterQuiet{ai: ai, inner: inner}
}

func (w wrapFilterQuiet) Execute(ctx context.Context, filter regexfilter.RegexFilter, quiet bool) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, filter, quiet) })
}

type execScans interface {
	Execute(ctx context.Context, filter regexfilter.RegexFilter, quiet bool, latest bool) error
}

type wrapScans struct {
	ai    AISession
	inner execScans
}

func WrapScans(ai AISession, inner execScans) execScans {
	return wrapScans{ai: ai, inner: inner}
}

func (w wrapScans) Execute(ctx context.Context, filter regexfilter.RegexFilter, quiet bool, latest bool) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, filter, quiet, latest) })
}

type execQuiet interface {
	Execute(ctx context.Context, quiet bool) error
}

type wrapQuiet struct {
	ai    AISession
	inner execQuiet
}

func WrapQuiet(ai AISession, inner execQuiet) execQuiet {
	return wrapQuiet{ai: ai, inner: inner}
}

func (w wrapQuiet) Execute(ctx context.Context, quiet bool) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, quiet) })
}

type execUUID interface {
	Execute(ctx context.Context, id uuid.UUID) error
}

type wrapUUID struct {
	ai    AISession
	inner execUUID
}

func WrapUUID(ai AISession, inner execUUID) execUUID {
	return wrapUUID{ai: ai, inner: inner}
}

func (w wrapUUID) Execute(ctx context.Context, id uuid.UUID) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, id) })
}

type execUUIDBool interface {
	Execute(ctx context.Context, id uuid.UUID, flag bool) error
}

type wrapUUIDBool struct {
	ai    AISession
	inner execUUIDBool
}

func WrapUUIDBool(ai AISession, inner execUUIDBool) execUUIDBool {
	return wrapUUIDBool{ai: ai, inner: inner}
}

func (w wrapUUIDBool) Execute(ctx context.Context, id uuid.UUID, flag bool) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, id, flag) })
}

type execUUIDPath interface {
	Execute(ctx context.Context, id uuid.UUID, path string) error
}

type wrapUUIDPath struct {
	ai    AISession
	inner execUUIDPath
}

func WrapUUIDPath(ai AISession, inner execUUIDPath) execUUIDPath {
	return wrapUUIDPath{ai: ai, inner: inner}
}

func (w wrapUUIDPath) Execute(ctx context.Context, id uuid.UUID, path string) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, id, path) })
}

type execPath interface {
	Execute(ctx context.Context, path string) error
}

type wrapPath struct {
	ai    AISession
	inner execPath
}

func WrapPath(ai AISession, inner execPath) execPath {
	return wrapPath{ai: ai, inner: inner}
}

func (w wrapPath) Execute(ctx context.Context, path string) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, path) })
}

type execBool interface {
	Execute(ctx context.Context, flag bool) error
}

type wrapBool struct {
	ai    AISession
	inner execBool
}

func WrapBool(ai AISession, inner execBool) execBool {
	return wrapBool{ai: ai, inner: inner}
}

func (w wrapBool) Execute(ctx context.Context, flag bool) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, flag) })
}

type execBytes interface {
	Execute(ctx context.Context, raw []byte) error
}

type wrapBytes struct {
	ai    AISession
	inner execBytes
}

func WrapBytes(ai AISession, inner execBytes) execBytes {
	return wrapBytes{ai: ai, inner: inner}
}

func (w wrapBytes) Execute(ctx context.Context, raw []byte) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, raw) })
}

type execSettingsPatch interface {
	Execute(ctx context.Context, patch settings.ProjectSettingsPatch) error
}

type wrapSettingsPatch struct {
	ai    AISession
	inner execSettingsPatch
}

func WrapSettingsPatch(ai AISession, inner execSettingsPatch) execSettingsPatch {
	return wrapSettingsPatch{ai: ai, inner: inner}
}

func (w wrapSettingsPatch) Execute(ctx context.Context, patch settings.ProjectSettingsPatch) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, patch) })
}

type execPolicies interface {
	Execute(ctx context.Context, policiesJSON []byte, check *bool) error
}

type wrapPolicies struct {
	ai    AISession
	inner execPolicies
}

func WrapPolicies(ai AISession, inner execPolicies) execPolicies {
	return wrapPolicies{ai: ai, inner: inner}
}

func (w wrapPolicies) Execute(ctx context.Context, policiesJSON []byte, check *bool) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, policiesJSON, check) })
}

type execString interface {
	Execute(ctx context.Context, value string) error
}

type wrapString struct {
	ai    AISession
	inner execString
}

func WrapString(ai AISession, inner execString) execString {
	return wrapString{ai: ai, inner: inner}
}

func (w wrapString) Execute(ctx context.Context, value string) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, value) })
}

type execCreateProject interface {
	Execute(ctx context.Context, projectName string, safe bool) error
}

type wrapCreateProject struct {
	ai    AISession
	inner execCreateProject
}

func WrapCreateProject(ai AISession, inner execCreateProject) execCreateProject {
	return wrapCreateProject{ai: ai, inner: inner}
}

func (w wrapCreateProject) Execute(ctx context.Context, projectName string, safe bool) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, projectName, safe) })
}

type execCreateSbomProject interface {
	Execute(ctx context.Context, projectName, sbomPath string, safe bool) error
}

type wrapCreateSbomProject struct {
	ai    AISession
	inner execCreateSbomProject
}

func WrapCreateSbomProject(ai AISession, inner execCreateSbomProject) execCreateSbomProject {
	return wrapCreateSbomProject{ai: ai, inner: inner}
}

func (w wrapCreateSbomProject) Execute(ctx context.Context, projectName, sbomPath string, safe bool) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, projectName, sbomPath, safe) })
}

type execCreateBranch interface {
	Execute(ctx context.Context, cfg *config.Config, branchName, scanTarget string, safe bool, filters gitignore.Filters, tempDir string) error
}

type wrapCreateBranch struct {
	ai    AISession
	inner execCreateBranch
}

func WrapCreateBranch(ai AISession, inner execCreateBranch) execCreateBranch {
	return wrapCreateBranch{ai: ai, inner: inner}
}

func (w wrapCreateBranch) Execute(ctx context.Context, cfg *config.Config, branchName, scanTarget string, safe bool, filters gitignore.Filters, tempDir string) error {
	return Do(ctx, w.ai, func() error {
		return w.inner.Execute(ctx, cfg, branchName, scanTarget, safe, filters, tempDir)
	})
}

type execUpdateSources interface {
	Execute(ctx context.Context, sourcePath string, filters gitignore.Filters, tempDir string, updateLanguages bool) error
}

type wrapUpdateSources struct {
	ai    AISession
	inner execUpdateSources
}

func WrapUpdateSources(ai AISession, inner execUpdateSources) execUpdateSources {
	return wrapUpdateSources{ai: ai, inner: inner}
}

func (w wrapUpdateSources) Execute(ctx context.Context, sourcePath string, filters gitignore.Filters, tempDir string, updateLanguages bool) error {
	return Do(ctx, w.ai, func() error {
		return w.inner.Execute(ctx, sourcePath, filters, tempDir, updateLanguages)
	})
}

type execPathVersion interface {
	Execute(ctx context.Context, path, version string) error
}

type wrapPathVersion struct {
	ai    AISession
	inner execPathVersion
}

func WrapPathVersion(ai AISession, inner execPathVersion) execPathVersion {
	return wrapPathVersion{ai: ai, inner: inner}
}

func (w wrapPathVersion) Execute(ctx context.Context, path, version string) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, path, version) })
}

type execScaFeeds interface {
	Execute(ctx context.Context, statuses []scafeeds.Status) error
}

type wrapScaFeeds struct {
	ai    AISession
	inner execScaFeeds
}

func WrapScaFeeds(ai AISession, inner execScaFeeds) execScaFeeds {
	return wrapScaFeeds{ai: ai, inner: inner}
}

func (w wrapScaFeeds) Execute(ctx context.Context, statuses []scafeeds.Status) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, statuses) })
}

type execScanStart interface {
	Execute(ctx context.Context, scanLabel string, scanType scantype.Type) error
}

type wrapScanStart struct {
	ai    AISession
	inner execScanStart
}

func WrapScanStart(ai AISession, inner execScanStart) execScanStart {
	return wrapScanStart{ai: ai, inner: inner}
}

func (w wrapScanStart) Execute(ctx context.Context, scanLabel string, scanType scantype.Type) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, scanLabel, scanType) })
}

type execSarif interface {
	Execute(ctx context.Context, sarifPath string, branchId uuid.UUID) error
}

type wrapSarif struct {
	ai    AISession
	inner execSarif
}

func WrapSarif(ai AISession, inner execSarif) execSarif {
	return wrapSarif{ai: ai, inner: inner}
}

func (w wrapSarif) Execute(ctx context.Context, sarifPath string, branchId uuid.UUID) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, sarifPath, branchId) })
}

type execUUIDs interface {
	Execute(ctx context.Context, ids []uuid.UUID) error
}

type wrapUUIDs struct {
	ai    AISession
	inner execUUIDs
}

func WrapUUIDs(ai AISession, inner execUUIDs) execUUIDs {
	return wrapUUIDs{ai: ai, inner: inner}
}

func (w wrapUUIDs) Execute(ctx context.Context, ids []uuid.UUID) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, ids) })
}

type execUUIDPtr interface {
	Execute(ctx context.Context, id *uuid.UUID) error
}

type wrapUUIDPtr struct {
	ai    AISession
	inner execUUIDPtr
}

func WrapUUIDPtr(ai AISession, inner execUUIDPtr) execUUIDPtr {
	return wrapUUIDPtr{ai: ai, inner: inner}
}

func (w wrapUUIDPtr) Execute(ctx context.Context, id *uuid.UUID) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, id) })
}

type execReportTemplates interface {
	Execute(ctx context.Context, filter regexfilter.RegexFilter, quiet bool, localization string) error
}

type wrapReportTemplates struct {
	ai    AISession
	inner execReportTemplates
}

func WrapReportTemplates(ai AISession, inner execReportTemplates) execReportTemplates {
	return wrapReportTemplates{ai: ai, inner: inner}
}

func (w wrapReportTemplates) Execute(ctx context.Context, filter regexfilter.RegexFilter, quiet bool, localization string) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, filter, quiet, localization) })
}

type execStatistic interface {
	Execute(ctx context.Context, scanId uuid.UUID, fullDestPath string, jsonOutput, withTriage bool) error
}

type wrapStatistic struct {
	ai    AISession
	inner execStatistic
}

func WrapStatistic(ai AISession, inner execStatistic) execStatistic {
	return wrapStatistic{ai: ai, inner: inner}
}

func (w wrapStatistic) Execute(ctx context.Context, scanId uuid.UUID, fullDestPath string, jsonOutput, withTriage bool) error {
	return Do(ctx, w.ai, func() error { return w.inner.Execute(ctx, scanId, fullDestPath, jsonOutput, withTriage) })
}

type execCustomReport interface {
	Execute(ctx context.Context, scanId uuid.UUID, customReportName string, fullDestPath string, includeComments, includeDFD, includeGlossary bool, l10n string, filters report.Filters) error
}

type wrapCustomReport struct {
	ai    AISession
	inner execCustomReport
}

func WrapCustomReport(ai AISession, inner execCustomReport) execCustomReport {
	return wrapCustomReport{ai: ai, inner: inner}
}

func (w wrapCustomReport) Execute(ctx context.Context, scanId uuid.UUID, customReportName string, fullDestPath string, includeComments, includeDFD, includeGlossary bool, l10n string, filters report.Filters) error {
	return Do(ctx, w.ai, func() error {
		return w.inner.Execute(ctx, scanId, customReportName, fullDestPath, includeComments, includeDFD, includeGlossary, l10n, filters)
	})
}

type execDefaultReport interface {
	Execute(ctx context.Context, scanId uuid.UUID, reportType report.ReportType, fullDestPath string, includeComments, includeDFD, includeGlossary bool, l10n string, filters report.Filters) error
}

type wrapDefaultReport struct {
	ai    AISession
	inner execDefaultReport
}

func WrapDefaultReport(ai AISession, inner execDefaultReport) execDefaultReport {
	return wrapDefaultReport{ai: ai, inner: inner}
}

func (w wrapDefaultReport) Execute(ctx context.Context, scanId uuid.UUID, reportType report.ReportType, fullDestPath string, includeComments, includeDFD, includeGlossary bool, l10n string, filters report.Filters) error {
	return Do(ctx, w.ai, func() error {
		return w.inner.Execute(ctx, scanId, reportType, fullDestPath, includeComments, includeDFD, includeGlossary, l10n, filters)
	})
}
