package recipes

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"recipe-capture/internal/api/middleware"
	domain "recipe-capture/internal/domain/recipe"
)

func TestRegister_Integration(t *testing.T) {
	service := stubService{
		fetchFunc: func(ctx context.Context, url string) (domain.Recipe, error) {
			return domain.Recipe{
				ID:        "recipe-456",
				Title:     "Integration Stew",
				SourceURL: url,
				FetchedAt: time.Date(2024, 2, 3, 4, 5, 6, 0, time.UTC),
			}, nil
		},
	}

	mux := http.NewServeMux()
	Register(mux, service)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := middleware.RequestID(middleware.Logging(logger)(mux))

	reqBody := bytes.NewBufferString(`{"url":"https://integration.test/recipe"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/recipes:fetch", reqBody)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "req-integration")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var payload fetchResponse
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if payload.RequestID != "req-integration" {
		t.Fatalf("expected request id req-integration, got %s", payload.RequestID)
	}
	if payload.Recipe.ID != "recipe-456" {
		t.Fatalf("expected recipe id recipe-456, got %s", payload.Recipe.ID)
	}
	if payload.Recipe.Source.URL != "https://integration.test/recipe" {
		t.Fatalf("unexpected source url: %s", payload.Recipe.Source.URL)
	}
}
