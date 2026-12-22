package store

import (
	"context"
	"database/sql"
	"errors"
)

var ErrStaleCredential = errors.New("password has changed")

// Credentials seeds a new account once. Later deployments must never restore a
// starter password after the owner has replaced it.
func (s *Store) Credentials(ctx context.Context, user, initial string) (string, error) {
	var hash string
	err := s.db.QueryRowContext(ctx, "SELECT password_hash FROM accounts WHERE username=$1", user).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		if _, err = s.db.ExecContext(ctx, "INSERT INTO accounts(username,password_hash) VALUES($1,$2) ON CONFLICT(username) DO NOTHING", user, initial); err != nil {
			return "", err
		}
		err = s.db.QueryRowContext(ctx, "SELECT password_hash FROM accounts WHERE username=$1", user).Scan(&hash)
	}
	return hash, err
}

// ChangePassword invalidates every device, including the initiating one.
func (s *Store) ChangePassword(ctx context.Context, user, oldHash, newHash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "UPDATE accounts SET password_hash=$1 WHERE username=$2 AND password_hash=$3", newHash, user, oldHash)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrStaleCredential
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE username=$1", user); err != nil {
		return err
	}
	return tx.Commit()
}
