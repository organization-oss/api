# API

No version prefix and no generic `apps` layer. One service exposes two
domain backends with the same resource shape.

```text
GET /healthz
GET /games
GET /dashboards

GET  /games/{game}/{collection}
GET  /games/{game}/{collection}/{id}
PUT  /games/{game}/{collection}/{id}
GET  /games/{game}/{collection}/{id}/events
POST /games/{game}/{collection}/{id}/events

GET  /tools/{dashboard}/{collection}
GET  /tools/{dashboard}/{collection}/{id}
PUT  /tools/{dashboard}/{collection}/{id}
GET  /tools/{dashboard}/{collection}/{id}/events
POST /tools/{dashboard}/{collection}/{id}/events
```

Examples:

```text
GET  /tools/lists/tasks/cleaning
POST /tools/lists/tasks/cleaning/events
     {"kind":"completed","occurred_at":"2026-12-27T18:00:00Z","idempotency_key":"cleaning-2026-12-27"}
GET  /games/chess/players/me
POST /games/chess/players/me/events
     {"kind":"played","payload":{"result":"win"}}
```

`GET .../events` accepts an optional `?kind=` filter. Event creation is
idempotent per subject and `idempotency_key`. State is the latest JSON snapshot.
