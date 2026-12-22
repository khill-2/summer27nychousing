package store

import (
	"database/sql"
	"embed"
	"fmt"

	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

type Store struct{ db *sql.DB }

func (s *Store) Close() error { return s.db.Close() }

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	// Serialize writes for this two-person application.
	db.SetMaxOpenConns(1)
	if _, err = db.Exec("PRAGMA foreign_keys=ON"); err == nil {
		err = migrate(db)
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func migrate(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err = tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	files, err := migrations.ReadDir("migrations")
	if err != nil {
		return err
	}
	if version < 0 || version > len(files) {
		return fmt.Errorf("unsupported schema version %d", version)
	}
	for i := version + 1; i <= len(files); i++ {
		script, err := migrations.ReadFile(fmt.Sprintf("migrations/%03d.sql", i))
		if err != nil {
			return err
		}
		if _, err = tx.Exec(string(script)); err != nil {
			return fmt.Errorf("migration %d: %w", i, err)
		}
		if _, err = tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", i)); err != nil {
			return err
		}
	}
	return tx.Commit()
}
