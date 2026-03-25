package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupTestState(t *testing.T) string {
	t.Helper()

	tempDir := t.TempDir()
	downloadDir = filepath.Join(tempDir, "downloads")
	downloadQueue = make(chan string, 100)
	httpClient = &http.Client{}

	if err := os.MkdirAll(downloadDir, os.ModePerm); err != nil {
		t.Fatalf("mkdir download dir: %v", err)
	}

	if err := initDB(filepath.Join(tempDir, "download.db")); err != nil {
		t.Fatalf("init db: %v", err)
	}

	t.Cleanup(func() {
		if err := closeDB(); err != nil {
			t.Fatalf("close db: %v", err)
		}
	})

	return tempDir
}

func TestDownloadHandlerQueuesAndPersistsDownload(t *testing.T) {
	setupTestState(t)

	req := httptest.NewRequest(http.MethodGet, "/download?url=https://example.com/archive.zip", nil)
	rec := httptest.NewRecorder()

	downloadHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	var resp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp["filename"] != "archive.zip" {
		t.Fatalf("filename = %q, want archive.zip", resp["filename"])
	}
	if resp["status"] != "pending" {
		t.Fatalf("status = %q, want pending", resp["status"])
	}

	select {
	case queuedURL := <-downloadQueue:
		if queuedURL != "https://example.com/archive.zip" {
			t.Fatalf("queued url = %q, want %q", queuedURL, "https://example.com/archive.zip")
		}
	default:
		t.Fatal("expected url in queue")
	}

	downloads, err := getAllDownloads()
	if err != nil {
		t.Fatalf("get downloads: %v", err)
	}
	if len(downloads) != 1 {
		t.Fatalf("download count = %d, want 1", len(downloads))
	}
	if downloads[0].ID == 0 {
		t.Fatal("expected non-zero database id")
	}
}

func TestListDownloadsReturnsStoredIDs(t *testing.T) {
	setupTestState(t)

	if err := saveDownload("one.txt", "https://example.com/one.txt", "pending"); err != nil {
		t.Fatalf("save first download: %v", err)
	}
	if err := saveDownload("two.txt", "https://example.com/two.txt", "done"); err != nil {
		t.Fatalf("save second download: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/downloads/", nil)
	rec := httptest.NewRecorder()

	listDownloads(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	var downloads []Download
	if err := json.Unmarshal(rec.Body.Bytes(), &downloads); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(downloads) != 2 {
		t.Fatalf("download count = %d, want 2", len(downloads))
	}
	if downloads[0].ID == 0 || downloads[1].ID == 0 {
		t.Fatal("expected ids to be populated")
	}
}

func TestDownloadFileSavesIntoDownloadsDirectoryAndUpdatesStatus(t *testing.T) {
	setupTestState(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("payload"))
	}))
	defer server.Close()

	targetURL := server.URL + "/file.txt"
	if err := saveDownload("file.txt", targetURL, "pending"); err != nil {
		t.Fatalf("save download: %v", err)
	}

	if err := downloadFile(targetURL); err != nil {
		t.Fatalf("download file: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(downloadDir, "file.txt"))
	if err != nil {
		t.Fatalf("read downloaded file: %v", err)
	}
	if string(data) != "payload" {
		t.Fatalf("file content = %q, want payload", string(data))
	}

	downloads, err := getAllDownloads()
	if err != nil {
		t.Fatalf("get downloads: %v", err)
	}
	if downloads[0].Status != "done" {
		t.Fatalf("status = %q, want done", downloads[0].Status)
	}
}

func TestDownloadFileMarksFailedAfterRetries(t *testing.T) {
	setupTestState(t)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing", http.StatusNotFound)
	}))
	defer server.Close()

	targetURL := server.URL + "/missing.txt"
	if err := saveDownload("missing.txt", targetURL, "pending"); err != nil {
		t.Fatalf("save download: %v", err)
	}

	originalRetry := maxRetry
	maxRetry = 1
	defer func() {
		maxRetry = originalRetry
	}()

	downloadWithRetry(targetURL)

	downloads, err := getAllDownloads()
	if err != nil {
		t.Fatalf("get downloads: %v", err)
	}
	if downloads[0].Status != "failed" {
		t.Fatalf("status = %q, want failed", downloads[0].Status)
	}

	_, err = os.Stat(filepath.Join(downloadDir, "missing.txt"))
	if !os.IsNotExist(err) {
		t.Fatalf("expected no downloaded file, got err=%v", err)
	}
}

func TestDownloadHandlerRejectsInvalidURLFilename(t *testing.T) {
	setupTestState(t)

	req := httptest.NewRequest(http.MethodGet, "/download?url=https://example.com/", nil)
	rec := httptest.NewRecorder()

	downloadHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status code = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if !strings.Contains(rec.Body.String(), "invalid file name") {
		t.Fatalf("unexpected body: %q", rec.Body.String())
	}
}
