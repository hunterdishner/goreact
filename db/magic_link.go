package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// MagicLinkConsumeResult is returned after a successful one-time token redemption.
type MagicLinkConsumeResult struct {
	UserID      int64
	SendWelcome bool
}

func (d *DB) InsertMagicLinkToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time, sendWelcome bool) error {
	const q = `
		INSERT INTO magic_link_tokens (user_id, token_hash, expires_at, send_welcome)
		VALUES ($1, $2, $3, $4);
	`
	_, err := d.conn.Exec(ctx, q, userID, tokenHash, expiresAt, sendWelcome)
	return err
}

func (d *DB) ConsumeMagicLinkToken(ctx context.Context, tokenHash string) (MagicLinkConsumeResult, error) {
	const q = `
		UPDATE magic_link_tokens
		SET used_at = NOW()
		WHERE token_hash = $1
		  AND used_at IS NULL
		  AND expires_at > NOW()
		RETURNING user_id, send_welcome;
	`
	var out MagicLinkConsumeResult
	err := d.conn.QueryRow(ctx, q, tokenHash).Scan(&out.UserID, &out.SendWelcome)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return MagicLinkConsumeResult{}, pgx.ErrNoRows
		}
		return MagicLinkConsumeResult{}, err
	}
	return out, nil
}

func (d *DB) DeleteExpiredMagicLinkTokens(ctx context.Context) (int64, error) {
	const q = `
		DELETE FROM magic_link_tokens
		WHERE expires_at <= NOW();
	`
	tag, err := d.conn.Exec(ctx, q)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
