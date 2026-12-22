package authmodel

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserDB struct {
	pool *pgxpool.Pool
}

func NewUserDB(ctx context.Context, dsn string) (*UserDB, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return &UserDB{pool: pool}, nil
}

func (db *UserDB) Close() { db.pool.Close() }

func (db *UserDB) CreateUser(ctx context.Context, email, hash string) (int64, error) {
	var id int64
	err := db.pool.QueryRow(ctx, `INSERT INTO users (email, password_hash) VALUES ($1, $2)
		ON CONFLICT (email) DO NOTHING RETURNING id`, email, hash).Scan(&id)
	if err == pgx.ErrNoRows {
		return 0, nil
	}
	return id, err
}

func (db *UserDB) Credentials(ctx context.Context, email string) (int64, string, error) {
	var id int64
	var hash string
	err := db.pool.QueryRow(ctx, "SELECT id, password_hash FROM users WHERE email = $1", email).Scan(&id, &hash)
	if err == pgx.ErrNoRows {
		return 0, "", nil
	}
	return id, hash, err
}
