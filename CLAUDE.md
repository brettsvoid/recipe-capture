# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Recipe-capture is a Go HTTP service that fetches and normalizes recipes from external websites. The service scrapes recipe data (ingredients, instructions, metadata) from URLs and returns structured JSON. It uses the `github.com/kkyr/go-recipe` library as its scraping provider.

## Architecture

The codebase follows a layered architecture:

- **cmd/recipe-capture/main.go**: HTTP server entry point with graceful shutdown. Wires together config, logging, middleware, service layer, and HTTP handlers.
- **internal/domain/recipe**: Core domain model (`Recipe`) containing normalized recipe data independent of external formats.
- **internal/recipes**: Service layer (`Service` interface) that orchestrates URL validation, provider calls, tag normalization, and domain object construction. Uses functional options pattern (`WithClock`, `WithIDGenerator`) for test injection.
- **internal/providers/recipefetcher**: Provider abstraction layer defining the `Provider` interface and raw `Recipe` struct. The `gorecipe.go` implementation wraps the third-party library.
- **internal/api/recipes**: HTTP layer with handlers, DTOs, and routing. Converts service errors to appropriate HTTP status codes and problem responses (RFC 7807 style).
- **internal/api/middleware**: Request ID, structured logging, and panic recovery middleware. Attaches logger and request ID to context for downstream use. Recovery middleware catches panics and logs stack traces.
- **internal/config**: Environment-based configuration with sensible defaults. Supports `HTTP_HOST`, `HTTP_PORT`, `HTTP_READ_TIMEOUT`, `HTTP_WRITE_TIMEOUT`, `HTTP_IDLE_TIMEOUT`, and `LOG_LEVEL`.
- **internal/logging**: Structured JSON logger using `log/slog`.

## Key Development Commands

**Build and Run**
```bash
go build ./...                    # Verify all packages compile
go run ./cmd/recipe-capture       # Start the HTTP server (default port 8080)
HTTP_PORT=3000 go run ./cmd/recipe-capture  # Run with custom port
```

**Testing**
```bash
go test ./...                     # Run all tests
go test -v ./...                  # Run with verbose output
go test -cover ./...              # Run with coverage
go test -run TestName ./...       # Run specific test by name
go test ./internal/recipes        # Run tests for specific package
```

**Code Quality**
```bash
go fmt ./...                      # Format all code
go vet ./...                      # Run static analysis
```

## Coding Conventions

- Use `gofmt` for all formatting (tabs for indentation, standard brace placement)
- Follow camelCase for unexported identifiers and PascalCase for exported names
- Avoid stutter: prefer `recipe.Store` over `recipe.RecipeStore`, and `Store.Get()` over `Store.GetRecipe()`
- Document all exported types and functions with comments starting with the identifier name
- Keep files small and align packages around a single responsibility
- Group related types, constructors, and methods together

## Testing Patterns

- Write table-driven tests using the standard `testing` package with `_test.go` suffix
- Focus on testing **exported behavior**, **error paths**, and **edge cases** rather than chasing coverage percentages
- Use `go test -cover ./...` to identify untested code paths, not as a target to hit
- Service layer tests use functional options to inject deterministic clocks and ID generators for reproducible assertions
- Handler tests use `httptest.ResponseRecorder` to test HTTP responses without network
- Integration tests (e.g., `handler_test.go`, `integration_test.go`) verify end-to-end flows
- Use interfaces for testability rather than mocking frameworks
- Keep test fixtures and golden files in `testdata/` directory
- Name tests `TestFunctionName` or `TestFunctionName_condition` following Go conventions

## HTTP API

**Endpoint**: `POST /v1/recipes:fetch`

**Request**:
```json
{
  "url": "https://example.com/recipe"
}
```

**Response** (200 OK):
```json
{
  "requestId": "uuid",
  "recipe": {
    "id": "uuid",
    "title": "Recipe Title",
    "description": "...",
    "author": "...",
    "imageURL": "...",
    "language": "en",
    "ingredients": ["..."],
    "instructions": ["..."],
    "yield": "4 servings",
    "totalTimeSeconds": 3600,
    "tags": ["category", "cuisine"],
    "source": {
      "url": "https://example.com/recipe",
      "fetchedAt": "2025-10-26T12:00:00Z"
    }
  }
}
```

