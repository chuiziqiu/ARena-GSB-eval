package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func Init(dbPath string) error {
	// Ensure data directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}

	var err error
	DB, err = sql.Open("sqlite", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	DB.SetMaxOpenConns(1) // SQLite serializes writes; single conn avoids busy errors

	if err := migrate(); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	if err := seed(); err != nil {
		return fmt.Errorf("seed: %w", err)
	}

	return nil
}

func migrate() error {
	_, err := DB.Exec(migrateSQL)
	return err
}

func seed() error {
	var count int
	if err := DB.QueryRow("SELECT COUNT(*) FROM students").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil // already seeded
	}
	_, err := DB.Exec(seedSQL)
	return err
}

func Close() {
	if DB != nil {
		DB.Close()
	}
}
