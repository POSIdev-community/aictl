package integration

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/POSIdev-community/aictl/internal/adapter/ai/common"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_0"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_1"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_3"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_4"
	"github.com/POSIdev-community/aictl/internal/adapter/ai/v6_5"
	"github.com/POSIdev-community/aictl/internal/core/domain/config"
	"github.com/POSIdev-community/aictl/internal/core/domain/settings"
)

const (
	psAPIToken    = "api-token-for-tests"
	psProjectID   = "44444444-4444-4444-4444-444444444444"
	psGroupID     = "55555555-5555-5555-5555-555555555555"
	psGroupName   = "Semgrep"
	psProfileID   = "66666666-6666-6666-6666-666666666666"
	psProfileName = "corp-smtp"
	psDslPath     = "rules/go"
)

type projectSettingsClient interface {
	Initialize(ctx context.Context, cfg *config.Config) error
	ApplyProjectSettings(ctx context.Context, projectId uuid.UUID, s *settings.ScanSettings) error
	SetProjectSettings(ctx context.Context, projectId uuid.UUID, s *settings.ScanSettings) error
	GetDefaultSettings(ctx context.Context) (settings.ScanSettings, error)
	GetProjectSettings(ctx context.Context, projectId uuid.UUID) (settings.ScanSettings, error)
}

type projectSettingsVersion struct {
	name      string
	version   string
	newClient func(base *common.BaseClient) projectSettingsClient
}

var projectSettings6xVersions = []projectSettingsVersion{
	{name: "v6_0", version: "6.0.0.0", newClient: func(base *common.BaseClient) projectSettingsClient { return v6_0.NewAiClient(base) }},
	{name: "v6_1", version: "6.1.0.0", newClient: func(base *common.BaseClient) projectSettingsClient { return v6_1.NewAiClient(base) }},
	{name: "v6_3", version: "6.3.0.0", newClient: func(base *common.BaseClient) projectSettingsClient { return v6_3.NewAiClient(base) }},
	{name: "v6_4", version: "6.4.0.0", newClient: func(base *common.BaseClient) projectSettingsClient { return v6_4.NewAiClient(base) }},
	{name: "v6_5", version: "6.5.0.0", newClient: func(base *common.BaseClient) projectSettingsClient { return v6_5.NewAiClient(base) }},
}

func newProjectSettingsServer(t *testing.T, version string) *ProjectSettingsServer {
	t.Helper()

	return NewProjectSettingsServer(t, ProjectSettingsServerConfig{
		APIToken:     psAPIToken,
		Version:      version,
		ProjectID:    uuid.MustParse(psProjectID),
		PMGroups:     []StubPMGroup{{ID: uuid.MustParse(psGroupID), Name: psGroupName}},
		MailProfiles: []StubMailProfile{{ID: uuid.MustParse(psProfileID), Name: psProfileName}},
	})
}

func newProjectSettingsClient(t *testing.T, srv *ProjectSettingsServer, newClient func(base *common.BaseClient) projectSettingsClient) projectSettingsClient {
	t.Helper()

	client := newClient(common.NewBaseClient())
	require.NoError(t, client.Initialize(t.Context(), mustConfig(t, srv.URL, psAPIToken)))

	return client
}

func baseScanSettings() settings.ScanSettings {
	return settings.ScanSettings{
		ProjectName:        "ps-project",
		Languages:          []string{"Go"},
		SkipGitIgnoreFiles: true,
		GoSettings: settings.GoSettings{
			DownloadDependencies: false,
			DslRulesRelativePath: psDslPath,
		},
		ReportAfterScan: settings.ReportAfterScan{
			Enabled:         true,
			MailProfileId:   psProfileName,
			EmailRecipients: []string{"dev@example.com"},
		},
		ApplyAllPMRules: true,
		PmTaintSettings: settings.PmTaintSettings{PMGroups: []string{psGroupName}},
	}
}

