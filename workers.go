package main

import (
	"fmt"
	"io"
	"net/http"
	neturl "net/url"
	"os"
	"path"
	"path/filepath"
	"time"
)

var downloadQueue = make(chan string, 100)
var maxRetry = 3
var downloadDir = "downloads"
var workerCount = 5
var httpClient = &http.Client{Timeout: 30 * time.Second}

func startWorker() {
	for i := 0; i < workerCount; i++ {
		go worker(i)
	}
}

func worker(id int) {
	for rawURL := range downloadQueue {
		fmt.Printf("worker %d starting download for %s\n", id, rawURL)
		downloadWithRetry(rawURL)
	}
}

func downloadWithRetry(rawURL string) {
	for attempt := 1; attempt <= maxRetry; attempt++ {
		if err := downloadFile(rawURL); err == nil {
			return
		} else {
			fmt.Printf("download attempt %d/%d failed for %s: %v\n", attempt, maxRetry, rawURL, err)
		}

		time.Sleep(1 * time.Second)
	}

	if err := updateStatus(rawURL, "failed"); err != nil {
		fmt.Printf("failed to update status for %s: %v\n", rawURL, err)
	}
}

func downloadFile(rawURL string) error {
	fileName, err := fileNameFromURL(rawURL)
	if err != nil {
		return err
	}

	if err := updateStatus(rawURL, "downloading"); err != nil {
		return err
	}

	resp, err := httpClient.Get(rawURL)
	if err != nil {
		return fmt.Errorf("request download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	fullPath := filepath.Join(downloadDir, fileName)
	out, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("create file %s: %w", fullPath, err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Errorf("write file %s: %w", fullPath, err)
	}

	if err := updateStatus(rawURL, "done"); err != nil {
		return err
	}

	return nil
}

func fileNameFromURL(rawURL string) (string, error) {
	parsedURL, err := neturl.Parse(rawURL)
	if err != nil {
		return "", fmt.Errorf("invalid url %q: %w", rawURL, err)
	}

	fileName := path.Base(parsedURL.Path)
	if fileName == "." || fileName == "/" || fileName == "" {
		return "", fmt.Errorf("invalid file name in url")
	}

	return fileName, nil
}
