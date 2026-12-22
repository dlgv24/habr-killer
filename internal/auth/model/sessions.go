package authmodel

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

func (db *UserDB) CreateSession(ctx context.Context, id string, userID int64, hash []byte, expires time.Time) error {
	_, err := db.pool.Exec(ctx, `INSERT INTO auth_sessions (id, user_id, refresh_hash, expires_at)
		VALUES ($1, $2, $3, $4)`, id, userID, hash, expires)
	return err
}

func (db *UserDB) Rotate(ctx context.Context, oldHash, newHash []byte) (string, int64, error) {
	var id string
	var userID int64
	err := db.pool.QueryRow(ctx, `UPDATE auth_sessions SET refresh_hash = $2
		WHERE refresh_hash = $1 AND expires_at > now() RETURNING id, user_id`, oldHash, newHash).Scan(&id, &userID)
	if err == pgx.ErrNoRows {
		return "", 0, nil
	}
	return id, userID, err
}

func (db *UserDB) Active(ctx context.Context, id string, userID int64) (bool, error) {
	var active bool
	err := db.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM auth_sessions
		WHERE id = $1 AND user_id = $2 AND expires_at > now())`, id, userID).Scan(&active)
	return active, err
}

func (db *UserDB) DeleteSession(ctx context.Context, hash []byte) error {

	_, err := db.pool.Exec(ctx, "DELETE FROM auth_sessions WHERE refresh_hash = $1", hash)
	return err
}
