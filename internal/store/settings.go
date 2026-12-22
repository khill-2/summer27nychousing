package store

import (
	"context"
	"summer27nychousing/internal/listing"
)

func (s *Store) Settings(ctx context.Context, defaults listing.Settings) (listing.Settings, error) {
	err := s.State(ctx, "search", &defaults)
	return defaults, err
}

func (s *Store) SaveSettings(ctx context.Context, settings listing.Settings) error {
	return s.SaveState(ctx, "search", settings)
}
