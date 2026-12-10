//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

const (
	e2ePMGroupName    = "aictl-e2e-pm"
	e2eMailProfile    = "aictl-e2e-mail"
	e2eMailRecipient  = "aictl-e2e@example.com"
	e2eDslRulesPath   = "rules/aictl-e2e"
	e2eBlackBoxSite   = "https://example.com"
	e2eBlackBoxLogin  = "aictl-e2e"
	e2eBlackBoxModule = "BlackBox"
)

// settingsMappingRefs are the names of the PM group / mail profile used on a stand (empty = unavailable).
type settingsMappingRefs struct {
	PMGroup     string
	MailProfile string
	// NoBlackBoxAuth drops BlackBox Http authentication (stand cannot store secrets).
	NoBlackBoxAuth bool
}

// TestSetProjectSettingsMapping checks that `set project settings` really persists the settings that used to be
// dropped by the adapters: SkipGitIgnoreFiles, Go settings, PM rules/groups, report-after-scan mailing and BlackBox
// (enable with Http authentication, then disable). The result is read back via `get project aiproj`.
//
// The PM group `aictl-e2e-pm` and the mail profile `aictl-e2e-mail` are created on the stand when missing and are
// left in place afterwards (they are cheap, idempotent and shared between runs).
func TestSetProjectSettingsMapping(t *testing.T) {
	configPath, err := ConfigPath()
	if err != nil {
		t.Fatalf("config path: %v", err)
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Skip("e2e: create tests/e2e/stands.local.yaml (task e2e-config)")
	}

	stands, err := LoadStands(configPath)
	if err != nil {
		t.Skipf("e2e: %v", err)
	}

	root, err := RepoRoot()
	require.NoError(t, err)

	aictlBin, err := ResolveAictlBin(root)
	require.NoError(t, err, "build aictl for e2e")

	fixturesDir := filepath.Join(root, "tests", "e2e", "fixtures")

	for _, standName := range OrderedStandNames(stands) {
		stand := stands[standName]

		t.Run("AIE_"+standName, func(t *testing.T) {
			t.Parallel()

			workDir := t.TempDir()
			xdgConfig := filepath.Join(workDir, "xdg-config")
			require.NoError(t, os.MkdirAll(xdgConfig, 0o755))
			env := []string{"XDG_CONFIG_HOME=" + xdgConfig}

			RequireStandServerVersion(t, aictlBin, stand, standName, env)

			aiprojVersion, err := stand.ResolveAiprojVersion(standName)
			require.NoError(t, err)

			run := func(args ...string) string {
				return RunAictl(t, aictlBin, stand, env, args...)
			}

			// Prerequisites: create PM group / mail profile under admin user login (same as agent-token remake).
			adminLogin, adminPassword := requireStandAdmin(t, standName, stand)
			adminToken := standUserAccessToken(t, stand, adminLogin, adminPassword)
			refs := settingsMappingRefs{
				PMGroup:     ensurePMGroup(t, stand, adminToken, e2ePMGroupName),
				MailProfile: ensureMailProfile(t, stand, adminToken, e2eMailProfile),
			}

			projectName := fmt.Sprintf("aictl-e2e-settings-%s-%s", standName, uuid.NewString())
			projectID := run("create", "project", projectName, "--safe")
			assertUUID(t, projectID)
			t.Cleanup(func() {
				_, _ = runAictl(t, aictlBin, stand, env, "delete", "projects", projectID)
			})

			fixture := AiprojFixturePath(fixturesDir, aiprojVersion)

			// Step 1: everything on, BlackBox enabled with Http authentication.
			onPath := filepath.Join(workDir, "aiproj-on.json")
			writeSettingsMappingAiproj(t, fixture, onPath, aiprojVersion, projectName, refs, true)
			res, err := runAictl(t, aictlBin, stand, env, "set", "project", "settings", "-p", projectID, "-f", onPath)
			if err != nil && strings.Contains(res.Stderr, "store secret") {
				// The stand's secret storage is broken (server-side 500), so Http credentials cannot be saved.
				t.Logf("stand cannot store BlackBox credentials; retrying without Http authentication: %s", res.Stderr)
				refs.NoBlackBoxAuth = true
				writeSettingsMappingAiproj(t, fixture, onPath, aiprojVersion, projectName, refs, true)
				res, err = runAictl(t, aictlBin, stand, env, "set", "project", "settings", "-p", projectID, "-f", onPath)
			}
			require.NoError(t, err, "set project settings\nstderr:\n%s", res.Stderr)

			onOut := filepath.Join(workDir, "aiproj-on-out.json")
			run("get", "project", "aiproj", "-p", projectID, "-o", onOut)
			on := readJSONFile(t, onOut)

			require.Equal(t, true, boolAt(on, "SkipGitIgnoreFiles"), "SkipGitIgnoreFiles")
			require.Equal(t, false, boolAt(on, "GoSettings", "DownloadDependencies"), "GoSettings.DownloadDependencies")
			require.Equal(t, e2eDslRulesPath, stringAt(on, "GoSettings", "DslRulesRelativePath"), "GoSettings.DslRulesRelativePath")
			require.Equal(t, true, boolAt(on, "ApplyAllPMRules"), "ApplyAllPMRules")
			require.Contains(t, stringsAt(on, "PmTaintSettings", "PMGroups"), refs.PMGroup, "PmTaintSettings.PMGroups")
			require.Equal(t, true, boolAt(on, "MailingProjectSettings", "Enabled"), "MailingProjectSettings.Enabled")
			require.Equal(t, refs.MailProfile, stringAt(on, "MailingProjectSettings", "MailProfileName"), "MailingProjectSettings.MailProfileName")
			require.Contains(t, stringsAt(on, "MailingProjectSettings", "EmailRecipients"), e2eMailRecipient, "MailingProjectSettings.EmailRecipients")
			require.Contains(t, stringsAt(on, "ScanModules"), e2eBlackBoxModule, "ScanModules must contain BlackBox")
			if !refs.NoBlackBoxAuth {
				require.Equal(t, "Http", stringAt(on, "BlackBoxSettings", "Authentication", "Type"), "BlackBoxSettings.Authentication.Type")
			}
			require.Equal(t, e2eBlackBoxSite, stringAt(on, "BlackBoxSettings", "Site"), "BlackBoxSettings.Site")

			// Step 2: same settings without BlackBox — it must be switched off, the rest must stay.
			offPath := filepath.Join(workDir, "aiproj-off.json")
			writeSettingsMappingAiproj(t, fixture, offPath, aiprojVersion, projectName, refs, false)
			run("set", "project", "settings", "-p", projectID, "-f", offPath)

			offOut := filepath.Join(workDir, "aiproj-off-out.json")
			run("get", "project", "aiproj", "-p", projectID, "-o", offOut)
			off := readJSONFile(t, offOut)

			require.NotContains(t, stringsAt(off, "ScanModules"), e2eBlackBoxModule, "BlackBox must be disabled")
			require.Equal(t, true, boolAt(off, "SkipGitIgnoreFiles"), "SkipGitIgnoreFiles after disabling BlackBox")
			require.Equal(t, e2eDslRulesPath, stringAt(off, "GoSettings", "DslRulesRelativePath"), "GoSettings.DslRulesRelativePath after disabling BlackBox")
			require.Contains(t, stringsAt(off, "PmTaintSettings", "PMGroups"), refs.PMGroup, "PMGroups after disabling BlackBox")
			require.Equal(t, refs.MailProfile, stringAt(off, "MailingProjectSettings", "MailProfileName"), "MailProfileName after disabling BlackBox")
		})
	}
}

