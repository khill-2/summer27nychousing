package store

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"
)

func digest(token string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(token))) }

func (s *Store) StartSession(ctx context.Context, old, token, user, verifiedHash string, expires time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Serialize with a password change between the bcrypt check and session creation.
	result, err := tx.ExecContext(ctx, "UPDATE accounts SET password_hash=password_hash WHERE username=$1 AND password_hash=$2", user, verifiedHash)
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
	if _, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE expires <= $1 OR digest=$2", time.Now().Unix(), digest(old)); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO sessions(digest,username,expires) VALUES($1,$2,$3)", digest(token), user, expires.Unix()); err != nil {
		return err
	}
	return tx.Commit()
}
func (s *Store) SessionUser(ctx context.Context, token string) (string, error) {
	var user string
	err := s.db.QueryRowContext(ctx, "SELECT username FROM sessions WHERE digest=$1 AND expires>$2", digest(token), time.Now().Unix()).Scan(&user)
	return user, err
}
func (s *Store) EndSession(ctx context.Context, token string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE digest=$1", digest(token))
	return err
}