**Error Response**:
```json
{
  "requestId": "uuid",
  "code": "invalid_url",
  "message": "url must be a valid absolute URL",
  "status": 400
}
```

Error codes: `invalid_request`, `invalid_url`, `unsupported_site`, `scrape_failed`, `timeout`, `canceled`, `method_not_allowed`, `request_too_large`, `internal_error`.

**Request Body Limits**: Request bodies are limited to 1 MB using `http.MaxBytesReader` to prevent abuse. Requests exceeding this limit receive a 413 Request Entity Too Large response with code `request_too_large`.

## Service Layer Error Handling

The service layer (`internal/recipes/service.go`) defines domain errors:
- `ErrInvalidURL`: URL is malformed or missing scheme/host
- `ErrUnsupportedSite`: Provider found no recipe at the URL
- `ErrScrapeFailed`: Provider encountered an error during scraping

The handler layer (`internal/api/recipes/handler.go`) maps these to HTTP status codes and problem responses.

## Dependency Injection Pattern

The service uses functional options for flexible initialization:
```go
svc := recipes.NewService(provider,
    recipes.WithClock(fixedTime),
    recipes.WithIDGenerator(deterministicID),
)
```

This allows tests to inject deterministic behavior without mocking frameworks.

## Logging

All logs are structured JSON using `log/slog`. The logger is attached to request context via middleware and retrieved with `middleware.LoggerFromContext(ctx)`. Log level is controlled by `LOG_LEVEL` environment variable (debug, info, warn, error).

## Configuration

All runtime config comes from environment variables with fallbacks in `internal/config/config.go`:
- `HTTP_HOST` (default: `0.0.0.0`)
- `HTTP_PORT` (default: `8080`)
- `HTTP_READ_TIMEOUT` (default: `15s`)
- `HTTP_WRITE_TIMEOUT` (default: `30s`)
- `HTTP_IDLE_TIMEOUT` (default: `60s`)
- `LOG_LEVEL` (default: `info`)

**Error Handling**: `config.Load()` returns an error if any environment variable has an invalid value (e.g., non-numeric port, malformed duration). The application fails fast at startup if configuration is invalid rather than using fallback values silently.

## Commit & Pull Request Guidelines

- Write commit messages in the imperative mood (e.g., "Add parser for raw recipe markup", not "Added parser")
- Squash fix-up commits locally before pushing
- PRs should include:
  - **Motivation**: Why the change is needed
  - **Implementation notes**: Key technical decisions
  - **Manual verification steps**: How to test the changes
- Link related issues using `Fixes #ID` or `Closes #ID`
- Include sample command outputs or screenshots when behavior changes
- **Never commit secrets** (API keys, tokens, passwords) to the repository

## Important Patterns

**Tag Normalization**: The service merges categories, cuisines, and suitable diets into a single `Tags` field, deduplicating case-insensitively while preserving original casing.

**Request ID Propagation**: Every request gets a UUID via middleware, included in all responses and logs for traceability.

**Panic Recovery**: The recovery middleware (outermost layer) catches panics in HTTP handlers, logs the error with stack trace, and returns a 500 Internal Server Error. This prevents the entire server from crashing due to handler panics.

**Request Body Size Limits**: All request bodies are limited to 1 MB using `http.MaxBytesReader` to prevent denial-of-service attacks via large payloads.

**Graceful Shutdown**: The server listens for `SIGINT`/`SIGTERM` and allows 5 seconds for in-flight requests to complete.

**Fail Fast Configuration**: Invalid configuration values (malformed durations, non-numeric ports) cause the application to exit at startup with a clear error message rather than silently using defaults.

**Nil Safety**: Handlers and services check for nil dependencies and either panic at startup or return structured errors at runtime.

## Middleware Stack Order

Middleware is composed in the following order (outermost to innermost):
1. **Recovery** - Catches panics and logs stack traces
2. **RequestID** - Generates or extracts request IDs
3. **Logging** - Logs request details and attaches logger to context
4. **Handler** - Application business logic

This order ensures that panics are caught at the top level, request IDs are available for all logging, and the logger is available in all handlers.
