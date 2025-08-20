package api

import (
    "context"
    "bytes"
    "encoding/json"
    "formigo/internal/database"
    "formigo/internal/models"
    "net/http"
    "net/http/httptest"
    "testing"
)

func setupAPI(t *testing.T) (*Handler, func()) {
    t.Helper()
    db, err := database.Open("file::memory:?cache=shared")
    if err != nil { t.Fatal(err) }
    if err := database.Migrate(nil, db); err != nil { t.Fatal(err) }
    repo := database.NewRepository(db)
    return New(repo), func() { db.Close() }
}

func TestListForms_JSON(t *testing.T) {
    h, cleanup := setupAPI(t)
    defer cleanup()

    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodGet, "/api/forms", nil)
    h.ListForms(rr, req)
    if rr.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d", rr.Code)
    }
    if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
        t.Fatalf("unexpected content type: %s", ct)
    }
}

func TestSubmitAnswer_MethodGuard(t *testing.T) {
    h, cleanup := setupAPI(t)
    defer cleanup()

    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodGet, "/api/forms/1/submit", nil)
    h.SubmitAnswer(rr, req)
    if rr.Code != http.StatusNotFound {
        t.Fatalf("expected 404, got %d", rr.Code)
    }
}

func TestSubmitAnswer_Valid(t *testing.T) {
    h, cleanup := setupAPI(t)
    defer cleanup()

    // Create a form directly via repo
    // minimal: description with one field
    repo := h.repo
    _, err := repo.CreateForm(context.Background(), "Test", []models.Field{{ID: 1, Type: "text", Label: "Name"}})
    if err != nil { t.Fatal(err) }

    payload := models.SubmissionPayload{User: "Bob", Values: map[string]string{"1": "Hello"}}
    b, _ := json.Marshal(payload)

    rr := httptest.NewRecorder()
    req := httptest.NewRequest(http.MethodPost, "/api/forms/1/submit", bytes.NewReader(b))
    h.SubmitAnswer(rr, req)
    if rr.Code != http.StatusNoContent {
        t.Fatalf("expected 204, got %d (%s)", rr.Code, rr.Body.String())
    }
}

// reqCtx returns a background context; avoids importing context into the test body repeatedly.
// (no-op)
