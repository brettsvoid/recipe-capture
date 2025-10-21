package recipes

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"recipe-capture/internal/api/middleware"
	domain "recipe-capture/internal/domain/recipe"
	"recipe-capture/internal/recipes"
)

type stubService struct {
	fetchFunc func(ctx context.Context, url string) (domain.Recipe, error)
}

func (s stubService) Fetch(ctx context.Context, url string) (domain.Recipe, error) {
	if s.fetchFunc != nil {
		return s.fetchFunc(ctx, url)
	}
	return domain.Recipe{}, nil
}

func TestFetchHandler_Success(t *testing.T) {
	service := stubService{
		fetchFunc: func(ctx context.Context, url string) (domain.Recipe, error) {
			if url != "https://example.com/recipe" {
				t.Fatalf("unexpected url: %s", url)
			}
			return domain.Recipe{
				ID:           "recipe-123",
				Title:        "Example Pie",
				Description:  "A tasty treat",
				Author:       "Chef Bot",
				ImageURL:     "https://example.com/pie.jpg",
				Language:     "en-US",
				Ingredients:  []string{"1 cup flour"},
				Instructions: []string{"Mix ingredients"},
				Yield:        "1 pie",
				TotalTime:    90 * time.Minute,
				Tags:         []string{"Dessert"},
				SourceURL:    "https://example.com/recipe",
				FetchedAt:    time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
			}, nil
		},
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := middleware.RequestID(middleware.Logging(logger)(fetchHandler(service)))

	body := bytes.NewBufferString(`{"url":"https://example.com/recipe"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/recipes:fetch", body)
	req.Header.Set("X-Request-ID", "req-123")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if contentType := rec.Header().Get("Content-Type"); contentType != "application/json" {
		t.Fatalf("expected content-type application/json, got %s", contentType)
	}

	var resp fetchResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if resp.RequestID != "req-123" {
		t.Fatalf("expected request id req-123, got %s", resp.RequestID)
	}
	if resp.Recipe.ID != "recipe-123" || resp.Recipe.Title != "Example Pie" {
		t.Fatalf("unexpected recipe payload: %+v", resp.Recipe)
	}
	if resp.Recipe.TotalTimeSeconds != int((90 * time.Minute).Seconds()) {
		t.Fatalf("unexpected total time seconds: %d", resp.Recipe.TotalTimeSeconds)
	}
	if resp.Recipe.Source.URL != "https://example.com/recipe" {
		t.Fatalf("unexpected source url: %s", resp.Recipe.Source.URL)
	}
}

func TestFetchHandler_ValidationErrors(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := middleware.RequestID(middleware.Logging(logger)(fetchHandler(stubService{})))

	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
	}{
		{
			name:       "method not allowed",
			method:     http.MethodGet,
			body:       "",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "empty body",
			method:     http.MethodPost,
			body:       "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing url",
			method:     http.MethodPost,
			body:       `{}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reqBody io.Reader
			if tt.body != "" {
				reqBody = bytes.NewBufferString(tt.body)
			}
			req := httptest.NewRequest(tt.method, "/v1/recipes:fetch", reqBody)
			resp := httptest.NewRecorder()

			handler.ServeHTTP(resp, req)

			if resp.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, resp.Code)
			}

			if tt.method != http.MethodGet {
				var problem problemResponse
				if err := json.NewDecoder(resp.Body).Decode(&problem); err != nil {
					t.Fatalf("decode problem response failed: %v", err)
				}
				if problem.Code == "" {
					t.Fatalf("expected problem code, got empty")
				}
			}
		})
	}
}

func TestFetchHandler_ServiceErrors(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{
			name:       "invalid url",
			err:        recipes.ErrInvalidURL,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "unsupported site",
			err:        recipes.ErrUnsupportedSite,
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name:       "scrape failed",
			err:        recipes.ErrScrapeFailed,
			wantStatus: http.StatusBadGateway,
		},
		{
			name:       "context canceled",
			err:        context.Canceled,
			wantStatus: http.StatusRequestTimeout,
		},
		{
			name:       "deadline exceeded",
			err:        context.DeadlineExceeded,
			wantStatus: http.StatusGatewayTimeout,
		},
		{
			name:       "unknown error",
			err:        errors.New("boom"),
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			handler := middleware.RequestID(middleware.Logging(logger)(fetchHandler(stubService{
				fetchFunc: func(ctx context.Context, url string) (domain.Recipe, error) {
					return domain.Recipe{}, tt.err
				},
			})))

			req := httptest.NewRequest(http.MethodPost, "/v1/recipes:fetch", bytes.NewBufferString(`{"url":"https://example.com/recipe"}`))
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}

			var problem problemResponse
			if err := json.NewDecoder(rec.Body).Decode(&problem); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if problem.Status != tt.wantStatus {
				t.Fatalf("expected problem status %d, got %d", tt.wantStatus, problem.Status)
			}
			if problem.Code == "" {
				t.Fatalf("expected error code, got empty")
			}
		})
	}
}
