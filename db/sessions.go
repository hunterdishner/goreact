package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// ErrSessionNotFound is returned when no valid session exists for the token.
var ErrSessionNotFound = errors.New("session not found")

func (d *DB) CreateSession(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time) error {
	const q = `
		INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3);
	`

	_, err := d.conn.Exec(ctx, q, userID, tokenHash, expiresAt)
	return err
}

func (d *DB) UserBySessionTokenHash(ctx context.Context, tokenHash string) (*User, error) {
	const q = `
		SELECT u.id, COALESCE(u.google_sub, ''), u.email, COALESCE(u.name, ''), COALESCE(u.picture, ''),
			u.stripe_customer_id, u.subscription_status, u.subscription_price_id
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > NOW();
	`

	u := &User{}
	err := d.conn.QueryRow(ctx, q, tokenHash).Scan(
		&u.ID, &u.GoogleSub, &u.Email, &u.Name, &u.Picture,
		&u.StripeCustomerID, &u.SubscriptionStatus, &u.SubscriptionPriceID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSessionNotFound
		}
		return nil, err
	}

	return u, nil
}

func (d *DB) DeleteSessionByTokenHash(ctx context.Context, tokenHash string) error {
	const q = `
		DELETE FROM sessions WHERE token_hash = $1;
	`

	_, err := d.conn.Exec(ctx, q, tokenHash)
	return err
}

func (d *DB) DeleteExpiredSessions(ctx context.Context) error {
	const q = `
		DELETE FROM sessions WHERE expires_at <= NOW();
	`

	_, err := d.conn.Exec(ctx, q)
	return err
}
