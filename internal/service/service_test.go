package service_test

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"
	"urlshortener/internal/domain"
	"urlshortener/internal/model"
	"urlshortener/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockUrlRepository struct {
	mock.Mock
}

func NewMockUrlRepository() *MockUrlRepository {
	return &MockUrlRepository{
		Mock: mock.Mock{},
	}
}

func (m *MockUrlRepository) Save(ctx context.Context, url model.Url) (model.Url, error) {
	args := m.Called(ctx, url)

	return args.Get(0).(model.Url), args.Error(1)
}

func (m *MockUrlRepository) GetByAlias(ctx context.Context, alias string) (model.Url, error) {
	args := m.Called(ctx, alias)

	return args.Get(0).(model.Url), args.Error(1)
}

func (m *MockUrlRepository) GetByOriginalUrl(ctx context.Context, originalUrl string) (model.Url, error) {
	args := m.Called(ctx, originalUrl)

	return args.Get(0).(model.Url), args.Error(1)
}

func TestServiceShortenURL_Success_URLFound(t *testing.T) {
	mockRepo := NewMockUrlRepository()
	serv := service.NewUrlService(mockRepo, slog.New(slog.NewTextHandler(io.Discard, nil)))

	origUrl := "https://www.google.com"
	expectedUrl := model.Url{
		ID:          1,
		OriginalUrl: origUrl,
		Alias:       "Agr83l",
		CreatedAt:   time.Now(),
	}
	mockRepo.On("GetByOriginalUrl", mock.Anything, expectedUrl.OriginalUrl).Return(expectedUrl, nil)
	gotUrl, err := serv.ShortenURL(t.Context(), expectedUrl.OriginalUrl)

	if assert.NoError(t, err) {
		assert.Equal(t, expectedUrl, gotUrl)
	}
	mockRepo.AssertExpectations(t)
}

func TestServiceShortenURL_Success_URLNotFound(t *testing.T) {
	mockRepo := NewMockUrlRepository()
	serv := service.NewUrlService(mockRepo, slog.New(slog.NewTextHandler(io.Discard, nil)))

	origUrl := "https://www.google.com"
	expectedUrl := model.Url{
		ID:          1,
		OriginalUrl: origUrl,
		Alias:       "Agr83l",
		CreatedAt:   time.Now(),
	}
	mockRepo.On("GetByOriginalUrl", mock.Anything, expectedUrl.OriginalUrl).Return(model.Url{}, domain.ErrUrlNotFound)
	mockRepo.On("Save", mock.Anything, mock.MatchedBy(
		func(url model.Url) bool {
			return url.OriginalUrl == origUrl
		},
	)).Return(expectedUrl, nil)
	gotUrl, err := serv.ShortenURL(t.Context(), expectedUrl.OriginalUrl)

	if assert.NoError(t, err) {
		assert.Equal(t, expectedUrl, gotUrl)
	}
	mockRepo.AssertExpectations(t)
}

func TestServiceShortenURL_Error_EmptyURL(t *testing.T) {
	mockRepo := NewMockUrlRepository()
	serv := service.NewUrlService(mockRepo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	_, err := serv.ShortenURL(t.Context(), "")
	require.ErrorIs(t, err, domain.ErrInvalidURL)
	mockRepo.AssertNotCalled(t, "GetByOriginalUrl")
}

func TestServiceShortenURL_Success_RetryAfterCollision(t *testing.T) {
	mockRepo := NewMockUrlRepository()
	serv := service.NewUrlService(mockRepo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	origUrl := "https://www.google.com"
	expectedUrl := model.Url{
		ID:          1,
		OriginalUrl: origUrl,
		Alias:       "Agr83l",
		CreatedAt:   time.Now(),
	}
	mockRepo.On("GetByOriginalUrl", mock.Anything, expectedUrl.OriginalUrl).Return(model.Url{}, domain.ErrUrlNotFound)
	mockRepo.On("Save", mock.Anything, mock.MatchedBy(
		func(url model.Url) bool {
			return url.OriginalUrl == origUrl
		},
	)).Return(model.Url{}, domain.ErrAliasCollision).Once()
	mockRepo.On("Save", mock.Anything, mock.MatchedBy(
		func(url model.Url) bool {
			return url.OriginalUrl == origUrl
		},
	)).Return(expectedUrl, nil).Once()
	gotUrl, err := serv.ShortenURL(t.Context(), origUrl)
	if assert.NoError(t, err) {
		assert.Equal(t, expectedUrl, gotUrl)
	}
	mockRepo.AssertNumberOfCalls(t, "Save", 2)
	mockRepo.AssertExpectations(t)
}

func TestServiceShortenURL_Error_AllRetryCollision(t *testing.T) {
	mockRepo := NewMockUrlRepository()
	serv := service.NewUrlService(mockRepo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	origUrl := "https://www.google.com"
	expectedUrl := model.Url{
		ID:          1,
		OriginalUrl: origUrl,
		Alias:       "Agr83l",
		CreatedAt:   time.Now(),
	}
	mockRepo.On("GetByOriginalUrl", mock.Anything, expectedUrl.OriginalUrl).Return(model.Url{}, domain.ErrUrlNotFound)
	mockRepo.On("Save", mock.Anything, mock.MatchedBy(
		func(url model.Url) bool {
			return url.OriginalUrl == origUrl
		},
	)).Return(model.Url{}, domain.ErrAliasCollision)
	_, err := serv.ShortenURL(t.Context(), origUrl)
	require.ErrorIs(t, err, domain.ErrMaxRetry)
	mockRepo.AssertNumberOfCalls(t, "Save", 5)
	mockRepo.AssertExpectations(t)
}

func TestServiceGetByAlias_Error_EmptyAlias(t *testing.T) {
	mockRepo := NewMockUrlRepository()
	serv := service.NewUrlService(mockRepo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	_, err := serv.GetByAlias(t.Context(), "")
	require.ErrorIs(t, err, domain.ErrInvalidAlias)
	mockRepo.AssertNotCalled(t, "GetByAlias")
	mockRepo.AssertExpectations(t)
}

func TestServiceGetByAlias_Success(t *testing.T) {
	mockRepo := NewMockUrlRepository()
	serv := service.NewUrlService(mockRepo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	alias := "GflkR4"
	expectedUrl := model.Url{
		ID:          1,
		OriginalUrl: "google.com",
		Alias:       alias,
		CreatedAt:   time.Now(),
	}
	mockRepo.On("GetByAlias", mock.Anything, alias).Return(expectedUrl, nil)
	gotUrl, err := serv.GetByAlias(t.Context(), alias)
	if assert.NoError(t, err) {
		assert.Equal(t, expectedUrl, gotUrl)
	}
	mockRepo.AssertExpectations(t)
}

func TestServiceGetByAlias_Error_UrlNotFound(t *testing.T) {
	mockRepo := NewMockUrlRepository()
	serv := service.NewUrlService(mockRepo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	alias := "GflkR4"
	mockRepo.On("GetByAlias", mock.Anything, alias).Return(model.Url{}, domain.ErrUrlNotFound)
	_, err := serv.GetByAlias(t.Context(), alias)
	require.ErrorIs(t, err, domain.ErrUrlNotFound)
	mockRepo.AssertExpectations(t)
}
