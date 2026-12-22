// Command server is the production entry point detected by Vercel's Go preset.
package main

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"summer27nychousing/internal/listing"
	"summer27nychousing/internal/store"
	"summer27nychousing/internal/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	port := os.Getenv("PORT")
	uri := os.Getenv("DATABASE_URL")
	if port != "" && uri == "" && os.Getenv("VERCEL_ENV") == "preview" && os.Getenv("TRACKER_SAMPLE") == "1" {
		handler, closeDB, err := web.Sample()
		if err != nil {
			return err
		}
		defer closeDB()
		return serve(port, handler)
	}
	if port == "" || uri == "" {
		return errors.New("PORT and DATABASE_URL are required")
	}
	db, err := store.OpenPostgres(uri)
	if err != nil {
		// Driver errors may contain the connection string.
		return errors.New("cannot initialize PostgreSQL")
	}
	defer db.Close()
	users := map[string]string{
		os.Getenv("USER_ONE"): os.Getenv("HASH_ONE"),
		os.Getenv("USER_TWO"): os.Getenv("HASH_TWO"),
	}
	settings := listing.Summer()
	if raw := os.Getenv("OFFICES"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &settings.Offices); err != nil {
			return errors.New("invalid office settings")
		}
		for _, o := range settings.Offices {
			if o.Name == "" || !o.Manhattan() {
				return errors.New("invalid office location")
			}
		}
	}
	handler, err := web.New(db, settings, users, true)
	if err != nil {
		return err
	}
	return serve(port, handler)
}
func serve(port string, handler http.Handler) error {
	srv := http.Server{Addr: ":" + port, Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute}
	return srv.ListenAndServe()
}
