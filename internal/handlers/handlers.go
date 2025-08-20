package handlers

import (
	"formigo/internal/database"
	"formigo/internal/models"
	"formigo/internal/templates"
	"net/http"
	"strconv"
	"strings"
)

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	repo     *database.Repository
	tmpl     *templates.Manager
}

// New creates a new handler instance.
func New(repo *database.Repository, tmpl *templates.Manager) *Handler {
	return &Handler{
		repo: repo,
		tmpl: tmpl,
	}
}

// ListForms renders the list of forms.
func (h *Handler) ListForms(w http.ResponseWriter, r *http.Request) {
	forms, err := h.repo.GetAllForms(r.Context())
	if err != nil {
		if r.Method != http.MethodGet {
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
	http.Error(w, "Fehler beim Laden der Formulare", http.StatusInternalServerError)
		return
	}

	if err := h.tmpl.ExecuteTemplate(w, "form_list", map[string]interface{}{"Forms": forms}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// NewForm renders the form creation page.
func (h *Handler) NewForm(w http.ResponseWriter, r *http.Request) {
	const defaultSlots = 8
	slots := make([]int, defaultSlots)
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	for i := range slots {
		slots[i] = i
	}

	if err := h.tmpl.ExecuteTemplate(w, "form_new", map[string]interface{}{"Slots": slots}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// SaveForm processes the submitted form definition.
func (h *Handler) SaveForm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
	http.Error(w, "Ungültiges Formular", http.StatusBadRequest)
		return
	}

	description := r.Form.Get("beschreibung")
	types := r.Form["typ"]
	labels := r.Form["bezeichnung"]
	defaults := r.Form["default"]
	options := r.Form["optionen"]

	var fields []models.Field
	// Robustly iterate over aligned slices
	min := func(a, b int) int { if a < b { return a }; return b }
	n := min(min(len(types), len(labels)), min(len(defaults), len(options)))

	for i := 0; i < n; i++ {
		if labels[i] == "" {
			continue
		}
		field := models.Field{
			ID:    i,
			Type:  types[i],
			Label: labels[i],
		}
		if defaults[i] != "" {
			field.Default.String = defaults[i]
			field.Default.Valid = true
		}
		if options[i] != "" {
			field.Opts.String = options[i]
			field.Opts.Valid = true
		}
		fields = append(fields, field)
	}

	_, err := h.repo.CreateForm(r.Context(), description, fields)
	if err != nil {
	http.Error(w, "Fehler beim Erstellen des Formulars", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// AnswerForm renders a form for user input.
func (h *Handler) AnswerForm(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/form/")
	formID, err := strconv.ParseInt(idStr, 10, 64)
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	if err != nil {
		http.NotFound(w, r)
		return
	}

	form, err := h.repo.GetFormByID(r.Context(), formID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	fields, err := h.repo.GetFormFields(r.Context(), formID)
	if err != nil {
	http.Error(w, "Datenbankfehler", http.StatusInternalServerError)
		return
	}

	if err := h.tmpl.ExecuteTemplate(w, "form_answer", map[string]interface{}{
		"Form":   form,
		"Fields": fields,
	}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// SaveAnswer stores submitted answers.
func (h *Handler) SaveAnswer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
	http.Error(w, "Ungültige Eingabe", http.StatusBadRequest)
		return
	}

	formID, _ := strconv.ParseInt(r.Form.Get("formular_id"), 10, 64)
	user := r.Form.Get("submitter")
	if user == "" {
		http.Error(w, "user required", http.StatusBadRequest)
		return
	}

	// Convert form values to map[string]string
	values := make(map[string]string)
	for key, vals := range r.PostForm { // PostForm excludes URL query params
		if strings.HasPrefix(key, "f_") {
			values[key] = strings.Join(vals, ",")
		}
	}

	if err := h.repo.CreateAnswer(r.Context(), formID, user, values); err != nil {
	http.Error(w, "Fehler beim Speichern der Antworten", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// ListAnswers renders all answers for a form.
func (h *Handler) ListAnswers(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/answers/")
	formID, err := strconv.ParseInt(idStr, 10, 64)
	if r.Method != http.MethodGet {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	if err != nil {
		http.NotFound(w, r)
		return
	}

	form, err := h.repo.GetFormByID(r.Context(), formID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	fields, err := h.repo.GetFormFields(r.Context(), formID)
	if err != nil {
	http.Error(w, "Datenbankfehler", http.StatusInternalServerError)
		return
	}

	answers, err := h.repo.GetFormAnswers(r.Context(), formID)
	if err != nil {
	http.Error(w, "Datenbankfehler", http.StatusInternalServerError)
		return
	}

	if err := h.tmpl.ExecuteTemplate(w, "answer_list", map[string]interface{}{
		"Form":    form,
		"Fields":  fields,
		"Answers": answers,
	}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