// writeSettingsMappingAiproj writes an aiproj based on the stand fixture with all the mapped settings filled in.
func writeSettingsMappingAiproj(t *testing.T, src, dst, aiprojVersion, projectName string, refs settingsMappingRefs, blackBox bool) {
	t.Helper()

	doc := readJSONFile(t, src)
	doc["Version"] = aiprojVersion
	doc["ProjectName"] = projectName
	doc["SkipGitIgnoreFiles"] = true
	doc["ApplyAllPMRules"] = true
	doc["GoSettings"] = map[string]any{
		"DownloadDependencies": false,
		"DslRulesRelativePath": e2eDslRulesPath,
	}
	doc["PmTaintSettings"] = map[string]any{"PMGroups": []string{refs.PMGroup}}
	doc["MailingProjectSettings"] = map[string]any{
		"Enabled":         true,
		"MailProfileName": refs.MailProfile,
		"EmailRecipients": []string{e2eMailRecipient},
	}

	languages := stringsAt(doc, "ProgrammingLanguages")
	if !containsString(languages, "Go") {
		languages = append(languages, "Go")
	}
	doc["ProgrammingLanguages"] = languages

	modules := make([]string, 0, len(stringsAt(doc, "ScanModules"))+1)
	for _, module := range stringsAt(doc, "ScanModules") {
		if module != e2eBlackBoxModule {
			modules = append(modules, module)
		}
	}

	delete(doc, "BlackBoxSettings")
	if blackBox {
		modules = append(modules, e2eBlackBoxModule)
		blackBoxSettings := map[string]any{"Site": e2eBlackBoxSite}
		if !refs.NoBlackBoxAuth {
			blackBoxSettings["Authentication"] = map[string]any{
				"Type": "Http",
				"Http": map[string]any{
					"Login":             e2eBlackBoxLogin,
					"Password":          "aictl-e2e-password",
					"ValidationAddress": e2eBlackBoxSite + "/me",
				},
			}
		}
		doc["BlackBoxSettings"] = blackBoxSettings
	}
	doc["ScanModules"] = modules

	out, err := json.MarshalIndent(doc, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(dst, out, 0o644))
}

