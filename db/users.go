package db

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

// User is an authenticated account (solo; no orgs).
type User struct {
	ID                  int64   `json:"id"`
	GoogleSub           string  `json:"google_sub,omitempty"`
	Email               string  `json:"email"`
	Name                string  `json:"name,omitempty"`
	Picture             string  `json:"picture,omitempty"`
	StripeCustomerID    *string `json:"-"`
	SubscriptionStatus  *string `json:"subscription_status,omitempty"`
	SubscriptionPriceID *string `json:"subscription_price_id,omitempty"`
}

func (d *DB) UpsertUserByGoogleSub(ctx context.Context, googleSub, email, name, picture string) (*User, bool, error) {
	email = normalizeEmailForIdentity(email)

	const updateByEmailQ = `
		UPDATE users
		SET google_sub = $1,
			email = $2,
			name = $3,
			picture = $4,
			updated_at = NOW()
		WHERE email = $2
		  AND (google_sub IS NULL OR google_sub = $1)
		RETURNING id, COALESCE(google_sub, ''), email, COALESCE(name, ''), COALESCE(picture, ''),
			stripe_customer_id, subscription_status, subscription_price_id;
	`

	u := &User{}
	err := d.conn.QueryRow(ctx, updateByEmailQ, googleSub, email, name, picture).Scan(
		&u.ID, &u.GoogleSub, &u.Email, &u.Name, &u.Picture,
		&u.StripeCustomerID, &u.SubscriptionStatus, &u.SubscriptionPriceID,
	)
	if err == nil {
		return u, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, false, err
	}

	const upsertBySubQ = `
		INSERT INTO users (google_sub, email, name, picture)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (google_sub)
		DO UPDATE SET email = EXCLUDED.email, name = EXCLUDED.name, picture = EXCLUDED.picture, updated_at = NOW()
		RETURNING id, COALESCE(google_sub, ''), email, COALESCE(name, ''), COALESCE(picture, ''),
			stripe_customer_id, subscription_status, subscription_price_id, (xmax = 0) AS created;
	`

	var created bool
	err = d.conn.QueryRow(ctx, upsertBySubQ, googleSub, email, name, picture).Scan(
		&u.ID, &u.GoogleSub, &u.Email, &u.Name, &u.Picture,
		&u.StripeCustomerID, &u.SubscriptionStatus, &u.SubscriptionPriceID, &created,
	)
	if err != nil {
		return nil, false, err
	}

	return u, created, nil
}

// FindOrCreateUserByEmail finds an existing user by email or creates a new one.
func (d *DB) FindOrCreateUserByEmail(ctx context.Context, email string) (*User, bool, error) {
	email = normalizeEmailForIdentity(email)

	const q = `
		INSERT INTO users (email)
		VALUES ($1)
		ON CONFLICT ((lower(email)))
		DO UPDATE SET updated_at = NOW()
		RETURNING id, COALESCE(google_sub, ''), email, COALESCE(name, ''), COALESCE(picture, ''),
			stripe_customer_id, subscription_status, subscription_price_id,
			(xmax = 0) AS created;
	`

	u := &User{}
	var created bool
	err := d.conn.QueryRow(ctx, q, email).Scan(
		&u.ID, &u.GoogleSub, &u.Email, &u.Name, &u.Picture,
		&u.StripeCustomerID, &u.SubscriptionStatus, &u.SubscriptionPriceID, &created,
	)
	if err != nil {
		return nil, false, err
	}

	return u, created, nil
}

func (d *DB) GetUserByID(ctx context.Context, id int64) (*User, error) {
	const q = `
		SELECT id, COALESCE(google_sub, ''), email, COALESCE(name, ''), COALESCE(picture, ''),
			stripe_customer_id, subscription_status, subscription_price_id
		FROM users WHERE id = $1;
	`
	u := &User{}
	err := d.conn.QueryRow(ctx, q, id).Scan(
		&u.ID, &u.GoogleSub, &u.Email, &u.Name, &u.Picture,
		&u.StripeCustomerID, &u.SubscriptionStatus, &u.SubscriptionPriceID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return u, nil
}

func normalizeEmailForIdentity(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
