# Changelog Generation Guide

This project uses [Conventional Commits](https://www.conventionalcommits.org/) to enable automated changelog generation.

## Quick Start

### Option 1: Using git-cliff (Recommended)

**Install git-cliff:**
```bash
# macOS
brew install git-cliff

# or with cargo
cargo install git-cliff
```

**Generate changelog:**
```bash
# Generate full changelog
git-cliff -o CHANGELOG.md

# Generate changelog for unreleased commits
git-cliff --unreleased

# Generate changelog since last tag
git-cliff --latest

# Preview without writing to file
git-cliff --unreleased --stdout
```

**Configuration:**
The project includes `cliff.toml` which configures:
- Commit grouping (Features, Bug Fixes, Documentation, etc.)
- Changelog format (Keep a Changelog style)
- Semantic versioning integration

### Option 2: Using conventional-changelog (Node.js)

**Install:**
```bash
npm install -g conventional-changelog-cli
```

**Generate changelog:**
```bash
# Generate/update CHANGELOG.md
conventional-changelog -p angular -i CHANGELOG.md -s

# Generate for first release
conventional-changelog -p angular -i CHANGELOG.md -s -r 0
```

### Option 3: Manual Generation Script

Use the included script:

```bash
#!/bin/bash
# scripts/generate-changelog.sh

echo "# Changelog"
echo ""
echo "All notable changes to this project will be documented in this file."
echo ""
echo "## [Unreleased]"
echo ""

# Features
features=$(git log --oneline --grep="^feat" --format="- %s" | sed 's/^feat: //' | sed 's/^feat(/(/')
if [ ! -z "$features" ]; then
    echo "### Features"
    echo "$features"
    echo ""
fi

# Bug Fixes
fixes=$(git log --oneline --grep="^fix" --format="- %s" | sed 's/^fix: //' | sed 's/^fix(/(/')
if [ ! -z "$fixes" ]; then
    echo "### Bug Fixes"
    echo "$fixes"
    echo ""
fi

# Performance
perf=$(git log --oneline --grep="^perf" --format="- %s" | sed 's/^perf: //' | sed 's/^perf(/(/')
if [ ! -z "$perf" ]; then
    echo "### Performance"
    echo "$perf"
    echo ""
fi

# Refactoring
refactor=$(git log --oneline --grep="^refactor" --format="- %s" | sed 's/^refactor: //' | sed 's/^refactor(/(/')
if [ ! -z "$refactor" ]; then
    echo "### Refactoring"
    echo "$refactor"
    echo ""
fi

# Documentation
docs=$(git log --oneline --grep="^docs" --format="- %s" | sed 's/^docs: //' | sed 's/^docs(/(/')
if [ ! -z "$docs" ]; then
    echo "### Documentation"
    echo "$docs"
    echo ""
fi

# Tests
tests=$(git log --oneline --grep="^test" --format="- %s" | sed 's/^test: //' | sed 's/^test(/(/')
if [ ! -z "$tests" ]; then
    echo "### Testing"
    echo "$tests"
    echo ""
fi

# Chores
chores=$(git log --oneline --grep="^chore" --format="- %s" | sed 's/^chore: //' | sed 's/^chore(/(/')
if [ ! -z "$chores" ]; then
    echo "### Miscellaneous"
    echo "$chores"
    echo ""
fi
```

## Workflow with Releases

### 1. Make changes and commit using conventional commits
```bash
git commit -m "feat: add new feature"
git commit -m "fix: resolve bug"
```

### 2. Generate changelog
```bash
# Using git-cliff
git-cliff --tag v1.0.0 -o CHANGELOG.md
```

### 3. Create a git tag
```bash
git tag -a v1.0.0 -m "Release v1.0.0"
```

### 4. Push with tags
```bash
git push --follow-tags
```

## Automated Release Workflow

For fully automated releases, consider:

### semantic-release (Node.js)
Automatically determines version, generates changelog, and creates releases.

**Install:**
```bash
npm install -D semantic-release @semantic-release/git @semantic-release/changelog
```

**Configuration (.releaserc.json):**
```json
{
  "branches": ["main"],
  "plugins": [
    "@semantic-release/commit-analyzer",
    "@semantic-release/release-notes-generator",
    "@semantic-release/changelog",
    "@semantic-release/git",
    "@semantic-release/github"
  ]
}
```

### GitHub Actions Integration

Create `.github/workflows/release.yml`:

```yaml
name: Release

on:
  push:
    branches: [main]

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
          args: --verbose
        env:
          OUTPUT: CHANGELOG.md

      - name: Commit changelog
        run: |
          git config user.name "github-actions[bot]"
          git config user.email "github-actions[bot]@users.noreply.github.com"
          git add CHANGELOG.md
          git commit -m "docs: update CHANGELOG.md" || echo "No changes"
          git push
```

## Changelog Format

This project follows [Keep a Changelog](https://keepachangelog.com/) format:

```markdown
# Changelog

## [Unreleased]

### Features
- New feature description

### Bug Fixes
- Bug fix description

## [1.0.0] - 2025-01-15

### Features
- Initial release features
```

## Version Numbering

Follows [Semantic Versioning](https://semver.org/):

- **MAJOR** (1.0.0): Breaking changes (feat!, fix!, refactor! with BREAKING CHANGE)
- **MINOR** (0.1.0): New features (feat)
- **PATCH** (0.0.1): Bug fixes (fix)

Commit types that don't trigger releases:
- `docs`, `test`, `chore`, `refactor`, `perf`, `style`, `build`, `ci`

## Tips

1. **Review before releasing**: Always review the generated changelog
2. **Edit if needed**: Changelogs can be manually edited for clarity
3. **Group related commits**: Use scopes to group related changes
4. **Breaking changes**: Always document with `BREAKING CHANGE:` footer
5. **Keep it updated**: Generate changelog regularly, not just at release time

## References

- [Conventional Commits](https://www.conventionalcommits.org/)
- [Keep a Changelog](https://keepachangelog.com/)
- [Semantic Versioning](https://semver.org/)
- [git-cliff](https://git-cliff.org/)
