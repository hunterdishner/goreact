package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (d *DB) GetStripeCustomerID(ctx context.Context, userID int64) (string, error) {
	var customerID *string
	err := d.conn.QueryRow(ctx, `SELECT stripe_customer_id FROM users WHERE id = $1`, userID).Scan(&customerID)
	if err != nil {
		return "", err
	}
	if customerID == nil {
		return "", nil
	}
	return *customerID, nil
}

func (d *DB) SetStripeCustomerID(ctx context.Context, userID int64, customerID string) error {
	_, err := d.conn.Exec(ctx,
		`UPDATE users SET stripe_customer_id = $1, updated_at = NOW() WHERE id = $2`,
		customerID, userID,
	)
	return err
}

func (d *DB) ClearStripeCustomerID(ctx context.Context, userID int64) error {
	_, err := d.conn.Exec(ctx,
		`UPDATE users SET stripe_customer_id = NULL,
			subscription_status = NULL,
			subscription_price_id = NULL,
			updated_at = NOW()
		WHERE id = $1`,
		userID,
	)
	return err
}

func (d *DB) SetSubscriptionByCustomerID(ctx context.Context, stripeCustomerID, status string, priceID *string) error {
	_, err := d.conn.Exec(ctx,
		`UPDATE users SET subscription_status = $1, subscription_price_id = $2, updated_at = NOW() WHERE stripe_customer_id = $3`,
		status, priceID, stripeCustomerID,
	)
	return err
}

func (d *DB) GetSubscriptionStatus(ctx context.Context, userID int64) (string, error) {
	var status *string
	err := d.conn.QueryRow(ctx, `SELECT subscription_status FROM users WHERE id = $1`, userID).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	if status == nil {
		return "", nil
	}
	return *status, nil
}

func (d *DB) GetSubscriptionPriceID(ctx context.Context, userID int64) (string, error) {
	var priceID *string
	err := d.conn.QueryRow(ctx, `SELECT subscription_price_id FROM users WHERE id = $1`, userID).Scan(&priceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	if priceID == nil {
		return "", nil
	}
	return *priceID, nil
}