// ensurePMGroup creates the PM group when missing and returns its name. Hard-fails if the group cannot be ensured.
func ensurePMGroup(t *testing.T, stand Stand, accessToken, name string) string {
	t.Helper()

	const path = "/api/configs/pmGroups"

	list := func() []string {
		status, body := standRequest(t, stand, accessToken, http.MethodGet, path, nil)
		require.Equal(t, http.StatusOK, status, "GET %s: %s", path, body)

		var groups []struct {
			Name string `json:"name"`
		}
		require.NoError(t, json.Unmarshal(body, &groups), "parse pm groups: %s", body)

		names := make([]string, 0, len(groups))
		for _, group := range groups {
			names = append(names, group.Name)
		}

		return names
	}

	return ensureNamed(t, name, "pm group", list, func() (int, []byte) {
		return standRequest(t, stand, accessToken, http.MethodPost, path,
			map[string]any{"name": name, "rules": []string{}})
	})
}

// ensureNamed returns name when it exists or was created. Concurrent create races are tolerated when the name appears after a failed POST.
func ensureNamed(t *testing.T, name, kind string, list func() []string, create func() (int, []byte)) string {
	t.Helper()

	if containsString(list(), name) {
		return name
	}

	status, body := create()
	if status < 300 {
		require.Contains(t, list(), name, "%s %q must exist after creation", kind, name)

		return name
	}

	// Another run may have created it in the meantime.
	if containsString(list(), name) {
		return name
	}

	require.FailNowf(t, "ensure "+kind, "create %s %q failed with status %d: %s", kind, name, status, body)

	return ""
}

