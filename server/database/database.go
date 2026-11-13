package database

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

//go:embed schema.sql
var schema string

var (
	ErrLimited = errors.New("too many attempts")
	ErrCode    = errors.New("invalid or expired code")
)

type Store struct{ conn *sql.DB }

func Open(ctx context.Context, dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxIdleTime(time.Minute)
	s := &Store{db}
	err = s.transaction(ctx, func(tx *sql.Tx) error {
		// Only one server instance may initialize the schema at a time.
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(1907142131)"); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, schema)
		return err
	})
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize PostgreSQL: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error                   { return s.conn.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.conn.PingContext(ctx) }

func (s *Store) transaction(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

type User struct {
	ID           int64
	Email        string
	TrialStarted time.Time
}

func scanUser(row *sql.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Email, &u.TrialStarted)
	return u, err
}

func (s *Store) User(ctx context.Context, id int64) (User, error) {
	return scanUser(s.conn.QueryRowContext(ctx, `SELECT id,email,trial_started_at FROM users WHERE id=$1`, id))
}
