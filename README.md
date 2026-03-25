# downloadManager

Small Go HTTP service that accepts a file URL, stores a record in SQLite, and is intended to download files asynchronously.

## Status

This project is a small working prototype. It exposes an HTTP API, persists download metadata in SQLite, and processes downloads in background workers.

## Features

- `GET /download?url=<file-url>` adds a download record with `pending` status and queues it for background download.
- `GET /downloads/` returns stored download records as JSON.
- SQLite database is created automatically at `./download.db`.
- Downloaded files are saved under `./downloads`.

## Project Layout

- `main.go`: starts the HTTP server and registers routes.
- `handler.go`: HTTP handlers for enqueueing and listing downloads.
- `workers.go`: worker queue and download logic.
- `db.go`: SQLite setup and data access.
- `model.go`: `Download` response model.

## Requirements

- Go 1.26

## Run

```bash
go run .
```

The server listens on `http://localhost:8080`.

## API

### Queue a download

```bash
curl "http://localhost:8080/download?url=https://example.com/file.zip"
```

Current behavior:

- Stores the request in the `files` table with status `pending`.
- Pushes the URL into the in-memory queue.
- Background workers update the status to `downloading`, `done`, or `failed`.

### List downloads

```bash
curl "http://localhost:8080/downloads/"
```

Example response:

```json
[
  {
    "id": 0,
    "filename": "file.zip",
    "url": "https://example.com/file.zip",
    "status": "pending",
    "created_at": "2026-03-25T22:00:00Z"
  }
]
```

## Current Limitations

- Duplicate URLs are rejected because the database stores a unique row per URL.
- The worker pool size, retry count, and download directory are hard-coded.
- There is no cancellation, rate limiting, or progress reporting yet.
- The API is still minimal and does not expose per-download detail endpoints.

## Database

The service creates this table automatically:

- `files(id, filename, url, status, created_at)`

## Next Improvements

- Start workers during application boot.
- Add configurable worker count, retry policy, and storage paths.
- Return richer structured responses from the API.
- Add per-download lookup and deletion endpoints.
- Support cancellation and download progress tracking.
