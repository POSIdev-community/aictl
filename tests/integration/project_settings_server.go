package integration

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

const (
	// PMGroupsPath lists pm groups.
	PMGroupsPath = "/api/configs/pmGroups"
	// MailProfilesLightPath lists mail profiles (id + name).
	MailProfilesLightPath = "/api/mailing/mailProfiles/light"
	// DefaultSettingsPath is used by AIE 6.0–6.2.
	DefaultSettingsPath = "/api/projects/defaultSettings"
	// DefaultSettingsSourceBasedPath is used by AIE ≥6.3.
	DefaultSettingsSourceBasedPath = "/api/projects/defaultSettings/SourceBased"
)

// StubPMGroup is a pm group served by ProjectSettingsServer.
type StubPMGroup struct {
	ID   uuid.UUID
	Name string
}

// StubMailProfile is a mail profile served by ProjectSettingsServer.
type StubMailProfile struct {
	ID   uuid.UUID
	Name string
}

// ProjectSettingsServerConfig configures a ProjectSettingsServer.
type ProjectSettingsServerConfig struct {
	APIToken     string
	Version      string
	ProjectID    uuid.UUID
	PMGroups     []StubPMGroup
	MailProfiles []StubMailProfile
}

// ProjectSettingsServer wraps InitServer and adds stubs for the "set project settings" endpoints.
// It captures the JSON bodies of the PUT requests.
type ProjectSettingsServer struct {
	*httptest.Server

	Init *InitServer

	mu sync.Mutex

	projectID uuid.UUID
	pmGroups  []StubPMGroup
	profiles  []StubMailProfile

	// Captured PUT bodies, decoded as generic JSON.
	Settings        []map[string]any
	BlackBox        []map[string]any
	AnalysisRules   []map[string]any
	PreferredAgents []map[string]any

	// Number of GET calls per stub path.
	PMGroupsCalls     int
	MailProfileCalls  int
	DefaultCalls      int
	ProjectGetCalls   int
	PreferredGetCalls int
}

// NewProjectSettingsServer starts the stub. Signin, version and license are handled by an embedded InitServer.
func NewProjectSettingsServer(t *testing.T, cfg ProjectSettingsServerConfig) *ProjectSettingsServer {
	t.Helper()

	s := &ProjectSettingsServer{
		projectID: cfg.ProjectID,
		pmGroups:  cfg.PMGroups,
		profiles:  cfg.MailProfiles,
		Init: NewInitServer(t, InitServerConfig{
			APIToken: cfg.APIToken,
			Version:  cfg.Version,
			Signin:   []Step{OKSignin("access-1", "refresh-1")},
			License:  []LicenseStep{LicenseOK()},
		}),
	}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)

	return s
}

func (s *ProjectSettingsServer) projectPath(suffix string) string {
	return "/api/projects/" + s.projectID.String() + suffix
}

func (s *ProjectSettingsServer) serve(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	s.mu.Lock()
	defer s.mu.Unlock()

	switch {
	case isDefaultSettingsPath(path) && r.Method == http.MethodGet:
		s.DefaultCalls++
		writeJSON(w, http.StatusOK, map[string]any{
			"languages":          []string{"Go"},
			"whiteBox":           map[string]any{"staticCodeAnalysisEnabled": true},
			"dotNetSettings":     map[string]any{},
			"goSettings":         map[string]any{},
			"javaScriptSettings": map[string]any{},
			"javaSettings":       map[string]any{},
			"phpSettings":        map[string]any{},
			"pmTaintSettings":    map[string]any{},
			"pythonSettings":     map[string]any{},
			"rubySettings":       map[string]any{},
			"scaSettings":        map[string]any{},
		})
	case path == s.projectPath("/settings") && r.Method == http.MethodGet:
		s.ProjectGetCalls++
		writeJSON(w, http.StatusOK, map[string]any{"projectName": "stub", "priority": "High"})
	case path == s.projectPath("/settings") && r.Method == http.MethodPut:
		s.Settings = append(s.Settings, readBody(r))
		w.WriteHeader(http.StatusNoContent)
	case path == s.projectPath("/preferredAgentsSettings") && r.Method == http.MethodGet:
		s.PreferredGetCalls++
		writeJSON(w, http.StatusOK, map[string]any{"preferredAgents": []string{}, "preferredAgentsOnly": false})
	case path == s.projectPath("/preferredAgentsSettings") && r.Method == http.MethodPut:
		s.PreferredAgents = append(s.PreferredAgents, readBody(r))
		w.WriteHeader(http.StatusOK)
	case path == s.projectPath("/blackBoxSettings") && r.Method == http.MethodPut:
		s.BlackBox = append(s.BlackBox, readBody(r))
		w.WriteHeader(http.StatusOK)
	case path == s.projectPath("/analysisRules") && r.Method == http.MethodPut:
		s.AnalysisRules = append(s.AnalysisRules, readBody(r))
		w.WriteHeader(http.StatusOK)
	case path == PMGroupsPath && r.Method == http.MethodGet:
		s.PMGroupsCalls++
		groups := make([]map[string]any, 0, len(s.pmGroups))
		for _, group := range s.pmGroups {
			groups = append(groups, map[string]any{
				"id":           group.ID.String(),
				"name":         group.Name,
				"rulesCount":   0,
				"modifiedDate": "2026-01-01T00:00:00Z",
				"modifiedBy":   map[string]any{},
			})
		}
		writeJSON(w, http.StatusOK, groups)
	case path == MailProfilesLightPath && r.Method == http.MethodGet:
		s.MailProfileCalls++
		profiles := make([]map[string]any, 0, len(s.profiles))
		for _, profile := range s.profiles {
			profiles = append(profiles, map[string]any{
				"id":                profile.ID.String(),
				"profileName":       profile.Name,
				"smtpServerAddress": "localhost",
			})
		}
		writeJSON(w, http.StatusOK, profiles)
	default:
		s.Init.Config.Handler.ServeHTTP(w, r)
	}
}

// Snapshot returns the number of captured PUT bodies per endpoint under the lock.
func (s *ProjectSettingsServer) Snapshot() (settings, blackBox, rules, agents []map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()

	return append([]map[string]any(nil), s.Settings...),
		append([]map[string]any(nil), s.BlackBox...),
		append([]map[string]any(nil), s.AnalysisRules...),
		append([]map[string]any(nil), s.PreferredAgents...)
}

// Reset drops captured PUT bodies.
func (s *ProjectSettingsServer) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Settings, s.BlackBox, s.AnalysisRules, s.PreferredAgents = nil, nil, nil, nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func readBody(r *http.Request) map[string]any {
	raw, _ := io.ReadAll(r.Body)
	out := map[string]any{}
	_ = json.Unmarshal(raw, &out)

	return out
}

func isDefaultSettingsPath(path string) bool {
	return path == DefaultSettingsPath || path == DefaultSettingsSourceBasedPath
}

// jsonPath walks nested JSON objects (maps) by keys and returns the value, failing the test when a key is missing.
func jsonPath(t *testing.T, doc map[string]any, keys ...string) any {
	t.Helper()

	var cur any = doc
	for _, key := range keys {
		m, ok := cur.(map[string]any)
		require.Truef(t, ok, "path %v: %v is not an object", keys, cur)
		cur, ok = m[key]
		require.Truef(t, ok, "path %v: key %q missing in %v", keys, key, m)
	}

	return cur
}
