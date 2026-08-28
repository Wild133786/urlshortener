package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"urlshortener/internal/domain"
	"urlshortener/internal/model"

	"github.com/go-chi/chi/v5"
)

type UrlService interface {
	ShortenURL(ctx context.Context, originalUrl string) (model.Url, error)
	GetByAlias(ctx context.Context, alias string) (model.Url, error)
}

type UrlHandler struct {
	service UrlService
	logger  *slog.Logger
}

func NewUrlHandler(service UrlService, logger *slog.Logger) *UrlHandler {
	return &UrlHandler{
		service: service,
		logger:  logger,
	}
}

func (h *UrlHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	savedUrl, err := h.service.ShortenURL(r.Context(), req.URL)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidURL) {
			h.respondError(w, http.StatusBadRequest, "invalid url")
			return
		}
		h.logger.ErrorContext(r.Context(), "failed service shorten request",
			slog.Any("error", err),
			slog.String("request_url", req.URL),
		)
		h.respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}
	var urlResponse ShortenResponse
	urlResponse.Alias = savedUrl.Alias
	urlResponse.OriginalUrl = savedUrl.OriginalUrl

	h.respondJSON(w, http.StatusCreated, urlResponse)
}

func (h *UrlHandler) RedirectByAlias(w http.ResponseWriter, r *http.Request) {
	alias := chi.URLParam(r, "alias")
	savedUrl, err := h.service.GetByAlias(r.Context(), alias)
	if err != nil {
		if errors.Is(err, domain.ErrUrlNotFound) {
			h.respondError(w, http.StatusNotFound, "alias not found")
			return
		}
		if errors.Is(err, domain.ErrInvalidAlias) {
			h.respondError(w, http.StatusBadRequest, "invalid alias")
			return
		}
		h.logger.ErrorContext(r.Context(), "Get by alias error",
			slog.Any("error", err),
			slog.String("alias", alias),
		)
		h.respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	http.Redirect(w, r, savedUrl.OriginalUrl, http.StatusFound)
}

func (h *UrlHandler) respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *UrlHandler) respondError(w http.ResponseWriter, status int, message string) {
	h.respondJSON(w, status, ErrorResponse{Error: message})
}
