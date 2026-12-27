package server

import (
    "encoding/json"
    "net/http"
    "strings"
    "sync"
    "time"
)

type StateRecord struct {
    Scope      string         `json:"scope"`
    Namespace  string         `json:"namespace"`
    Collection string         `json:"collection"`
    ID         string         `json:"id"`
    State      map[string]any `json:"state"`
    UpdatedAt  string         `json:"updated_at"`
}

type Event struct {
    ID             int64          `json:"id"`
    Scope          string         `json:"scope"`
    Namespace      string         `json:"namespace"`
    Collection     string         `json:"collection"`
    SubjectID      string         `json:"subject_id"`
    Kind           string         `json:"kind"`
    OccurredAt     string         `json:"occurred_at"`
    Payload        map[string]any `json:"payload"`
    IdempotencyKey string         `json:"idempotency_key,omitempty"`
    CreatedAt      string         `json:"created_at"`
}

type Store struct {
    mu     sync.Mutex
    states map[string]StateRecord
    events map[string][]Event
    nextID int64
}

func NewStore() *Store {
    return &Store{states: map[string]StateRecord{}, events: map[string][]Event{}}
}

func NewMux() *http.ServeMux {
    return NewMuxWithStore(NewStore())
}

func NewMuxWithStore(store *Store) *http.ServeMux {
    mux := http.NewServeMux()
    mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
    })
    mux.HandleFunc("GET /games", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, http.StatusOK, map[string]any{"games": []string{}})
    })
    mux.HandleFunc("GET /dashboards", func(w http.ResponseWriter, r *http.Request) {
        writeJSON(w, http.StatusOK, map[string]any{"dashboards": []string{"lists"}})
    })
    registerScope(mux, "games", store)
    registerScope(mux, "dashboards", store)
    return mux
}

func registerScope(mux *http.ServeMux, scope string, store *Store) {
    mux.HandleFunc("GET /"+scope+"/{namespace}/{collection}", func(w http.ResponseWriter, r *http.Request) {
        ns, col := r.PathValue("namespace"), r.PathValue("collection")
        store.mu.Lock()
        defer store.mu.Unlock()
        out := []StateRecord{}
        prefix := stateKey(scope, ns, col, "")
        for key, rec := range store.states {
            if strings.HasPrefix(key, prefix) {
                out = append(out, rec)
            }
        }
        writeJSON(w, http.StatusOK, map[string]any{"items": out})
    })
    mux.HandleFunc("GET /"+scope+"/{namespace}/{collection}/{id}", func(w http.ResponseWriter, r *http.Request) {
        key := stateKey(scope, r.PathValue("namespace"), r.PathValue("collection"), r.PathValue("id"))
        store.mu.Lock()
        rec, ok := store.states[key]
        store.mu.Unlock()
        if !ok {
            writeError(w, http.StatusNotFound, "state not found")
            return
        }
        writeJSON(w, http.StatusOK, rec)
    })
    mux.HandleFunc("PUT /"+scope+"/{namespace}/{collection}/{id}", func(w http.ResponseWriter, r *http.Request) {
        var body struct {
            State map[string]any `json:"state"`
        }
        if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.State == nil {
            writeError(w, http.StatusBadRequest, "body must contain a state object")
            return
        }
        rec := StateRecord{
            Scope: scope, Namespace: r.PathValue("namespace"), Collection: r.PathValue("collection"),
            ID: r.PathValue("id"), State: body.State, UpdatedAt: time.Now().UTC().Format(time.RFC3339),
        }
        store.mu.Lock()
        store.states[stateKey(scope, rec.Namespace, rec.Collection, rec.ID)] = rec
        store.mu.Unlock()
        writeJSON(w, http.StatusOK, rec)
    })
    mux.HandleFunc("GET /"+scope+"/{namespace}/{collection}/{id}/events", func(w http.ResponseWriter, r *http.Request) {
        key := stateKey(scope, r.PathValue("namespace"), r.PathValue("collection"), r.PathValue("id"))
        kind := r.URL.Query().Get("kind")
        store.mu.Lock()
        src := store.events[key]
        out := make([]Event, 0, len(src))
        for _, ev := range src {
            if kind == "" || ev.Kind == kind {
                out = append(out, ev)
            }
        }
        store.mu.Unlock()
        writeJSON(w, http.StatusOK, map[string]any{"events": out})
    })
    mux.HandleFunc("POST /"+scope+"/{namespace}/{collection}/{id}/events", func(w http.ResponseWriter, r *http.Request) {
        var body struct {
            Kind           string         `json:"kind"`
            OccurredAt     string         `json:"occurred_at"`
            Payload        map[string]any `json:"payload"`
            IdempotencyKey string         `json:"idempotency_key"`
        }
        if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Kind) == "" {
            writeError(w, http.StatusBadRequest, "body must contain a kind")
            return
        }
        if body.OccurredAt == "" {
            body.OccurredAt = time.Now().UTC().Format(time.RFC3339)
        }
        if body.Payload == nil {
            body.Payload = map[string]any{}
        }
        key := stateKey(scope, r.PathValue("namespace"), r.PathValue("collection"), r.PathValue("id"))
        store.mu.Lock()
        if body.IdempotencyKey != "" {
            for _, ev := range store.events[key] {
                if ev.IdempotencyKey == body.IdempotencyKey {
                    store.mu.Unlock()
                    writeJSON(w, http.StatusOK, ev)
                    return
                }
            }
        }
        store.nextID++
        ev := Event{
            ID: store.nextID, Scope: scope, Namespace: r.PathValue("namespace"), Collection: r.PathValue("collection"),
            SubjectID: r.PathValue("id"), Kind: body.Kind, OccurredAt: body.OccurredAt, Payload: body.Payload,
            IdempotencyKey: body.IdempotencyKey, CreatedAt: time.Now().UTC().Format(time.RFC3339),
        }
        store.events[key] = append(store.events[key], ev)
        store.mu.Unlock()
        writeJSON(w, http.StatusCreated, ev)
    })
}

func stateKey(scope, namespace, collection, id string) string {
    return scope + "\x00" + namespace + "\x00" + collection + "\x00" + id
}

func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
    writeJSON(w, status, map[string]string{"error": msg})
}
