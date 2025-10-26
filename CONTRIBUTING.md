# Contributing to recipe-capture

Thank you for your interest in contributing! This document provides guidelines for contributing to the project.

## Getting Started

1. Fork the repository
2. Clone your fork: `git clone <your-fork-url>`
3. Create a feature branch: `git checkout -b feat/my-feature`
4. Make your changes
5. Push to your fork: `git push origin feat/my-feature`
6. Open a Pull Request

## Development Setup

### Prerequisites

- Go 1.23 or later
- git

### Running Locally

```bash
# Install dependencies
go mod download

# Run the service
go run ./cmd/recipe-capture

# Run tests
go test ./...

# Run with coverage
go test -cover ./...

# Format code
go fmt ./...

# Run static analysis
go vet ./...
```

## Commit Guidelines

This project uses [Conventional Commits](https://www.conventionalcommits.org/) for clear and structured commit messages.

### Commit Format

```
<type>: <description>

[optional body]

[optional footer]
```

### Types

- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `refactor:` - Code refactoring
- `test:` - Adding or updating tests
- `perf:` - Performance improvements
- `chore:` - Maintenance tasks
- `ci:` - CI/CD changes
- `build:` - Build system changes

### Examples

```bash
feat: add support for recipe video URLs
fix: resolve timeout issues with slow websites
docs: update API documentation with examples
refactor: simplify error handling in service layer
test: add integration tests for recipe fetcher
```

See [.github/COMMIT_CONVENTION.md](.github/COMMIT_CONVENTION.md) for complete details.

## Pull Request Guidelines

### Before Submitting

- [ ] Run all tests: `go test ./...`
- [ ] Format your code: `go fmt ./...`
- [ ] Run static analysis: `go vet ./...`
- [ ] Update documentation if needed
- [ ] Follow commit message conventions
- [ ] Write clear PR description

### PR Description

Include:

1. **Summary** - What does this PR do?
2. **Motivation** - Why is this change needed?
3. **Changes** - What changed?
4. **Testing** - How was it tested?

Example:

```markdown
## Summary
Add support for extracting recipe videos

## Motivation
Many recipe sites include instructional videos that users want to capture

## Changes
- Extended Recipe model with VideoURL field
- Updated scraper to extract video metadata
- Added validation for video URLs

## Testing
- Added unit tests for video URL extraction
- Tested with 10 popular recipe sites
```

## Code Style

- Follow standard Go conventions
- Use `gofmt` for formatting
- Document exported types and functions
- Keep functions small and focused
- Write table-driven tests
- Use meaningful variable names

## Testing

- Write tests for new features
- Update tests when changing behavior
- Focus on testing exported behavior
- Use table-driven tests for multiple cases
- Keep tests simple and readable

Example:

```go
func TestServiceFetch(t *testing.T) {
    tests := []struct {
        name    string
        url     string
        wantErr bool
    }{
        {
            name:    "valid url",
            url:     "https://example.com/recipe",
            wantErr: false,
        },
        {
            name:    "invalid url",
            url:     "not-a-url",
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test implementation
        })
    }
}
```

## Documentation

- Update README.md for user-facing changes
- Add comments for complex logic
- Include examples in documentation

## Questions?

Feel free to open an issue for:
- Questions about contributing
- Feature discussions
- Bug reports
- General feedback

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
