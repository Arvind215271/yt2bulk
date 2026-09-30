package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// NewDB initializes a SQLite database connection, applies WAL mode and busy timeout,
// and ensures directory existence for file-based DBs.
func NewDB(dataSourceName string) (*sql.DB, error) {
	if dataSourceName != ":memory:" && dataSourceName != "" {
		dir := filepath.Dir(dataSourceName)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory for sqlite db: %w", err)
		}
	}

	db, err := sql.Open("sqlite", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite db: %w", err)
	}

	// For in-memory databases, set max open conns to 1 to prevent table loss across connections
	if dataSourceName == ":memory:" || dataSourceName == "file::memory:?cache=shared" {
		db.SetMaxOpenConns(1)
	}

	// Configure PRAGMAs for concurrency and performance
	_, err = db.Exec(`
		PRAGMA journal_mode = WAL;
		PRAGMA synchronous = NORMAL;
		PRAGMA busy_timeout = 5000;
		PRAGMA foreign_keys = ON;
	`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to configure sqlite pragmas: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping sqlite db: %w", err)
	}

	return db, nil
}

// RunMigrations executes schema creation and migrations on the provided database.
func RunMigrations(ctx context.Context, db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS user_usage (
		user_id TEXT NOT NULL,
		usage_date DATE NOT NULL,
		usage_count INTEGER DEFAULT 0,
		PRIMARY KEY (user_id, usage_date),
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	`

	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("failed to execute schema migration: %w", err)
	}

	return nil
}
