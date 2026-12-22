package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed postgres/*.sql
var postgresFiles embed.FS

// OpenPostgres initializes a small connection pool per server instance.
func OpenPostgres(uri string) (*Store, error) {
	db, err := sql.Open("pgx", uri)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetConnMaxIdleTime(time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := migratePostgres(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func migratePostgres(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Multiple Vercel instances may cold-start together.
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(27192027)"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS tracker_migrations(version INTEGER PRIMARY KEY)"); err != nil {
		return err
	}
	var version int
	if err = tx.QueryRowContext(ctx, "SELECT coalesce(max(version),0) FROM tracker_migrations").Scan(&version); err != nil {
		return err
	}
	files, err := postgresFiles.ReadDir("postgres")
	if err != nil {
		return err
	}
	for i := version + 1; i <= len(files); i++ {
		script, err := postgresFiles.ReadFile(fmt.Sprintf("postgres/%03d.sql", i))
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("postgres migration %d: %w", i, err)
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO tracker_migrations(version) VALUES ($1)", i); err != nil {
			return err
		}
	}
	return tx.Commit()
}
