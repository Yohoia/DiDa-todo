package database

import (
	"context"
	"crypto/hmac"
	"database/sql"
	"errors"
	"time"
)

// Limit the source before creating a code. Counters are shared by every
// deployment instance and survive cold starts.
func (s *Store) AllowSend(ctx context.Context, ip string) error {
	var accepted int
	err := s.conn.QueryRowContext(ctx, `
		INSERT INTO auth_send_limits VALUES ($1, now(), 1)
		ON CONFLICT(ip_hash) DO UPDATE SET
		  since=CASE WHEN auth_send_limits.since <= now()-interval '1 minute' THEN now() ELSE auth_send_limits.since END,
		  attempts=CASE WHEN auth_send_limits.since <= now()-interval '1 minute' THEN 1 ELSE auth_send_limits.attempts+1 END
		WHERE auth_send_limits.attempts < 5 OR auth_send_limits.since <= now()-interval '1 minute'
		RETURNING attempts`, ip).Scan(&accepted)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrLimited
	}
	if err != nil {
		return err
	}
	// Small, bounded cleanup, driven by traffic instead of a serverless timer.
	_, _ = s.conn.ExecContext(ctx, `DELETE FROM auth_send_limits WHERE ip_hash IN
		(SELECT ip_hash FROM auth_send_limits WHERE since < now()-interval '1 day' LIMIT 16)`)
	return nil
}

func (s *Store) IssueCode(ctx context.Context, email string, mac []byte) error {
	var recorded string
	err := s.conn.QueryRowContext(ctx, `INSERT INTO verification_codes(email,code_mac,expires_at,created_at)
		VALUES ($1,$2,now()+interval '5 minutes',now())
		ON CONFLICT(email) DO UPDATE SET code_mac=excluded.code_mac,expires_at=excluded.expires_at,
		  used=false,created_at=excluded.created_at,
		  failures=CASE WHEN verification_codes.locked_until IS NOT NULL THEN 0 ELSE verification_codes.failures END,
		  locked_until=NULL
		WHERE verification_codes.created_at <= now()-interval '1 minute'
		  AND (verification_codes.locked_until IS NULL OR verification_codes.locked_until <= now())
		RETURNING email`, email, mac).Scan(&recorded)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrLimited
	}
	if err == nil {
		_, _ = s.conn.ExecContext(ctx, `DELETE FROM verification_codes WHERE email IN
			(SELECT email FROM verification_codes WHERE expires_at < now()-interval '1 day' LIMIT 16)`)
	}
	return err
}

func (s *Store) CancelCode(ctx context.Context, email string, mac []byte) error {
	_, err := s.conn.ExecContext(ctx, `UPDATE verification_codes SET used=true,created_at=now()-interval '1 minute'
		WHERE email=$1 AND code_mac=$2 AND used=false`, email, mac)
	return err
}

func (s *Store) VerifyCode(ctx context.Context, email string, mac []byte) (User, error) {
	var u User
	rejected := false
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		var expected []byte
		var expires, now time.Time
		var locked *time.Time
		var used bool
		var failures int
		err := tx.QueryRowContext(ctx, `SELECT code_mac,expires_at,now(),used,failures,locked_until
			FROM verification_codes WHERE email=$1 FOR UPDATE`, email).Scan(&expected, &expires, &now, &used, &failures, &locked)
		if errors.Is(err, sql.ErrNoRows) {
			rejected = true
			return nil
		}
		if err != nil {
			return err
		}
		if used || !now.Before(expires) || (locked != nil && now.Before(*locked)) {
			rejected = true
			return nil
		}
		if !hmac.Equal(expected, mac) {
			rejected = true
			_, err := tx.ExecContext(ctx, `UPDATE verification_codes SET failures=failures+1,
				locked_until=CASE WHEN failures+1 >= 5 THEN now()+interval '15 minutes' ELSE NULL END WHERE email=$1`, email)
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE verification_codes SET used=true,failures=0,locked_until=NULL WHERE email=$1", email); err != nil {
			return err
		}
		u, err = scanUser(tx.QueryRowContext(ctx, `INSERT INTO users(email) VALUES($1)
			ON CONFLICT(email) DO UPDATE SET updated_at=now() RETURNING id,email,trial_started_at`, email))
		return err
	})
	if err == nil && rejected {
		err = ErrCode
	}
	return u, err
}
