package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"urlshortener/internal/config"
	"urlshortener/internal/handler"
	"urlshortener/internal/repository"
	"urlshortener/internal/service"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	addr := ":8000"
	cfg := config.MustLoad()
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name)
	urlLogger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	pool, err := repository.NewPostgresPool(context.Background(), dsn, urlLogger)
	if err != nil {
		panic(fmt.Errorf("can't create pool err: %w", err))
	}
	urlRepo := repository.NewPostgresRepository(pool, urlLogger)
	urlService := service.NewUrlService(urlRepo, urlLogger)
	urlHandler := handler.NewUrlHandler(urlService, urlLogger)

	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Post("/save", urlHandler.Shorten)
	r.Get("/{alias}", urlHandler.RedirectByAlias)

	urlLogger.Info("Starting server! on localhost", slog.String("address", addr))

	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.ListenAndServe()
	}()
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-serverErr:
		urlLogger.Error("server error", slog.Any("error", err))
		pool.Close()
		os.Exit(1)
	case sig := <-sigChan:
		urlLogger.Info("shutdown signal received", slog.Any("signal", sig))
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := srv.Shutdown(ctx)
		pool.Close()
		if err != nil {
			urlLogger.Error("error while shutdown", slog.Any("err", err))
		}
	}
}
