package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"urlshortener/internal/domain"
	"urlshortener/internal/model"
	"urlshortener/internal/pkg/random"
)

type UrlRepository interface {
	Save(ctx context.Context, url model.Url) (model.Url, error)
	GetByAlias(ctx context.Context, alias string) (model.Url, error)
	GetByOriginalUrl(ctx context.Context, originalUrl string) (model.Url, error)
}

type UrlService struct {
	repo   UrlRepository
	logger *slog.Logger
}

func NewUrlService(repo UrlRepository, logger *slog.Logger) *UrlService {
	return &UrlService{
		repo:   repo,
		logger: logger,
	}
}

func (s *UrlService) ShortenURL(ctx context.Context, originalUrl string) (model.Url, error) {
	parsedURL, err := url.ParseRequestURI(originalUrl)
	if err != nil || parsedURL.Scheme == "" {
		return model.Url{}, domain.ErrInvalidURL
	}

	existingURL, err := s.repo.GetByOriginalUrl(ctx, originalUrl)
	if err == nil {
		return existingURL, nil
	}
	if !errors.Is(err, domain.ErrUrlNotFound) {
		s.logger.ErrorContext(ctx, "failed to get existingURL", slog.Any("error: ", err))
		return model.Url{}, err
	}
	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		newUrl := model.Url{
			OriginalUrl: originalUrl,
			Alias:       random.CreateAlias(6),
		}
		savedUrl, err := s.repo.Save(ctx, newUrl)
		if err == nil {
			return savedUrl, nil
		}
		s.logger.WarnContext(ctx, "alias collision or save error, retrying",
			slog.String("alias", newUrl.Alias),
			slog.Int("attempt", i+1),
		)
	}
	return model.Url{}, fmt.Errorf("after %d attempts: %w", maxRetries, domain.ErrMaxRetry)
}

func (s *UrlService) GetByAlias(ctx context.Context, alias string) (model.Url, error) {
	if alias == "" {
		return model.Url{}, domain.ErrInvalidAlias
	}

	url, err := s.repo.GetByAlias(ctx, alias)
	if err != nil {
		if errors.Is(err, domain.ErrUrlNotFound) {
			return model.Url{}, err
		}
		s.logger.ErrorContext(ctx, "failed to get url by alias",
			slog.String("alias", alias),
			slog.Any("error", err),
		)
		return model.Url{}, fmt.Errorf("GetByAlias error: %w", err)
	}
	return url, nil
}
