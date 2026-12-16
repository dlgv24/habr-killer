package model

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserDB struct {
	pool *pgxpool.Pool
}

func NewUserDB() *UserDB {
	pool, err := pgxpool.New(context.Background(), dsl)
}
