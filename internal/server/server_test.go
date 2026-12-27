package server

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

func request(t *testing.T, mux http.Handler, method, path string, body any) *httptest.ResponseRecorder {
    t.Helper()
    var buf bytes.Buffer
    if body != nil {
        if err := json.NewEncoder(&buf).Encode(body); err != nil { t.Fatal(err) }
    }
    req := httptest.NewRequest(method, path, &buf)
    rec := httptest.NewRecorder()
    mux.ServeHTTP(rec, req)
    return rec
}

func TestHealthz(t *testing.T) {
    rec := request(t, NewMux(), http.MethodGet, "/healthz", nil)
    if rec.Code != http.StatusOK { t.Fatalf("healthz status = %d", rec.Code) }
}

func TestDashboardTaskStateAndEvents(t *testing.T) {
    mux := NewMux()
    rec := request(t, mux, http.MethodPut, "/dashboards/lists/tasks/cleaning", map[string]any{"state": map[string]any{"last_done": "2026-12-27"}})
    if rec.Code != http.StatusOK { t.Fatalf("put status = %d: %s", rec.Code, rec.Body.String()) }
    rec = request(t, mux, http.MethodGet, "/dashboards/lists/tasks/cleaning", nil)
    if rec.Code != http.StatusOK { t.Fatalf("get status = %d", rec.Code) }
    body := map[string]any{"kind": "completed", "occurred_at": "2026-12-27T18:00:00Z", "idempotency_key": "cleaning-2026-12-27"}
    first := request(t, mux, http.MethodPost, "/dashboards/lists/tasks/cleaning/events", body)
    if first.Code != http.StatusCreated { t.Fatalf("event status = %d: %s", first.Code, first.Body.String()) }
    second := request(t, mux, http.MethodPost, "/dashboards/lists/tasks/cleaning/events", body)
    if second.Code != http.StatusOK { t.Fatalf("idempotent event status = %d", second.Code) }
    rec = request(t, mux, http.MethodGet, "/dashboards/lists/tasks/cleaning/events?kind=completed", nil)
    if rec.Code != http.StatusOK { t.Fatalf("events status = %d", rec.Code) }
}

func TestGamePlayerEvent(t *testing.T) {
    mux := NewMux()
    rec := request(t, mux, http.MethodPost, "/games/chess/players/me/events", map[string]any{"kind": "played", "payload": map[string]any{"result": "win"}})
    if rec.Code != http.StatusCreated { t.Fatalf("event status = %d: %s", rec.Code, rec.Body.String()) }
}