// TestSetProjectSettings_V6x checks the PUT bodies produced by AIE 6.x adapters for the settings
// that used to be dropped: SkipGitIgnoreFiles, Go settings, mailing, black box and pm rules.
func TestSetProjectSettings_V6x(t *testing.T) {
	t.Parallel()

	projectID := uuid.MustParse(psProjectID)

	for _, ver := range projectSettings6xVersions {
		t.Run(ver.name, func(t *testing.T) {
			t.Parallel()

			t.Run("full_payload", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				s := baseScanSettings()
				s.BlackBoxEnabled = true
				s.BlackBoxSettings = settings.BlackBoxSettings{
					Site: "https://example.com",
					Authentication: &settings.BlackBoxAuthentication{
						Type: "Http",
						Http: &settings.BlackBoxHTTPAuth{Login: "user", Password: "pass", ValidationAddress: "https://example.com/me"},
					},
				}

				require.NoError(t, client.ApplyProjectSettings(t.Context(), projectID, &s))

				putSettings, putBlackBox, putRules, putAgents := srv.Snapshot()
				require.Len(t, putSettings, 1)
				require.Len(t, putBlackBox, 1)
				require.Len(t, putRules, 1)
				require.Len(t, putAgents, 1, "preferred agents PUT must be sent (200 empty is fine)")

				body := putSettings[0]
				require.Equal(t, true, jsonPath(t, body, "skipGitIgnoreFiles"))
				require.Equal(t, false, jsonPath(t, body, "goSettings", "downloadDependencies"))
				require.Equal(t, psDslPath, jsonPath(t, body, "goSettings", "dslRulesRelativePath"))
				require.Equal(t, true, jsonPath(t, body, "reportAfterScan", "enabled"))
				require.Equal(t, psProfileID, jsonPath(t, body, "reportAfterScan", "mailProfileId"),
					"mail profile name must be resolved to its id")
				require.Equal(t, []any{"dev@example.com"}, jsonPath(t, body, "reportAfterScan", "emailRecipients"))
				require.Equal(t, 1, srv.MailProfileCalls)

				bb := putBlackBox[0]
				require.Equal(t, true, jsonPath(t, bb, "isActive"))
				require.Equal(t, "https://example.com", jsonPath(t, bb, "site"))
				require.Equal(t, "Http", jsonPath(t, bb, "authentication", "type"))
				require.Equal(t, "user", jsonPath(t, bb, "authentication", "http", "login"))

				rules := putRules[0]
				require.Equal(t, true, jsonPath(t, rules, "applyAllPmRules"))
				require.Equal(t, []any{psGroupID}, jsonPath(t, rules, "pmGroupIds"))
				require.Equal(t, 1, srv.PMGroupsCalls)
			})

			t.Run("go_download_dependencies_true", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				s := baseScanSettings()
				s.SkipGitIgnoreFiles = false
				s.GoSettings.DownloadDependencies = true

				require.NoError(t, client.ApplyProjectSettings(t.Context(), projectID, &s))

				putSettings, _, _, _ := srv.Snapshot()
				require.Len(t, putSettings, 1)
				require.Equal(t, false, jsonPath(t, putSettings[0], "skipGitIgnoreFiles"))
				require.Equal(t, true, jsonPath(t, putSettings[0], "goSettings", "downloadDependencies"))
			})

			t.Run("black_box_disabled", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				s := baseScanSettings()
				s.BlackBoxEnabled = false

				require.NoError(t, client.ApplyProjectSettings(t.Context(), projectID, &s))

				_, putBlackBox, _, _ := srv.Snapshot()
				require.Len(t, putBlackBox, 1, "black box PUT is required to switch it off")
				require.Equal(t, false, jsonPath(t, putBlackBox[0], "isActive"))
				_, hasAuth := putBlackBox[0]["authentication"]
				require.False(t, hasAuth, "authentication must be omitted when not configured")
			})

			t.Run("black_box_enable_then_disable", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				on := baseScanSettings()
				on.BlackBoxEnabled = true
				on.BlackBoxSettings = settings.BlackBoxSettings{
					Site:           "https://example.com",
					Authentication: &settings.BlackBoxAuthentication{Type: "Http", Http: &settings.BlackBoxHTTPAuth{Login: "u", Password: "p"}},
				}
				require.NoError(t, client.ApplyProjectSettings(t.Context(), projectID, &on))

				off := baseScanSettings()
				require.NoError(t, client.ApplyProjectSettings(t.Context(), projectID, &off))

				_, putBlackBox, _, _ := srv.Snapshot()
				require.Len(t, putBlackBox, 2)
				require.Equal(t, true, jsonPath(t, putBlackBox[0], "isActive"))
				require.Equal(t, "Http", jsonPath(t, putBlackBox[0], "authentication", "type"))
				require.Equal(t, false, jsonPath(t, putBlackBox[1], "isActive"))
			})

			t.Run("apply_all_pm_rules_without_groups", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				s := baseScanSettings()
				s.ApplyAllPMRules = true
				s.PmTaintSettings.PMGroups = nil

				require.NoError(t, client.ApplyProjectSettings(t.Context(), projectID, &s))

				_, _, putRules, _ := srv.Snapshot()
				require.Len(t, putRules, 1)
				require.Equal(t, true, jsonPath(t, putRules[0], "applyAllPmRules"))
				require.Equal(t, []any{}, jsonPath(t, putRules[0], "pmGroupIds"))
			})

			t.Run("unknown_pm_group_fails", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				s := baseScanSettings()
				s.ApplyAllPMRules = false
				s.PmTaintSettings.PMGroups = []string{psGroupName, "no-such-group"}

				err := client.ApplyProjectSettings(t.Context(), projectID, &s)
				require.Error(t, err)
				require.ErrorContains(t, err, "no-such-group")

				putSettings, putBlackBox, putRules, _ := srv.Snapshot()
				require.Empty(t, putSettings, "settings must not be sent for an unknown group")
				require.Empty(t, putBlackBox, "blackbox must not be sent for an unknown group")
				require.Empty(t, putRules, "analysis rules must not be sent for an unknown group")
			})

			t.Run("unknown_mail_profile_fails", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				s := baseScanSettings()
				s.ReportAfterScan.MailProfileId = "no-such-profile"

				err := client.ApplyProjectSettings(t.Context(), projectID, &s)
				require.Error(t, err)
				require.ErrorContains(t, err, "no-such-profile")

				putSettings, _, _, _ := srv.Snapshot()
				require.Empty(t, putSettings, "settings must not be sent for an unknown mail profile")
			})

			t.Run("mail_profile_uuid_skips_lookup", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				s := baseScanSettings()
				s.ReportAfterScan.MailProfileId = psProfileID

				require.NoError(t, client.ApplyProjectSettings(t.Context(), projectID, &s))

				putSettings, _, _, _ := srv.Snapshot()
				require.Len(t, putSettings, 1)
				require.Equal(t, psProfileID, jsonPath(t, putSettings[0], "reportAfterScan", "mailProfileId"))
				require.Zero(t, srv.MailProfileCalls)
			})

			t.Run("core_set_skips_blackbox_and_analysis_rules", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				s := baseScanSettings()
				s.BlackBoxEnabled = true
				s.BlackBoxSettings.Site = "https://example.com"

				require.NoError(t, client.SetProjectSettings(t.Context(), projectID, &s))

				putSettings, putBlackBox, putRules, putAgents := srv.Snapshot()
				require.Len(t, putSettings, 1)
				require.Len(t, putAgents, 1)
				require.Empty(t, putBlackBox, "SetProjectSettings must not write blackbox")
				require.Empty(t, putRules, "SetProjectSettings must not write analysis rules")
				require.Zero(t, srv.PMGroupsCalls)
			})

			t.Run("reads_defaults_and_current", func(t *testing.T) {
				t.Parallel()

				srv := newProjectSettingsServer(t, ver.version)
				client := newProjectSettingsClient(t, srv, ver.newClient)

				defaults, err := client.GetDefaultSettings(t.Context())
				require.NoError(t, err)
				require.Equal(t, []string{"Go"}, defaults.Languages)
				require.True(t, defaults.WhiteBoxSettings.StaticCodeAnalysisEnabled)
				require.Equal(t, 1, srv.DefaultCalls)

				current, err := client.GetProjectSettings(t.Context(), projectID)
				require.NoError(t, err)
				require.Equal(t, settings.Priority("High"), current.Priority)
				require.False(t, current.PreferredAgentsSettings.PreferredAgentsOnly)
				require.Equal(t, 1, srv.ProjectGetCalls)
				require.Equal(t, 1, srv.PreferredGetCalls)
			})
		})
	}
}
