# Conventional Commits Guide

This project follows the [Conventional Commits](https://www.conventionalcommits.org/) specification for commit messages.

## Format

```
<type>[optional scope]: <description>

[optional body]

[optional footer(s)]
```

## Types

| Type | Description | When to Use |
|------|-------------|-------------|
| `feat` | New feature | Adding new functionality for users |
| `fix` | Bug fix | Fixing a user-facing or internal bug |
| `docs` | Documentation | Changes to documentation only |
| `test` | Tests | Adding or updating tests |
| `refactor` | Code refactoring | Code changes that neither fix bugs nor add features |
| `perf` | Performance | Performance improvements |
| `chore` | Maintenance | Build process, dependency updates, tooling |
| `ci` | CI/CD | Continuous integration/deployment changes |
| `build` | Build system | Changes to build configuration or scripts |
| `style` | Code style | Formatting, whitespace (no code logic changes) |
| `revert` | Revert | Reverting a previous commit |

## Scope (Optional)

Scope provides additional context about what part of the codebase changed:

```
feat(api): add user authentication endpoint
fix(config): handle invalid port numbers
test(recipes): add edge case coverage
```

Common scopes for this project:
- `api` - HTTP API layer
- `config` - Configuration management
- `middleware` - HTTP middleware
- `recipes` - Recipe service layer
- `providers` - External service providers

## Description

- Use imperative mood: "add", "fix", "update" (not "added", "fixed", "updated")
- Don't capitalize the first letter
- No period at the end
- Keep it concise (50 characters or less)

**Good:**
```
feat: add panic recovery middleware
fix: handle timeout errors in recipe fetcher
```

**Bad:**
```
feat: Added panic recovery middleware.
fix: Handles timeout errors
```

## Body (Optional)

- Separate from description with a blank line
- Explain **what** and **why**, not **how**
- Wrap at 72 characters
- Can include multiple paragraphs

**Example:**
```
feat: add request body size limits

Enforce 1 MB maximum request body size using http.MaxBytesReader to
prevent denial-of-service attacks via large payloads.

The 1 MB limit is more than sufficient for JSON payloads containing
URLs while preventing abuse through oversized requests.
```

## Footer (Optional)

Used for:
- **Breaking changes**: `BREAKING CHANGE: <description>`
- **Issue references**: `Fixes #123`, `Closes #456`, `Refs #789`

**Example:**
```
feat!: change config.Load() to return error

BREAKING CHANGE: config.Load() now returns (Config, error) instead
of Config. Callers must handle the error.

Fixes #42
```

## Breaking Changes

Indicate breaking changes in two ways:
1. Add `!` after type: `feat!:` or `fix!:`
2. Include `BREAKING CHANGE:` in footer

## Examples

### Simple feature
```
feat: add request ID middleware
```

### Feature with scope
```
feat(middleware): add panic recovery
```

### Bug fix with body
```
fix: prevent race condition in config loading

Use sync.Once to ensure configuration is loaded exactly once,
preventing potential race conditions during concurrent startup.
```

### Refactoring
```
refactor: return errors from config.Load()

Change config.Load() to return (Config, error) instead of silently
using fallback values when environment variables are invalid.
```

### Documentation
```
docs: add API endpoint documentation
```

### Tests
```
test: add tests for config and logging packages

Add comprehensive table-driven tests for configuration loading
and logger initialization.
```

### Breaking change
```
feat!: require authentication for all endpoints

BREAKING CHANGE: All API endpoints now require authentication.
Unauthenticated requests will receive 401 Unauthorized.

Closes #123
```

### Multiple issues
```
fix: resolve memory leak in request handler

Properly close request bodies and cancel contexts to prevent
goroutine leaks during high traffic periods.

Fixes #101
Fixes #102
Refs #103
```

## Tips

1. **Keep commits atomic** - One logical change per commit
2. **Test before committing** - Run `go test ./...` before each commit
3. **Write descriptive messages** - Future you will thank you
4. **Use the body** - Explain complex changes in the body
5. **Reference issues** - Always link to related issues

## Tools

To enforce conventional commits, consider:
- [commitlint](https://commitlint.js.org/) - Lint commit messages
- [commitizen](https://commitizen.github.io/cz-cli/) - Interactive commit message builder
- Git hooks to validate commit messages before they're created

## References

- [Conventional Commits](https://www.conventionalcommits.org/)
- [Semantic Versioning](https://semver.org/)
- [How to Write a Git Commit Message](https://chris.beams.io/posts/git-commit/)
