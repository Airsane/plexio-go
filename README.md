# Plexio Go

Plexio Go is a self-hosted Stremio addon that connects Plex libraries to Stremio. It preserves the original Plexio addon URL and JSON contract while providing a typed Go backend with safer validation, timeouts, graceful shutdown, health endpoints and cache fallback.

## Features

- Direct Play and Plex HLS transcoding streams
- Optional lower-quality transcodes
- External Plex subtitles
- Plex TV redirect streams
- Plex library catalogues with search and sorting
- IMDB-to-Plex matching, including series episodes
- Memory cache by default, optional Redis cache with memory fallback
- `/healthz` and `/readyz` endpoints

## Run with Docker

```bash
docker run -d -p 7777:80 ghcr.io/airsane/plexio-go:latest
```

The addon is available at `http://localhost:7777/`.

## Configuration

Supported environment variables:

- `CORS_ORIGIN_REGEX` — allowed origins
- `PLEX_REQUESTS_TIMEOUT` — Plex request timeout in seconds, default `20`
- `CACHE_TYPE` — `memory` or `redis`, default `memory`
- `REDIS_URL` — Redis URL, default `redis://redis:6399/0`
- `PLEX_MATCHING_TOKEN` — optional token used for Plex metadata matching
- `LISTEN_ADDR` — HTTP bind address, default `:80`
- `STATIC_DIR` — directory containing the built frontend

## Local development

```bash
docker compose up --build
```

Backend tests and checks:

```bash
GOEXPERIMENT=none GOCACHE=/tmp/plexio-go-cache go test ./...
GOEXPERIMENT=none GOCACHE=/tmp/plexio-go-cache go vet ./...
```

## Inspiration

This project is a Go reimplementation of [Plexio](https://github.com/Airsane/plexio), whose original implementation served as the inspiration and reference for API compatibility. Many thanks to the original project and its contributors.

Plexio is independent and is not affiliated with Plex or Stremio.
