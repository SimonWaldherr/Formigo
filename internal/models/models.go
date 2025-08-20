package models

import (
	"database/sql"
	"time"
)

// Form represents a form definition.
type Form struct {
	ID          int64     `json:"id"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// Field represents a field configuration in a form.
type Field struct {
	FormID  int64          `json:"form_id"`
	ID      int            `json:"id"`
	Type    string         `json:"type"`
	Label   string         `json:"label"`
	Default sql.NullString `json:"default,omitempty"`
	Opts    sql.NullString `json:"options,omitempty"`
}

// AnswerView aggregates a user's answers for display or JSON.
type AnswerView struct {
	User   string         `json:"user"`
	Time   time.Time      `json:"time"`
	Values map[int]string `json:"values"`
}

// User represents a form submitter.
type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// Answer represents a form submission.
type Answer struct {
	ID        int64     `json:"id"`
	FormID    int64     `json:"form_id"`
	UserID    int64     `json:"user_id"`
	Timestamp time.Time `json:"timestamp"`
}

// AnswerField represents a single field answer.
type AnswerField struct {
	AnswerID int64  `json:"answer_id"`
	FieldID  int    `json:"field_id"`
	Value    string `json:"value"`
}

// SubmissionPayload represents the JSON payload for API submissions.
type SubmissionPayload struct {
	User   string            `json:"user"`
	Values map[string]string `json:"values"`
}
