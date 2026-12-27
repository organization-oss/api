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

GET  /dashboards/{dashboard}/{collection}
GET  /dashboards/{dashboard}/{collection}/{id}
PUT  /dashboards/{dashboard}/{collection}/{id}
GET  /dashboards/{dashboard}/{collection}/{id}/events
POST /dashboards/{dashboard}/{collection}/{id}/events
```

Examples:

```text
GET  /dashboards/lists/tasks/cleaning
POST /dashboards/lists/tasks/cleaning/events
     {"kind":"completed","occurred_at":"2026-12-27T18:00:00Z","idempotency_key":"cleaning-2026-12-27"}
GET  /games/chess/players/me
POST /games/chess/players/me/events
     {"kind":"played","payload":{"result":"win"}}
```

`GET .../events` accepts an optional `?kind=` filter. Event creation is
idempotent per subject and `idempotency_key`. State is the latest JSON snapshot.
