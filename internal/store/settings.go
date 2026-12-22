package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"summer27nychousing/internal/listing"
)

func (s *Store) Settings(ctx context.Context, defaults listing.Settings) (listing.Settings, error) {
	var raw string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key='search'").Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return defaults, nil
	}
	if err != nil {
		return defaults, err
	}
	err = json.Unmarshal([]byte(raw), &defaults)
	return defaults, err
}

func (s *Store) SaveSettings(ctx context.Context, settings listing.Settings) error {
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "INSERT INTO settings VALUES('search',$1) ON CONFLICT(key) DO UPDATE SET value=excluded.value", string(raw))
	return err
}
