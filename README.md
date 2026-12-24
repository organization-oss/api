# games-api

Shared backend for organization-oss games: player saves, scores, ratings, and
leaderboard snapshots. Static game pages only talk to this API via fetch.

## Layout

| Path | Holds |
| --- | --- |
| `cmd/api/` | Go HTTP server entrypoint |
| `internal/server/` | handlers and tests |
| `migrations/` | SQL schema |
| `docs/` | API notes, security, runbooks, task queue |

## Run locally

```bash
go test ./...
go run ./cmd/api
```

Docker Compose, Caddy rate-limit config, and ops scripts live in the central
`docker` and `shell` repositories.
