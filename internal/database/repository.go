package database

import (
	"context"
	"database/sql"
	"formigo/internal/models"
	"strconv"
	"strings"
)

// Repository provides database operations for forms and answers.
type Repository struct {
	db *sql.DB
}

// NewRepository creates a new repository instance.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// Forms

// GetAllForms retrieves all forms ordered by creation date.
func (r *Repository) GetAllForms(ctx context.Context) ([]models.Form, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, beschreibung, erstellt_am FROM formular ORDER BY erstellt_am DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var forms []models.Form
	for rows.Next() {
		var f models.Form
		if err := rows.Scan(&f.ID, &f.Description, &f.CreatedAt); err != nil {
			return nil, err
		}
		forms = append(forms, f)
	}
	return forms, rows.Err()
}

// GetFormByID retrieves a form by its ID.
func (r *Repository) GetFormByID(ctx context.Context, id int64) (*models.Form, error) {
	var f models.Form
	err := r.db.QueryRowContext(ctx,
		"SELECT id, beschreibung, erstellt_am FROM formular WHERE id = ?", id).
		Scan(&f.ID, &f.Description, &f.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// CreateForm creates a new form and returns its ID.
func (r *Repository) CreateForm(ctx context.Context, description string, fields []models.Field) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		"INSERT INTO formular (beschreibung) VALUES (?)", description)
	if err != nil {
		return 0, err
	}
	formID, _ := res.LastInsertId()

	for _, field := range fields {
		if field.Label == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO formular_feld (formular_id, feld_id, typ, bezeichnung, default_wert, optionen) VALUES (?, ?, ?, ?, ?, ?)",
			formID, field.ID, field.Type, field.Label, field.Default, field.Opts); err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return formID, nil
}

// Fields

// GetFormFields retrieves all fields for a form.
func (r *Repository) GetFormFields(ctx context.Context, formID int64) ([]models.Field, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT feld_id, typ, bezeichnung, default_wert, optionen FROM formular_feld WHERE formular_id = ? ORDER BY feld_id", formID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fields []models.Field
	for rows.Next() {
		var fld models.Field
		if err := rows.Scan(&fld.ID, &fld.Type, &fld.Label, &fld.Default, &fld.Opts); err != nil {
			return nil, err
		}
		fld.FormID = formID
		fields = append(fields, fld)
	}
	return fields, rows.Err()
}

// Users

// CreateOrGetUser creates a new user or returns existing user ID.
func (r *Repository) CreateOrGetUser(ctx context.Context, name string) (int64, error) {
	var userID int64
	err := r.db.QueryRowContext(ctx, "SELECT id FROM benutzer WHERE name = ?", name).Scan(&userID)
	if err == sql.ErrNoRows {
		res, err := r.db.ExecContext(ctx, "INSERT INTO benutzer(name) VALUES(?)", name)
		if err != nil {
			return 0, err
		}
		userID, _ = res.LastInsertId()
	} else if err != nil {
		return 0, err
	}
	return userID, nil
}

// Answers

// CreateAnswer creates a new answer with field values.
func (r *Repository) CreateAnswer(ctx context.Context, formID int64, userName string, values map[string]string) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	userID, err := r.CreateOrGetUser(ctx, userName)
	if err != nil {
		return err
	}

	res, err := tx.ExecContext(ctx,
		"INSERT INTO antwort (formular_id, benutzer_id) VALUES (?, ?)", formID, userID)
	if err != nil {
		return err
	}
	answerID, _ := res.LastInsertId()

	for key, value := range values {
		if !strings.HasPrefix(key, "f_") {
			continue
		}
		fieldID, _ := strconv.Atoi(strings.TrimPrefix(key, "f_"))
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO antwort_feld (antwort_id, feld_id, wert) VALUES (?, ?, ?)",
			answerID, fieldID, value); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// CreateAnswerFromAPI creates an answer from API payload.
func (r *Repository) CreateAnswerFromAPI(ctx context.Context, formID int64, payload models.SubmissionPayload) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	userID, err := r.CreateOrGetUser(ctx, payload.User)
	if err != nil {
		return err
	}

	res, err := tx.ExecContext(ctx,
		"INSERT INTO antwort(formular_id, benutzer_id) VALUES(?,?)", formID, userID)
	if err != nil {
		return err
	}
	answerID, _ := res.LastInsertId()

	for k, v := range payload.Values {
		fid, _ := strconv.Atoi(k)
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO antwort_feld(antwort_id, feld_id, wert) VALUES(?,?,?)",
			answerID, fid, v); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetFormAnswers retrieves all answers for a form.
func (r *Repository) GetFormAnswers(ctx context.Context, formID int64) ([]models.AnswerView, error) {
	arows, err := r.db.QueryContext(ctx,
		"SELECT a.id, b.name, a.zeitpunkt FROM antwort a JOIN benutzer b ON b.id = a.benutzer_id WHERE a.formular_id = ? ORDER BY a.zeitpunkt", formID)
	if err != nil {
		return nil, err
	}
	defer arows.Close()

	var answers []models.AnswerView
	for arows.Next() {
		var aid int64
		var av models.AnswerView
		if err := arows.Scan(&aid, &av.User, &av.Time); err != nil {
			return nil, err
		}

		vrows, err := r.db.QueryContext(ctx, "SELECT feld_id, wert FROM antwort_feld WHERE antwort_id = ?", aid)
		if err != nil {
			return nil, err
		}
		vals := make(map[int]string)
		for vrows.Next() {
			var fid int
			var v sql.NullString
			if err := vrows.Scan(&fid, &v); err != nil {
				vrows.Close()
				return nil, err
			}
			vals[fid] = v.String
		}
		if err := vrows.Close(); err != nil {
			return nil, err
		}
		if err := vrows.Err(); err != nil {
			return nil, err
		}
		av.Values = vals
		answers = append(answers, av)
	}
	return answers, nil
}
