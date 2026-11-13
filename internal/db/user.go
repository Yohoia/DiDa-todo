package db

import (
	"context"
	"database/sql"
	"errors"
)

type UserCache struct {
	Email, TrialEndAt, LastSyncAt, ServerTime, MAC string
	// Retained only for compatibility with existing caches and their MACs.
	// These legacy columns do not grant access or enable payment features.
	PaidAt  sql.NullString
	Premium bool
}

func (d *DB) User(ctx context.Context) (*UserCache, error) {
	u := new(UserCache)
	err := d.conn.QueryRowContext(ctx, "SELECT email, trial_end_at, last_sync_at, server_time, paid_at, is_premium, mac FROM user_cache WHERE id=1").
		Scan(&u.Email, &u.TrialEndAt, &u.LastSyncAt, &u.ServerTime, &u.PaidAt, &u.Premium, &u.MAC)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return u, err
}

func (d *DB) SaveUser(ctx context.Context, u UserCache) error {
	_, err := d.conn.ExecContext(ctx, `INSERT INTO user_cache (id, email, trial_end_at, last_sync_at, server_time, paid_at, is_premium, mac)
		VALUES (1, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO UPDATE SET email=excluded.email, trial_end_at=excluded.trial_end_at,
		last_sync_at=excluded.last_sync_at, server_time=excluded.server_time, paid_at=excluded.paid_at, is_premium=excluded.is_premium, mac=excluded.mac`,
		u.Email, u.TrialEndAt, u.LastSyncAt, u.ServerTime, u.PaidAt, u.Premium, u.MAC)
	return err
}

func (d *DB) ClearUser(ctx context.Context) error {
	_, err := d.conn.ExecContext(ctx, "DELETE FROM user_cache WHERE id=1")
	return err
}
