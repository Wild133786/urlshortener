package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"urlshortener/internal/domain"
	"urlshortener/internal/handler"
	"urlshortener/internal/model"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockUrlService struct {
	mock.Mock
}

func NewMockUrlService() *MockUrlService {
	return &MockUrlService{
		Mock: mock.Mock{},
	}
}

func (m *MockUrlService) ShortenURL(ctx context.Context, originalUrl string) (model.Url, error) {
	args := m.Called(ctx, originalUrl)

	return args.Get(0).(model.Url), args.Error(1)
}

func (m *MockUrlService) GetByAlias(ctx context.Context, alias string) (model.Url, error) {
	args := m.Called(ctx, alias)

	return args.Get(0).(model.Url), args.Error(1)
}

func TestHandlerShorten_Success(t *testing.T) {
	mockServ := NewMockUrlService()
	handl := handler.NewUrlHandler(mockServ, slog.New(slog.NewTextHandler(io.Discard, nil)))
	originalUrl := "https://example.com"
	alias := "KOrtK1"
	expectedUrl := model.Url{
		ID:          1,
		OriginalUrl: originalUrl,
		Alias:       alias,
	}

	mockServ.On("ShortenURL", mock.Anything, originalUrl).Return(expectedUrl, nil)

	rec := httptest.NewRecorder()
	reqBody := handler.ShortenRequest{
		URL: "https://example.com",
	}
	bodyBytes, err := json.Marshal(reqBody)
	require.NoError(t, err)
	body := bytes.NewReader(bodyBytes)
	req := httptest.NewRequest(http.MethodPost, "/save", body)

	handl.Shorten(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var respBody handler.ShortenResponse
	err = json.NewDecoder(rec.Body).Decode(&respBody)
	require.NoError(t, err)
	require.Equal(t, expectedUrl.Alias, respBody.Alias)
	require.Equal(t, expectedUrl.OriginalUrl, respBody.OriginalUrl)

	mockServ.AssertExpectations(t)
}

func TestHandlerShorten_Error_InvalidJSON(t *testing.T) {
	mockServ := NewMockUrlService()
	handl := handler.NewUrlHandler(mockServ, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()
	body := strings.NewReader(`{invalid josn`)
	req := httptest.NewRequest(http.MethodPost, "/save", body)
	handl.Shorten(rec, req)
	require.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandlerShorten_Error_InvalidURL(t *testing.T) {
	mockServ := NewMockUrlService()
	handl := handler.NewUrlHandler(mockServ, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()

	requestUrl := handler.ShortenRequest{
		URL: "https://example.com",
	}
	bytesBody, err := json.Marshal(requestUrl)
	assert.NoError(t, err)
	body := bytes.NewReader(bytesBody)
	req := httptest.NewRequest(http.MethodPost, "/save", body)

	mockServ.On("ShortenURL", mock.Anything, requestUrl.URL).Return(model.Url{}, domain.ErrInvalidURL)
	handl.Shorten(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandlerShorten_Error_InternalServerError(t *testing.T) {
	mockServ := NewMockUrlService()
	handl := handler.NewUrlHandler(mockServ, slog.New(slog.NewTextHandler(io.Discard, nil)))
	rec := httptest.NewRecorder()

	requestUrl := handler.ShortenRequest{
		URL: "https://example.com",
	}
	bytesBody, err := json.Marshal(requestUrl)
	assert.NoError(t, err)
	body := bytes.NewReader(bytesBody)
	req := httptest.NewRequest(http.MethodPost, "/save", body)

	mockServ.On("ShortenURL", mock.Anything, requestUrl.URL).Return(model.Url{}, errors.New("internal server error"))
	handl.Shorten(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestHandlerRedirectByAlias_Success(t *testing.T) {
	mockServ := NewMockUrlService()
	handl := handler.NewUrlHandler(mockServ, slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := chi.NewRouter()
	router.Get("/{alias}", handl.RedirectByAlias)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/KOrtK1", nil)

	mockServ.On("GetByAlias", mock.Anything, "KOrtK1").Return(model.Url{}, nil)

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusFound, rec.Code)
}

func TestHandlerRedirectByAlias_Error_NotFound(t *testing.T) {
	mockServ := NewMockUrlService()
	handl := handler.NewUrlHandler(mockServ, slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := chi.NewRouter()
	router.Get("/{alias}", handl.RedirectByAlias)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/KOrtK1", nil)

	mockServ.On("GetByAlias", mock.Anything, "KOrtK1").Return(model.Url{}, domain.ErrUrlNotFound)

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestHandlerRedirectByAlias_Error_InvalidAlias(t *testing.T) {
	mockServ := NewMockUrlService()
	handl := handler.NewUrlHandler(mockServ, slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := chi.NewRouter()
	router.Get("/{alias}", handl.RedirectByAlias)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/KOrtK1", nil)
	mockServ.On("GetByAlias", mock.Anything, "KOrtK1").Return(model.Url{}, domain.ErrInvalidAlias)

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestHandlerRedirectByAlias_Error_InternalServerError(t *testing.T) {
	mockServ := NewMockUrlService()
	handl := handler.NewUrlHandler(mockServ, slog.New(slog.NewTextHandler(io.Discard, nil)))
	router := chi.NewRouter()
	router.Get("/{alias}", handl.RedirectByAlias)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/KOrtK1", nil)
	mockServ.On("GetByAlias", mock.Anything, "KOrtK1").Return(model.Url{}, errors.New("internal server error"))

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}
