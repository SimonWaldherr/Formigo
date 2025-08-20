package api

import (
	"encoding/json"
	"formigo/internal/database"
	"formigo/internal/models"
	"net/http"
	"strconv"
	"strings"
)

// Handler holds dependencies for API handlers.
type Handler struct {
	repo *database.Repository
}

// New creates a new API handler instance.
func New(repo *database.Repository) *Handler {
	return &Handler{repo: repo}
}

// ListForms returns all forms as JSON.
func (h *Handler) ListForms(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	forms, err := h.repo.GetAllForms(r.Context())
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(forms); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}

// GetAnswers returns answers for a form as JSON.
func (h *Handler) GetAnswers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/forms/"), "/")
	if len(parts) != 2 || parts[1] != "answers" {
		http.NotFound(w, r)
		return
	}

	formID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	answers, err := h.repo.GetFormAnswers(r.Context(), formID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(answers); err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
}

// SubmitAnswer handles JSON form submissions.
func (h *Handler) SubmitAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}

	parts := strings.TrimPrefix(r.URL.Path, "/api/forms/")
	if !strings.HasSuffix(parts, "/submit") {
		http.NotFound(w, r)
		return
	}

	idStr := strings.TrimSuffix(parts, "/submit")
	formID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	var payload models.SubmissionPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	if err := h.repo.CreateAnswerFromAPI(r.Context(), formID, payload); err != nil {
		http.Error(w, "submission error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
