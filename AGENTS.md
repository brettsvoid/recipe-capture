# Repository Guidelines

## Project Structure & Module Organization
The repository follows standard Go project layout. Place executable entrypoints in `cmd/recipe-capture` and shared domain logic under `internal/...`. Reusable libraries that may be exported later belong in `pkg/...`. Use `testdata/` for test fixtures and golden files (this directory is automatically ignored by `go test`).

## Build, Test, and Development Commands
Use `go build ./...` to confirm all packages compile. Run `go run ./cmd/recipe-capture` for the CLI entry during local development; pass flags such as `--input sample.json`. Format code with `go fmt ./...` before committing. `go vet ./...` catches common mistakes and should stay clean.

## Coding Style & Naming Conventions
Follow standard Go formatting with `gofmt` (tabs for indentation, standard brace placement). Use camelCase for unexported identifiers and PascalCase for exported names. Keep files small and align packages around a single responsibility. Avoid stutter (e.g., prefer `recipe.Store` over `recipe.RecipeStore`, and `Store.Get()` over `Store.GetRecipe()`). Document exported types and functions with comments starting with the identifier name. Use table-driven tests in `_test.go` files.

## Testing Guidelines
Write table-driven tests using the standard `testing` package. Use `go test ./...` for quick checks and `go test -cover ./...` to identify untested code paths. Focus on testing exported behavior, error paths, and edge cases rather than chasing coverage percentages. Use interfaces for testability. Keep test fixtures and golden files in `testdata/`. Name tests `TestFunctionName` or `TestFunctionName_condition` following Go conventions.

## Commit & Pull Request Guidelines
Write commits in the imperative mood, e.g., `Add parser for raw recipe markup`. Squash fix-up commits locally. PRs should describe motivation, implementation notes, and manual verification steps. Link tracking issues using `Fixes #ID`. Include sample command outputs or screenshots when behavior changes.

## Environment & Configuration
Use a dedicated `.env.example` for runtime configuration and never commit real secrets. Prefer local SQLite or in-memory stores during tests to remain deterministic.
