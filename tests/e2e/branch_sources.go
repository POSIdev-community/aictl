//go:build e2e

package e2e

import (
	"archive/zip"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func standHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 60 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // e2e stands often use self-signed certs
		},
	}
}

func standAccessToken(t *testing.T, stand Stand) string {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(stand.URL, "/")+"/api/auth/signin", nil)
	require.NoError(t, err)
	req.Header.Set("Access-Token", stand.Token)

	resp, err := standHTTPClient().Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, "signin: %s", string(body))

	var payload struct {
		AccessToken string `json:"accessToken"`
	}
	require.NoError(t, json.Unmarshal(body, &payload))
	require.NotEmpty(t, payload.AccessToken)
	return payload.AccessToken
}

func fetchBranchSourceNames(t *testing.T, stand Stand, projectID, branchID, accessToken string) ([]string, error) {
	t.Helper()

	rawURL := fmt.Sprintf("%s/api/store/%s/branches/%s/sources",
		strings.TrimRight(stand.URL, "/"), projectID, branchID)
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := standHTTPClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download branch sources %s: status %d: %s", rawURL, resp.StatusCode, string(body))
	}

	reader, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, fmt.Errorf("open downloaded sources zip: %w", err)
	}

	names := make([]string, 0, len(reader.File))
	for _, file := range reader.File {
		if strings.HasSuffix(file.Name, "/") {
			continue
		}
		names = append(names, file.Name)
	}
	return names, nil
}

func requireBranchFiles(t *testing.T, stand Stand, projectID, branchID string, wantContain, wantNotContain []string) {
	t.Helper()

	accessToken := standAccessToken(t, stand)
	deadline := time.Now().Add(30 * time.Second)
	var lastFiles []string
	var lastErr error

	for {
		files, err := fetchBranchSourceNames(t, stand, projectID, branchID, accessToken)
		if err == nil {
			lastFiles = files
			if filesMatchExpectations(files, wantContain, wantNotContain) {
				return
			}
			lastErr = fmt.Errorf("files %v do not match wantContain=%v wantNotContain=%v", files, wantContain, wantNotContain)
		} else {
			lastErr = err
		}

		if time.Now().After(deadline) {
			require.NoError(t, lastErr, "timeout waiting for branch sources; last files=%v", lastFiles)
			require.FailNow(t, "timeout waiting for branch sources", "last files=%v", lastFiles)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func filesMatchExpectations(files, wantContain, wantNotContain []string) bool {
	for _, want := range wantContain {
		if !containsPath(files, want) {
			return false
		}
	}
	for _, blocked := range wantNotContain {
		if containsPath(files, blocked) {
			return false
		}
	}
	return true
}

func containsPath(files []string, want string) bool {
	want = path.Clean(want)
	for _, file := range files {
		if path.Clean(file) == want {
			return true
		}
	}
	return false
}
