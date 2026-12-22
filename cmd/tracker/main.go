package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"
	"summer27nychousing/internal/demo"
	"summer27nychousing/internal/listing"
	"summer27nychousing/internal/store"
	"summer27nychousing/internal/web"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("tracker stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	addr := flag.String("listen", "127.0.0.1:8080", "HTTP listen address")
	path := flag.String("db", "tracker.db", "SQLite database path")
	secure := flag.Bool("secure-cookie", false, "require HTTPS for session cookies")
	hash := flag.Bool("hash", false, "hash one password from standard input and exit")
	sample := flag.Bool("demo", false, "use temporary sample data and demo accounts")
	flag.Parse()
	if *sample {
		*path = ":memory:"
	}
	if *hash {
		return hashPassword()
	}
	users := map[string]string{
		os.Getenv("USER_ONE"): os.Getenv("HASH_ONE"),
		os.Getenv("USER_TWO"): os.Getenv("HASH_TWO"),
	}
	db, err := store.Open(*path)
	if err != nil {
		return err
	}
	defer db.Close()
	settings := listing.Summer()
	if *sample {
		settings = demo.Settings()
		users, err = demo.Seed(db)
		if err != nil {
			return err
		}
		slog.Warn("Temporary demo active. Use Alex or Sam with password demo.")
	}
	handler, err := web.New(db, settings, users, *secure)
	if err != nil {
		return err
	}
	srv := &http.Server{Addr: *addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: time.Minute}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	done := make(chan error, 1)
	go func() {
		slog.Info("starting tracker", "address", *addr)
		done <- srv.ListenAndServe()
	}()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		stop()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

func hashPassword() error {
	input := bufio.NewScanner(os.Stdin)
	if !input.Scan() || len(input.Bytes()) == 0 {
		return errors.New("expected a nonempty password on stdin")
	}
	hash, err := bcrypt.GenerateFromPassword(input.Bytes(), 12)
	if err != nil {
		return err
	}
	fmt.Println(string(hash))
	return nil
}
