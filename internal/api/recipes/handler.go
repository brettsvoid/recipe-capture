package recipes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"recipe-capture/internal/api/middleware"
	domain "recipe-capture/internal/domain/recipe"
	svc "recipe-capture/internal/recipes"
)

const (
	codeInvalidRequest   = "invalid_request"
	codeInvalidURL       = "invalid_url"
	codeUnsupportedSite  = "unsupported_site"
	codeScrapeFailed     = "scrape_failed"
	codeTimeout          = "timeout"
	codeCanceled         = "canceled"
	codeMethodNotAllowed = "method_not_allowed"
	codeInternalError    = "internal_error"
)

func fetchHandler(service svc.Service) http.Handler {
	if service == nil {
		panic("recipes: service must not be nil")
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logger := middleware.LoggerFromContext(r.Context())

		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			if logger != nil {
				logger.Warn("method not allowed")
			}
			renderProblem(w, r, http.StatusMethodNotAllowed, codeMethodNotAllowed, "only POST is allowed")
			return
		}

		defer r.Body.Close()

		req, err := decodeFetchRequest(r.Body)
		if err != nil {
			if logger != nil {
				logger.Warn("invalid fetch request payload", "error", err)
			}
			renderProblem(w, r, http.StatusBadRequest, codeInvalidRequest, err.Error())
			return
		}

		if strings.TrimSpace(req.URL) == "" {
			if logger != nil {
				logger.Warn("fetch request missing url")
			}
			renderProblem(w, r, http.StatusBadRequest, codeInvalidURL, "url is required")
			return
		}

		result, err := service.Fetch(r.Context(), req.URL)
		if err != nil {
			if logger != nil {
				logger.Warn("recipe fetch failed", "url", req.URL, "error", err)
			}
			handleServiceError(w, r, err)
			return
		}

		resp := fetchResponse{
			RequestID: middleware.RequestIDFromContext(r.Context()),
			Recipe:    buildRecipeDTO(result),
		}

		if logger != nil {
			logger.Info("recipe fetched successfully",
				"recipe_id", result.ID,
				"title", result.Title,
				"url", result.SourceURL,
			)
		}

		writeJSON(w, http.StatusOK, resp)
	})
}

func decodeFetchRequest(body io.Reader) (fetchRequest, error) {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	var req fetchRequest
	if err := decoder.Decode(&req); err != nil {
		if errors.Is(err, io.EOF) {
			return fetchRequest{}, errors.New("body must not be empty")
		}
		return fetchRequest{}, err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return fetchRequest{}, errors.New("body must contain a single JSON object")
	}

	return req, nil
}

func handleServiceError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, svc.ErrInvalidURL):
		renderProblem(w, r, http.StatusBadRequest, codeInvalidURL, "url must be a valid absolute URL")
	case errors.Is(err, svc.ErrUnsupportedSite):
		renderProblem(w, r, http.StatusUnprocessableEntity, codeUnsupportedSite, "no recipe found at the provided url")
	case errors.Is(err, svc.ErrScrapeFailed):
		renderProblem(w, r, http.StatusBadGateway, codeScrapeFailed, "failed to scrape recipe from the provided url")
	case errors.Is(err, context.DeadlineExceeded):
		renderProblem(w, r, http.StatusGatewayTimeout, codeTimeout, "timeout retrieving recipe from the upstream site")
	case errors.Is(err, context.Canceled):
		renderProblem(w, r, http.StatusRequestTimeout, codeCanceled, "request was canceled before completion")
	default:
		renderProblem(w, r, http.StatusInternalServerError, codeInternalError, "unexpected error fetching recipe")
	}
}

func buildRecipeDTO(r domain.Recipe) recipeDTO {
	dto := recipeDTO{
		ID:    r.ID,
		Title: r.Title,
		Source: sourceDTO{
			URL:       r.SourceURL,
			FetchedAt: r.FetchedAt,
		},
	}

	if r.Description != "" {
		dto.Description = r.Description
	}
	if r.Author != "" {
		dto.Author = r.Author
	}
	if r.ImageURL != "" {
		dto.ImageURL = r.ImageURL
	}
	if r.Language != "" {
		dto.Language = r.Language
	}
	if len(r.Ingredients) > 0 {
		dto.Ingredients = append([]string(nil), r.Ingredients...)
	}
	if len(r.Instructions) > 0 {
		dto.Instructions = append([]string(nil), r.Instructions...)
	}
	if r.Yield != "" {
		dto.Yield = r.Yield
	}
	if r.TotalTime > 0 {
		dto.TotalTimeSeconds = int(r.TotalTime.Seconds())
	}
	if len(r.Tags) > 0 {
		dto.Tags = append([]string(nil), r.Tags...)
	}

	return dto
}

type problemResponse struct {
	RequestID string `json:"requestId,omitempty"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	Status    int    `json:"status"`
}

func renderProblem(w http.ResponseWriter, r *http.Request, status int, code, message string) {
	resp := problemResponse{
		RequestID: middleware.RequestIDFromContext(r.Context()),
		Code:      code,
		Message:   message,
		Status:    status,
	}

	writeJSON(w, status, resp)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(payload); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}
