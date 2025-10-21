# Repository Guidelines

## Project Structure & Module Organization
The repository is a Go module (`go.mod`) targeting Go 1.25.1. Place executable entrypoints in `cmd/recipe-capture` (create the directory if missing) and shared domain logic under `internal/...`. Reusable libraries that may be exported later belong in `pkg/...`. Store static assets or fixtures in `assets/` and keep integration datasets under `testdata/`. Keep configuration templates in `config/` to avoid mixing them with code.

## Build, Test, and Development Commands
Use `go build ./...` to confirm all packages compile. Run `go run ./cmd/recipe-capture` for the CLI entry during local development; pass flags such as `--input sample.json`. Format code with `go fmt ./...` before committing. `go vet ./...` catches common mistakes and should stay clean.

## Coding Style & Naming Conventions
Follow default Go formatting—tabs for indentation and camelCase for unexported identifiers while exported names stay PascalCase. Keep files small and align packages around a single responsibility. Group types, constructors, and methods together. Avoid stutter (e.g., `recipe.Store.StoreRecipe`). Append `_test.go` to test files and ensure each package has a focused `doc.go` overview when behavior is non-trivial.

## Testing Guidelines
Unit and component tests rely on `testing` with table-driven cases. Use `go test ./...` for quick checks and `go test -cover ./...` before submitting a PR; target ≥80% coverage for changed packages. Mock external dependencies under `internal/mocks` and keep golden files in `testdata/`. Name tests `TestFeature_Scenario` for clarity.

## Commit & Pull Request Guidelines
Write commits in the imperative mood, e.g., `Add parser for raw recipe markup`. Squash fix-up commits locally. PRs should describe motivation, implementation notes, and manual verification steps. Link tracking issues using `Fixes #ID`. Include sample command outputs or screenshots when behavior changes.

## Environment & Configuration
Develop against Go 1.25.1 (`brew install go@1.25`). Use a dedicated `.env.example` for runtime configuration and never commit real secrets. Prefer local SQLite or in-memory stores during tests to remain deterministic.
