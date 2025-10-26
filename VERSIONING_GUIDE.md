# Auto-Versioning Guide

Automatically determine the next version number based on conventional commits following [Semantic Versioning](https://semver.org/).

This project uses **git-cliff** for automatic versioning and changelog generation.

## How It Works

Commit types determine version bumps:

| Commit Type | Version Bump | Example |
|-------------|--------------|---------|
| `feat:` | **MINOR** (0.1.0) | New feature |
| `fix:` | **PATCH** (0.0.1) | Bug fix |
| `perf:` | **PATCH** (0.0.1) | Performance improvement |
| `feat!:` or `BREAKING CHANGE:` | **MAJOR** (1.0.0) | Breaking change |
| `docs:`, `test:`, `chore:`, etc. | No version bump | Documentation, tests, etc. |

## Quick Start

### Using the Release Script (Recommended)

The project includes an interactive release script:

```bash
./scripts/release.sh
```

**This will:**
1. Analyze commits and determine next version
2. Show you what will be released
3. Ask for confirmation
4. Generate CHANGELOG.md
5. Create a commit and git tag
6. Provide push instructions

### Manual git-cliff Commands

```bash
# Check what version would be next
git-cliff --bumped-version

# Preview changelog for next release
git-cliff --unreleased

# Generate changelog and create release
git-cliff --tag v0.1.0 -o CHANGELOG.md
git add CHANGELOG.md
git commit -m "chore(release): v0.1.0"
git tag -a v0.1.0 -m "Release v0.1.0"
git push --follow-tags
```

## Version Bump Examples

### Current commits:
```
- docs: add conventional commits guide
- docs: add CLAUDE.md
- feat: add request body size limits
- feat: add panic recovery middleware
- refactor: return errors from config.Load()
- test: add tests for config packages
- feat: add structured logging
- chore: initial project setup
```

### Analysis:
- **3 `feat:` commits** → MINOR bump (0.1.0)
- **0 breaking changes** → No MAJOR bump
- **0 `fix:` commits** → No PATCH bump

### Result:
**v0.1.0** (assuming starting from v0.0.0)

---

## Breaking Change Example

Commits with breaking changes trigger a MAJOR version bump:

```bash
git commit -m "feat!: change config.Load() signature

BREAKING CHANGE: config.Load() now returns (Config, error).
All callers must handle the error."
```

This would bump: **v0.x.x → v1.0.0**

---

## Pre-release Versions

For alpha/beta/rc releases:

```bash
# Create pre-release tags manually
git tag v1.0.0-alpha.1
git tag v1.0.0-beta.1
git tag v1.0.0-rc.1

# Generate changelog for pre-release
git-cliff --tag v1.0.0-beta.1 -o CHANGELOG.md
```

---

## Configuration

The project uses `cliff.toml` to configure:
- Commit grouping (Features, Bug Fixes, etc.)
- Version bump rules
- Changelog format (Keep a Changelog style)
- Tag pattern matching

## First Release

For your first release (creating v1.0.0 or v0.1.0):

```bash
# Run the release script
./scripts/release.sh

# Or manually
git-cliff --tag v0.1.0 -o CHANGELOG.md
git add CHANGELOG.md
git commit -m "chore(release): v0.1.0"
git tag -a v0.1.0 -m "Release v0.1.0"
git push --follow-tags
```

## Undoing a Release (Before Push)

If you need to undo a release before pushing:

```bash
# Delete the tag
git tag -d v0.1.0

# Reset the commit
git reset --hard HEAD~1
```

## CI/CD Integration

You can automate releases in GitHub Actions:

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

## References

- [Semantic Versioning](https://semver.org/)
- [git-cliff Documentation](https://git-cliff.org/)
- [Keep a Changelog](https://keepachangelog.com/)
- [Conventional Commits](https://www.conventionalcommits.org/)
