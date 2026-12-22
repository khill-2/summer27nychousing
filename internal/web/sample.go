package web

import (
	"net/http"

	"summer27nychousing/internal/demo"
	"summer27nychousing/internal/store"
)

// Sample creates a read-only application with no connection to the real database.
func Sample() (http.Handler, func() error, error) {
	db, err := store.Open(":memory:")
	if err != nil {
		return nil, nil, err
	}
	users, err := demo.Seed(db)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	handler, err := newServer(db, demo.Settings(), users, true, true)
	if err != nil {
		db.Close()
		return nil, nil, err
	}
	return handler, db.Close, nil
}
