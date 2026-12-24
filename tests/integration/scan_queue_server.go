package integration

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

const scanQueueItemsPath = "/api/scanQueue/items"

// ScanQueueItemStep is one canned GET /api/scanQueue/items/{id} response.
type ScanQueueItemStep struct {
	Status    int
	ErrorCode string
	Body      string
}

// ScanQueueServer stubs sign-in and scan queue endpoints for GetScanItem tests.
type ScanQueueServer struct {
	*httptest.Server

	mu sync.Mutex

	itemID    uuid.UUID
	listJSON  string
	itemSteps []ScanQueueItemStep

	ListCalls int
	ItemCalls int
}

// NewScanQueueServer starts a stub. List returns an empty queue so GetScanItem falls back to get-by-id.
func NewScanQueueServer(t *testing.T, itemID uuid.UUID, itemSteps []ScanQueueItemStep) *ScanQueueServer {
	t.Helper()

	s := &ScanQueueServer{
		itemID:    itemID,
		listJSON:  "[]",
		itemSteps: append([]ScanQueueItemStep(nil), itemSteps...),
	}
	s.Server = httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(s.Close)

	return s
}

func (s *ScanQueueServer) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	switch {
	case r.URL.Path == SigninPath:
		writeAuthStep(w, OKSignin("access-1", "refresh-1"))
	case r.URL.Path == SignoutPath:
		w.WriteHeader(http.StatusOK)
	case r.Method == http.MethodGet && r.URL.Path == scanQueueItemsPath:
		s.ListCalls++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(s.listJSON))
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, scanQueueItemsPath+"/"):
		s.ItemCalls++
		s.writeItemStep(w, s.nextItemStepLocked())
	default:
		http.NotFound(w, r)
	}
}

func (s *ScanQueueServer) nextItemStepLocked() ScanQueueItemStep {
	if len(s.itemSteps) == 0 {
		return ScanQueueItemStep{Status: http.StatusInternalServerError}
	}

	step := s.itemSteps[0]
	s.itemSteps = s.itemSteps[1:]

	return step
}

func (s *ScanQueueServer) writeItemStep(w http.ResponseWriter, step ScanQueueItemStep) {
	status := step.Status
	if status == 0 {
		status = http.StatusOK
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if step.ErrorCode != "" {
		_, _ = fmt.Fprintf(w, `{"errorCode":"%s"}`, step.ErrorCode)

		return
	}
	if step.Body != "" {
		_, _ = w.Write([]byte(step.Body))

		return
	}
	_, _ = w.Write([]byte(`{}`))
}

func emptyScanResult() ScanQueueItemStep {
	return ScanQueueItemStep{Status: http.StatusBadRequest, ErrorCode: "EMPTY_SCAN_RESULT"}
}

func queueItemNotFound() ScanQueueItemStep {
	return ScanQueueItemStep{Status: http.StatusBadRequest, ErrorCode: "QUEUE_ITEM_NOT_FOUND"}
}

func queueItemAlreadyAssigned() ScanQueueItemStep {
	return ScanQueueItemStep{Status: http.StatusBadRequest, ErrorCode: "QUEUE_ITEM_ALREADY_ASSIGNED_TO_AGENT"}
}

func queueItemOK(itemID, scanID uuid.UUID) ScanQueueItemStep {
	body := fmt.Sprintf(
		`{"id":"%s","queueDateTime":"2026-01-02T03:04:05Z","scanObject":{"projectId":"11111111-1111-1111-1111-111111111111","projectName":"p","branchId":"22222222-2222-2222-2222-222222222222","branchName":"main"},"scanResultId":"%s","position":2,"manuallyMoved":false,"priority":"Medium"}`,
		itemID,
		scanID,
	)

	return ScanQueueItemStep{Status: http.StatusOK, Body: body}
}
