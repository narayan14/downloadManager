package main

import (
	"encoding/json"
	"net/http"
)

func downloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	rawURL := r.URL.Query().Get("url")
	if rawURL == "" {
		http.Error(w, "no url provided", http.StatusBadRequest)
		return
	}

	fileName, err := fileNameFromURL(rawURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if fileName == "" {
		http.Error(w, "invalid file name in url", http.StatusBadRequest)
		return
	}

	if err := saveDownload(fileName, rawURL, "pending"); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	select {
	case downloadQueue <- rawURL:
	default:
		http.Error(w, "download queue is full", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{
		"filename": fileName,
		"status":   "pending",
	}); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

func listDownloads(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	downloadFiles, err := getAllDownloads()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(downloadFiles); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}
