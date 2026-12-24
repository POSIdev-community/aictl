package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// UpdateSourcesBusyServer stubs init + project + queue/active scans + sources upload
// for update-sources busy-branch integration tests.
type UpdateSourcesBusyServer struct {
	*httptest.Server

	mu sync.Mutex

	projectID uuid.UUID
	branchID  uuid.UUID

	queueJSON    string
	activeJSON   string
	queueStatus  int
	activeStatus int

	UploadCalls int
	QueueCalls  int
	ActiveCalls int
}

type UpdateSourcesBusyServerConfig struct {
	ProjectID    uuid.UUID
	BranchID     uuid.UUID
	QueueJSON    string
	ActiveJSON   string
	QueueStatus  int
	ActiveStatus int
}

func NewUpdateSourcesBusyServer(t *testing.T, cfg UpdateSourcesBusyServerConfig) *UpdateSourcesBusyServer {
	t.Helper()

	s := &UpdateSourcesBusyServer{
		projectID:    cfg.ProjectID,
		branchID:     cfg.BranchID,
		queueJSON:    cfg.QueueJSON,
		activeJSON:   cfg.ActiveJSON,
		queueStatus:  cfg.QueueStatus,
		activeStatus: cfg.ActiveStatus,
	}
	if s.queueJSON == "" {
		s.queueJSON = "[]"
	}
	if s.activeJSON == "" {
		s.activeJSON = "[]"
	}
	if s.queueStatus == 0 {
		s.queueStatus = http.StatusOK
	}
	if s.activeStatus == 0 {
		s.activeStatus = http.StatusOK
	}

	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)

	return s
}

func (s *UpdateSourcesBusyServer) serve(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == SigninPath:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"accessToken":  "access-token",
			"refreshToken": "refresh-token",
		})
	case r.Method == http.MethodGet && r.URL.Path == SignoutPath:
		w.WriteHeader(http.StatusOK)
	case r.Method == http.MethodGet && r.URL.Path == VersionPath:
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte("6.5.0"))
	case r.Method == http.MethodGet && r.URL.Path == LicensePath:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"isValid": true})
	case r.Method == http.MethodGet && r.URL.Path == fmt.Sprintf("/api/projects/%s", s.projectID):
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":   s.projectID.String(),
			"name": "demo",
		})
	case r.Method == http.MethodGet && r.URL.Path == "/api/scanQueue/items":
		s.mu.Lock()
		s.QueueCalls++
		status := s.queueStatus
		body := s.queueJSON
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	case r.Method == http.MethodGet && r.URL.Path == "/api/projects/activeScans":
		s.mu.Lock()
		s.ActiveCalls++
		status := s.activeStatus
		body := s.activeJSON
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	case r.Method == http.MethodPost && isUploadBranchSourcesPath(r.URL.Path):
		s.mu.Lock()
		s.UploadCalls++
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	default:
		http.NotFound(w, r)
	}
}

func queueItemJSON(projectID, branchID, scanID uuid.UUID) string {
	return fmt.Sprintf(`[
  {
    "id": "%s",
    "manuallyMoved": false,
    "position": 1,
    "priority": "Medium",
    "queueDateTime": "2024-01-01T00:00:00Z",
    "scanObject": {
      "branchId": "%s",
      "branchName": "default",
      "projectId": "%s",
      "projectName": "demo"
    },
    "scanResultId": "%s"
  }
]`, uuid.NewString(), branchID, projectID, scanID)
}

func activeScanJSON(projectID, branchID, scanID uuid.UUID) string {
	return fmt.Sprintf(`[
  {
    "project": {"id": "%s", "name": "demo"},
    "branch": {"id": "%s", "name": "default"},
    "scanResultId": "%s",
    "progress": {"stage": "Scanning", "value": 10}
  }
]`, projectID, branchID, scanID)
}
