package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initDB(dbPath string) error {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return fmt.Errorf("open sqlite database: %w", err)
	}

	if err := createSchema(conn); err != nil {
		_ = conn.Close()
		return err
	}

	db = conn
	return nil
}

func createSchema(conn *sql.DB) error {
	query := `CREATE TABLE IF NOT EXISTS files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL,
    url TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL
)`

	if _, err := conn.Exec(query); err != nil {
		return fmt.Errorf("create files table: %w", err)
	}

	return nil
}

func closeDB() error {
	if db == nil {
		return nil
	}

	err := db.Close()
	db = nil
	return err
}

func saveDownload(filename string, url string, status string) error {
	_, err := db.Exec(
		"INSERT INTO files (filename, url, status, created_at) VALUES (?, ?, ?, ?)",
		filename,
		url,
		status,
		time.Now().UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert download: %w", err)
	}

	return nil
}

func updateStatus(url string, status string) error {
	result, err := db.Exec("UPDATE files SET status = ? WHERE url = ?", status, url)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("read rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("update status: no download found for url %q", url)
	}

	return nil
}

func getAllDownloads() ([]Download, error) {
	rows, err := db.Query("SELECT id, filename, url, status, created_at FROM files ORDER BY id ASC")
	if err != nil {
		return nil, fmt.Errorf("query downloads: %w", err)
	}
	defer rows.Close()

	var downloads []Download
	for rows.Next() {
		var d Download
		if err := rows.Scan(&d.ID, &d.Filename, &d.URL, &d.Status, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan download: %w", err)
		}
		downloads = append(downloads, d)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate downloads: %w", err)
	}

	return downloads, nil
}
