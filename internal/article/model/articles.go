package articlemodel

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Summary struct {
	ID        int64     `json:"id"`
	AuthorID  int64     `json:"author_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Article struct {
	Summary
	Content string `json:"content"`
}

type Store struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func scanArticle(row pgx.Row) (Article, error) {
	var a Article
	err := row.Scan(&a.ID, &a.AuthorID, &a.Title, &a.Content, &a.CreatedAt, &a.UpdatedAt)
	return a, err
}

func (s *Store) Publish(ctx context.Context, authorID int64, title, content string) (Article, error) {
	return scanArticle(s.pool.QueryRow(ctx, `
		INSERT INTO articles (author_id, title, content) VALUES ($1, $2, $3)
		RETURNING id, author_id, title, content, created_at, updated_at`, authorID, title, content))
}

func (s *Store) Get(ctx context.Context, id int64) (Article, error) {
	return scanArticle(s.pool.QueryRow(ctx, `
		SELECT id, author_id, title, content, created_at, updated_at
		FROM articles WHERE id = $1`, id))
}

func (s *Store) List(ctx context.Context, before int64, limit int) ([]Summary, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, author_id, title, created_at, updated_at FROM articles
		WHERE $1::bigint = 0 OR id < $1 ORDER BY id DESC LIMIT $2`, before, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Summary])
}

func (s *Store) Update(ctx context.Context, id, authorID int64, title, content string) (Article, error) {
	return scanArticle(s.pool.QueryRow(ctx, `
		UPDATE articles SET title = $3, content = $4, updated_at = now()
		WHERE id = $1 AND author_id = $2
		RETURNING id, author_id, title, content, created_at, updated_at`, id, authorID, title, content))
}

func (s *Store) Delete(ctx context.Context, id, authorID int64) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM articles WHERE id = $1 AND author_id = $2", id, authorID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
