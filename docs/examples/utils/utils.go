package utils

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// SetupTestSQLiteDB creates a temporary SQLite database, applies the given schema SQL, and returns the DB and cleanup function.
// Usage: db, cleanup, err := utils.SetupTestSQLiteDB(t, schemaSQL)
func SetupTestSQLiteDB(t *testing.T, schemaSQL string) (*sql.DB, func(), error) {
	tmpfile, err := os.CreateTemp("", "sqlla-test-*.db")
	if err != nil {
		return nil, nil, err
	}
	tmpfile.Close()
	dbPath := tmpfile.Name()

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		os.Remove(dbPath)
		return nil, nil, err
	}

	_, err = db.Exec(schemaSQL)
	if err != nil {
		db.Close()
		os.Remove(dbPath)
		return nil, nil, err
	}

	cleanup := func() {
		db.Close()
		os.Remove(dbPath)
	}
	return db, cleanup, nil
}
