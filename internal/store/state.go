package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
)

// State reads a named integration record. Missing records retain their defaults.
func (s *Store) State(ctx context.Context, key string, dest any) error {
	var raw string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key=$1", key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(raw), dest)
}

func (s *Store) SaveState(ctx context.Context, key string, value any) error {
	return saveState(ctx, s.db, key, value)
}

type stateWriter interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func saveState(ctx context.Context, db stateWriter, key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, "INSERT INTO settings VALUES($1,$2) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, string(raw))
	return err
}
