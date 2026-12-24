package integration

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

// SourcesUploadServer stubs auth + store upload endpoints and captures uploaded zip entries.
type SourcesUploadServer struct {
	*httptest.Server

	mu sync.Mutex

	branchID uuid.UUID

	UploadCalls int
	ZipNames    []string
	LastPath    string
}

// NewSourcesUploadServer starts a stub for CreateBranch/UpdateSources multipart uploads.
func NewSourcesUploadServer(t *testing.T) *SourcesUploadServer {
	t.Helper()

	s := &SourcesUploadServer{
		branchID: uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
	}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)

	return s
}

func (s *SourcesUploadServer) BranchID() uuid.UUID {
	return s.branchID
}

func (s *SourcesUploadServer) serve(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == SigninPath:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]string{
			"accessToken":  "access-token",
			"refreshToken": "refresh-token",
		})
	case r.Method == http.MethodGet && r.URL.Path == SignoutPath:
		w.WriteHeader(http.StatusOK)
	case r.Method == http.MethodPost && isCreateBranchArchivePath(r.URL.Path):
		s.captureUpload(w, r, true)
	case r.Method == http.MethodPost && isUploadBranchSourcesPath(r.URL.Path):
		s.captureUpload(w, r, false)
	default:
		http.NotFound(w, r)
	}
}

func isCreateBranchArchivePath(path string) bool {
	// /api/store/project/{projectId}/branches/archive
	return strings.HasPrefix(path, "/api/store/project/") && strings.HasSuffix(path, "/branches/archive")
}

func isUploadBranchSourcesPath(path string) bool {
	// /api/store/{projectId}/branches/{branchId}/sources
	if !strings.HasPrefix(path, "/api/store/") || !strings.HasSuffix(path, "/sources") {
		return false
	}
	if strings.Contains(path, "/project/") {
		return false
	}
	parts := strings.Split(strings.Trim(path, "/"), "/")
	// api store {projectId} branches {branchId} sources
	return len(parts) == 6 && parts[3] == "branches"
}

func (s *SourcesUploadServer) captureUpload(w http.ResponseWriter, r *http.Request, createBranch bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.UploadCalls++
	s.LastPath = r.URL.Path
	s.ZipNames = nil

	mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || !strings.HasPrefix(mediaType, "multipart/") {
		http.Error(w, "expected multipart", http.StatusBadRequest)
		return
	}

	reader := multipart.NewReader(r.Body, params["boundary"])
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		formName := part.FormName()
		if formName == "file" || formName == "files" {
			payload, err := io.ReadAll(part)
			_ = part.Close()
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			names, err := zipEntryNames(payload)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			s.ZipNames = names
			continue
		}
		_, _ = io.Copy(io.Discard, part)
		_ = part.Close()
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if createBranch {
		// Clients accept either JSON string UUID or raw UUID body.
		_, _ = w.Write([]byte(`"` + s.branchID.String() + `"`))
		return
	}
	_, _ = w.Write([]byte(`{}`))
}

func zipEntryNames(payload []byte) ([]string, error) {
	reader, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(reader.File))
	for _, file := range reader.File {
		names = append(names, file.Name)
	}
	return names, nil
}
