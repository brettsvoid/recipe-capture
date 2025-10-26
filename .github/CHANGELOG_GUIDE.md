# Changelog Generation Guide

This project uses [Conventional Commits](https://www.conventionalcommits.org/) and **git-cliff** for automated changelog generation.

## Quick Start

### Installation

git-cliff should already be installed on macOS via Homebrew:

```bash
# Check if installed
git-cliff --version

# Install if needed
brew install git-cliff
```

### Generate Changelog

```bash
# Generate full changelog
git-cliff -o CHANGELOG.md

# Generate changelog for unreleased commits only
git-cliff --unreleased

# Generate changelog since last tag
git-cliff --latest

# Preview without writing to file
git-cliff --unreleased --stdout

# Generate for specific version
git-cliff --tag v1.0.0 -o CHANGELOG.md
```

### Configuration

The project includes `cliff.toml` which configures:
- Commit grouping (Features, Bug Fixes, Documentation, etc.)
- Changelog format (Keep a Changelog style)
- Semantic versioning integration
- Tag pattern matching

## Release Workflow

### Manual Release

```bash
# 1. Make changes using conventional commits
git commit -m "feat: add new feature"
git commit -m "fix: resolve bug"

# 2. Generate changelog for new version
git-cliff --tag v1.0.0 -o CHANGELOG.md

# 3. Commit changelog
git add CHANGELOG.md
git commit -m "chore(release): v1.0.0"

# 4. Create git tag
git tag -a v1.0.0 -m "Release v1.0.0"

# 5. Push with tags
git push --follow-tags
```

### Using Release Script (Recommended)

The project includes `scripts/release.sh` which automates the entire process:

```bash
./scripts/release.sh
```

This script will:
1. Determine the next version automatically
2. Show preview of changes
3. Generate CHANGELOG.md
4. Create commit and tag
5. Provide push instructions

See `VERSIONING_GUIDE.md` for complete details.

## Changelog Format

This project follows [Keep a Changelog](https://keepachangelog.com/) format:

```markdown
# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

### Features
- New feature description

### Bug Fixes
- Bug fix description

## [1.0.0] - 2025-01-15

### Features
- Initial release features
- Another feature

### Bug Fixes
- Important bug fix
```

## Commit Types and Sections

git-cliff groups commits into sections based on type:

| Commit Type | Changelog Section | Example |
|-------------|------------------|---------|
| `feat:` | Features | `feat: add user authentication` |
| `fix:` | Bug Fixes | `fix: resolve memory leak` |
| `perf:` | Performance | `perf: optimize database queries` |
| `refactor:` | Refactoring | `refactor: simplify error handling` |
| `docs:` | Documentation | `docs: update API documentation` |
| `test:` | Testing | `test: add integration tests` |
| `build:` | Build System | `build: update dependencies` |
| `ci:` | CI/CD | `ci: add release workflow` |
| `chore:` | Miscellaneous Tasks | `chore: update .gitignore` |

## Version Numbering

Follows [Semantic Versioning](https://semver.org/):

- **MAJOR** (1.0.0): Breaking changes (`feat!:`, `fix!:`, or `BREAKING CHANGE:` footer)
- **MINOR** (0.1.0): New features (`feat:`)
- **PATCH** (0.0.1): Bug fixes (`fix:`, `perf:`)

Commit types that don't trigger version bumps:
- `docs`, `test`, `chore`, `refactor`, `style`, `build`, `ci`

## GitHub Actions Integration

Automate changelog generation on releases:

```yaml
name: Release

on:
  push:
    tags:
      - 'v*'

jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
        with:
          fetch-depth: 0

      - name: Generate changelog
        uses: orhun/git-cliff-action@v2
        with:
          config: cliff.toml
          args: --latest --strip header
        env:
          OUTPUT: RELEASE_NOTES.md

      - name: Create GitHub Release
        uses: softprops/action-gh-release@v1
        with:
          body_path: RELEASE_NOTES.md
```

## Advanced Usage

### Include/Exclude Commits

```bash
# Only show commits with 'feat' or 'fix'
git-cliff --include-path 'feat/*' --include-path 'fix/*'

# Exclude specific commits
git-cliff --skip-commit 'chore*'
```

### Custom Date Range

```bash
# Changelog between two tags
git-cliff v1.0.0..v2.0.0

# Changelog for last 30 days
git-cliff --since '30 days ago'
```

### Different Output Formats

```bash
# JSON output
git-cliff --output-format json

# GitHub release format
git-cliff --strip header,footer
```

## Tips

1. **Review before committing**: Always review generated changelog for accuracy
2. **Edit if needed**: Changelogs can be manually edited for clarity
3. **Use scopes**: Group related changes with scopes (e.g., `feat(api):`, `fix(ui):`)
4. **Document breaking changes**: Always include `BREAKING CHANGE:` footer for major changes
5. **Keep it updated**: Generate changelog regularly, not just at release time
6. **Link issues**: Reference issues in commits for automatic linking in changelog

## Scoped Commits Example

Use scopes to provide better context:

```bash
git commit -m "feat(api): add user authentication endpoint"
git commit -m "fix(ui): resolve button alignment issue"
git commit -m "perf(database): optimize query performance"
```

This generates a more organized changelog:

```markdown
### Features
- **(api)** add user authentication endpoint

### Bug Fixes
- **(ui)** resolve button alignment issue

### Performance
- **(database)** optimize query performance
```

## References

- [git-cliff Documentation](https://git-cliff.org/)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [Keep a Changelog](https://keepachangelog.com/)
- [Semantic Versioning](https://semver.org/)
