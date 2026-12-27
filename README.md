# database-api

Shared state and event backend for games and tools. One service, two
explicit backends: `/games/...` and `/tools/...`.

## Layout

| Path | Holds |
| --- | --- |
| `cmd/api/` | Go HTTP server entrypoint |
| `internal/server/` | shared router, state/event handlers, tests |
| `internal/games/` | reserved for game-specific validation |
| `internal/tools/` | reserved for tool-specific validation |
| `migrations/` | generic states/events SQL schema |
| `docs/` | API notes, security, runbooks, task queue |

## Run locally

```bash
go test ./...
go run ./cmd/api
```
