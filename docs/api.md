# API

- `GET /healthz` — liveness check
- `GET /v1/games` — registered games
- `POST /v1/players` — create anonymous player token (stub to implement)
- `GET/PUT /v1/games/{game}/save` — per-player JSONB save
- `POST /v1/games/{game}/scores` — submit score with idempotency key
- `GET /v1/games/{game}/leaderboard` — cached snapshot

Rate limiting is handled by Caddy in front of the API; writes also enforce
per-player limits and idempotency in the API.
