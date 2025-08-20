package database

import (
	"context"
	"database/sql"
	"embed"
	"io"
	"os"
	"strings"

	_ "github.com/mattn/go-sqlite3"
	_ "github.com/microsoft/go-mssqldb"
)

//go:embed schema.sql
var embeddedSchemaFS embed.FS

// determineDriver returns the SQL driver name based on the DSN.
func determineDriver(dsn string) string {
	if strings.HasPrefix(dsn, "sqlserver://") {
		return "sqlserver"
	}
	return "sqlite3"
}

// Open opens the database and applies SQLite pragmas.
func Open(dsn string) (*sql.DB, error) {
	driver := determineDriver(dsn)
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}

	if driver == "sqlite3" {
		pragmas := []string{
			"PRAGMA foreign_keys = ON",
			"PRAGMA journal_mode = WAL",
			"PRAGMA synchronous = NORMAL",
			"PRAGMA busy_timeout = 5000",
		}
		for _, p := range pragmas {
			if _, err := db.Exec(p); err != nil {
				return nil, err
			}
		}
	}
	return db, nil
}

// Migrate applies the SQL schema to the database.
func Migrate(ctx context.Context, db *sql.DB) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if b, err := embeddedSchemaFS.ReadFile("schema.sql"); err == nil {
		_, execErr := db.ExecContext(ctx, string(b))
		return execErr
	}

	// Fallback to reading from filesystem
	schemaFile, err := os.Open("schema.sql")
	if err != nil {
		schemaFile, err = os.Open("internal/database/schema.sql")
		if err != nil {
			return err
		}
	}
	defer schemaFile.Close()

	schemaBytes, err := io.ReadAll(schemaFile)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, string(schemaBytes))
	return err
}
