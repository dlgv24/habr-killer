package main

import (
	"context"
	"log"
	"net/http"
	"time"

	authhandler "github.com/dlgv24/habr-killer/internal/auth/handler"
	authmodel "github.com/dlgv24/habr-killer/internal/auth/model"
	authservice "github.com/dlgv24/habr-killer/internal/auth/service"
	"github.com/dlgv24/habr-killer/internal/config"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	_ "github.com/joho/godotenv/autoload"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.LoadAuthConfig()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	db, err := authmodel.NewUserDB(ctx, cfg.DatabaseURL)
	cancel()
	if err != nil {
		return err
	}
	defer db.Close()

	router := chi.NewRouter()
	router.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer, middleware.Timeout(15*time.Second))
	router.Mount("/auth", authhandler.Routes(authservice.New(db, cfg.JWTSecret)))

	server := http.Server{
		Addr: ":" + cfg.Port, Handler: router,
		ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second,
	}
	log.Printf("auth listening on %s", server.Addr)
	return server.ListenAndServe()
}