// requireStandAdmin returns admin_login/admin_password from the stand config. No defaults — missing values fail the test.
func requireStandAdmin(t *testing.T, standName string, stand Stand) (login, password string) {
	t.Helper()

	login = strings.TrimSpace(stand.AdminLogin)
	password = strings.TrimSpace(stand.AdminPassword)
	require.NotEmpty(t, login, "stand %q: admin_login is required for settings mapping e2e", standName)
	require.NotEmpty(t, password, "stand %q: admin_password is required for settings mapping e2e", standName)
	require.NotEqual(t, "<admin_login>", login, "stand %q: admin_login is not configured", standName)
	require.NotEqual(t, "<admin_password>", password, "stand %q: admin_password is not configured", standName)

	return login, password
}

// standUserAccessToken logs in via POST /api/auth/userLogin?scopeType=Web (admin user/password).
func standUserAccessToken(t *testing.T, stand Stand, login, password string) string {
	t.Helper()

	payload, err := json.Marshal(map[string]string{
		"login":    login,
		"password": password,
	})
	require.NoError(t, err)

	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(stand.URL, "/")+"/api/auth/userLogin?scopeType=Web", bytes.NewReader(payload))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := standHTTPClient().Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, "userLogin %s: %s", login, body)

	var result struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &result), "parse userLogin: %s", body)
	require.NotEmpty(t, result.AccessToken)

	return result.AccessToken
}

// ensureMailProfile creates the mail profile when missing and returns its name. Hard-fails if it cannot be ensured.
func ensureMailProfile(t *testing.T, stand Stand, accessToken, name string) string {
	t.Helper()

	const lightPath = "/api/mailing/mailProfiles/light"
	const createPath = "/api/mailing/mailProfiles"

	list := func() []string {
		status, body := standRequest(t, stand, accessToken, http.MethodGet, lightPath, nil)
		require.Equal(t, http.StatusOK, status, "GET %s: %s", lightPath, body)

		var profiles []struct {
			ProfileName string `json:"profileName"`
		}
		require.NoError(t, json.Unmarshal(body, &profiles), "parse mail profiles: %s", body)

		names := make([]string, 0, len(profiles))
		for _, profile := range profiles {
			names = append(names, profile.ProfileName)
		}

		return names
	}

	return ensureNamed(t, name, "mail profile", list, func() (int, []byte) {
		return standRequest(t, stand, accessToken, http.MethodPost, createPath, map[string]any{
			"profileName":               name,
			"smtpServerAddress":         "localhost",
			"port":                      25,
			"senderEmail":               e2eMailRecipient,
			"subject":                   "aictl e2e",
			"enableSsl":                 false,
			"compressReport":            false,
			"considerCertificateErrors": false,
			"authentication":            map[string]any{"isAuthRequired": false},
		})
	})
}

// standRequest sends an authorized JSON request to the stand and returns status and raw body.
func standRequest(t *testing.T, stand Stand, accessToken, method, path string, payload any) (int, []byte) {
	t.Helper()

	var reader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		require.NoError(t, err)
		reader = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, strings.TrimRight(stand.URL, "/")+path, reader)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := standHTTPClient().Do(req)
	require.NoError(t, err, "%s %s", method, path)
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	return resp.StatusCode, body
}

func readJSONFile(t *testing.T, path string) map[string]any {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err, "read %s", path)

	var doc map[string]any
	require.NoError(t, json.Unmarshal(data, &doc), "parse %s: %s", path, data)

	return doc
}

// valueAt walks nested JSON objects by keys. Missing keys yield nil.
func valueAt(doc map[string]any, keys ...string) any {
	var cur any = doc
	for _, key := range keys {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = m[key]
	}

	return cur
}

// boolAt returns a boolean field; an absent field counts as false (servers omit defaults).
func boolAt(doc map[string]any, keys ...string) bool {
	v, _ := valueAt(doc, keys...).(bool)

	return v
}

func stringAt(doc map[string]any, keys ...string) string {
	v, _ := valueAt(doc, keys...).(string)

	return v
}

func stringsAt(doc map[string]any, keys ...string) []string {
	items, _ := valueAt(doc, keys...).([]any)
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}

	return out
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}

	return false
}
