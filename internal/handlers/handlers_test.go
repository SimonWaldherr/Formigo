package handlers

import (
    "formigo/internal/database"
    "formigo/internal/templates"
    "net/http"
    "net/http/httptest"
    "testing"
)

func setupTest(t *testing.T) (*Handler, func()) {
    t.Helper()
    db, err := database.Open("file::memory:?cache=shared")
    if err != nil { t.Fatal(err) }
    if err := database.Migrate(nil, db); err != nil { t.Fatal(err) }
    repo := database.NewRepository(db)
    tmpl := templates.New()
    h := New(repo, tmpl)
    cleanup := func() { db.Close() }
    return h, cleanup
}

func TestListForms_OK(t *testing.T) {
    h, cleanup := setupTest(t)
    defer cleanup()

    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodGet, "/", nil)
    h.ListForms(rr, req)
    if rr.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d; body=%s", rr.Code, rr.Body.String())
    }
}

func TestNewForm_MethodNotAllowed(t *testing.T) {
    h, cleanup := setupTest(t)
    defer cleanup()

    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodPost, "/form/new", nil)
    h.NewForm(rr, req)
    if rr.Code != http.StatusMethodNotAllowed {
        t.Fatalf("expected 405, got %d", rr.Code)
    }
}
