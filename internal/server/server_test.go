package server

import (
    "net/http"
    "net/http/httptest"
    "testing"
)

func TestHealthz(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
    rec := httptest.NewRecorder()
    NewMux().ServeHTTP(rec, req)
    if rec.Code != http.StatusOK {
        t.Fatalf("healthz status = %d", rec.Code)
    }
}
