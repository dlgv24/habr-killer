package main

import (
	"context"
	"log"
	"net/http"
	"time"

	articlehandler "github.com/dlgv24/habr-killer/internal/article/handler"
	articlemodel "github.com/dlgv24/habr-killer/internal/article/model"
	articleservice "github.com/dlgv24/habr-killer/internal/article/service"
	"github.com/dlgv24/habr-killer/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.LoadArticleConfig()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		cancel()
		return err
	}
	defer pool.Close()
	err = pool.Ping(ctx)
	cancel()
	if err != nil {
		return err
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer, middleware.Timeout(15*time.Second))
	auth := articleservice.NewAuthClient(cfg.AuthServiceURL)
	router.Mount("/", articlehandler.Routes(articlemodel.New(pool), auth))
	server := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 20 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Printf("article listening on %s", server.Addr)
	return server.ListenAndServe()
}
