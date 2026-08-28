package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"urlshortener/internal/domain"
	"urlshortener/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context, dsn string, logger *slog.Logger) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		logger.Error("ParseConfig error: ", slog.Any("error", err))
		return nil, fmt.Errorf("ParseConfig error: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MinConns = 2
	cfg.MaxConnIdleTime = 15 * time.Minute
	cfg.MaxConnLifetime = 1 * time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		logger.Error("NewWithConfig error: ", slog.Any("error", err))
		return nil, fmt.Errorf("NewWithConfig error: %w", err)
	}

	err = pool.Ping(ctx)
	if err != nil {
		pool.Close()
		logger.Error("db not avilible: ", slog.Any("error", err))
		return nil, fmt.Errorf("db not avilible: %w", err)
	}
	return pool, nil
}

type UrlPostgresRepository struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
}

func NewPostgresRepository(pool *pgxpool.Pool, logger *slog.Logger) *UrlPostgresRepository {
	return &UrlPostgresRepository{
		pool:   pool,
		logger: logger,
	}
}

func (r *UrlPostgresRepository) Save(ctx context.Context, url model.Url) (model.Url, error) {
	query := `
		INSERT INTO urls (original_url, alias)
		VALUES ($1, $2)
		RETURNING id, created_at
	`
	err := r.pool.QueryRow(ctx, query, url.OriginalUrl, url.Alias).Scan(
		&url.ID,
		&url.CreatedAt,
	)
	if err != nil {
		return model.Url{}, fmt.Errorf("save error: %w", err)
	}
	return url, nil
}
func (r *UrlPostgresRepository) GetByAlias(ctx context.Context, alias string) (model.Url, error) {
	query := `
		SELECT id, original_url, alias, created_at
		FROM urls
		WHERE alias = $1
	`
	var url model.Url
	err := r.pool.QueryRow(ctx, query, alias).Scan(
		&url.ID,
		&url.OriginalUrl,
		&url.Alias,
		&url.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Url{}, domain.ErrUrlNotFound
		}
		return model.Url{}, fmt.Errorf("query error: %w", err)
	}
	return url, nil
}

func (r *UrlPostgresRepository) GetByOriginalUrl(ctx context.Context, originalUrl string) (model.Url, error) {
	query := `
		SELECT id, original_url, alias, created_at
		FROM urls 
		WHERE original_url = $1
	`
	var url model.Url
	err := r.pool.QueryRow(ctx, query, originalUrl).Scan(
		&url.ID,
		&url.OriginalUrl,
		&url.Alias,
		&url.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return url, domain.ErrUrlNotFound
		}
		return model.Url{}, fmt.Errorf("query error: %w", err)
	}
	return url, nil
}
