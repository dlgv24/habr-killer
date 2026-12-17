package authmodel

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserDB struct {
	pool *pgxpool.Pool
}

func NewUserDB(ctx context.Context, dsl string) (*UserDB, error) {
	pool, err := pgxpool.New(context.Background(), dsl)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return &UserDB{pool: pool}, nil
}
