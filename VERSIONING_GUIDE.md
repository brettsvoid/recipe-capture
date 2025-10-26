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

## Quick Start (Recommended)

### Using git-cliff with release script

The project includes a release script that handles everything:

```bash
./scripts/release.sh
```

This will:
1. Analyze commits and determine next version
2. Show you what will be released
3. Generate CHANGELOG.md
4. Create a commit and git tag
5. Provide push instructions

**Manual git-cliff commands:**

```bash
# Check what version would be next
git-cliff --bumped-version

# Preview changelog for next release
git-cliff --unreleased

# Generate changelog and tag
git-cliff --tag v0.1.0 -o CHANGELOG.md
git add CHANGELOG.md
git commit -m "chore(release): v0.1.0"
git tag -a v0.1.0 -m "Release v0.1.0"
git push --follow-tags
```

---

## Alternative: standard-version (Node.js)

Simple, focused tool for versioning and changelog generation.

### Installation

```bash
npm install -D standard-version
```

### Configuration

Create `package.json` (even for Go projects):

```json
{
  "name": "recipe-capture",
  "version": "0.0.0",
  "private": true,
  "scripts": {
    "release": "standard-version",
    "release:minor": "standard-version --release-as minor",
    "release:major": "standard-version --release-as major",
    "release:patch": "standard-version --release-as patch"
  },
  "standard-version": {
    "types": [
      {"type": "feat", "section": "Features"},
      {"type": "fix", "section": "Bug Fixes"},
      {"type": "perf", "section": "Performance"},
      {"type": "refactor", "section": "Refactoring"},
      {"type": "docs", "section": "Documentation"},
      {"type": "test", "section": "Testing"},
      {"type": "chore", "hidden": true}
    ],
    "skip": {
      "commit": false,
      "tag": false
    }
  }
}
```

Create `.versionrc.json`:

```json
{
  "types": [
    {"type": "feat", "section": "Features"},
    {"type": "fix", "section": "Bug Fixes"},
    {"type": "perf", "section": "Performance"},
    {"type": "refactor", "section": "Refactoring"},
    {"type": "docs", "section": "Documentation"},
    {"type": "test", "section": "Testing"},
    {"type": "chore", "hidden": true}
  ],
  "bumpFiles": [
    {
      "filename": "package.json",
      "type": "json"
    }
  ]
}
```

### Usage

```bash
# Automatic version bump (analyzes commits)
npm run release

# First release (creates 1.0.0)
npm run release -- --first-release

# Force specific version
npm run release:major  # 1.0.0
npm run release:minor  # 0.1.0
npm run release:patch  # 0.0.1

# Dry run (see what would happen)
npm run release -- --dry-run

# Pre-release versions
npm run release -- --prerelease alpha  # 1.0.0-alpha.0
```

**What it does:**
1. Analyzes commits since last tag
2. Determines version bump
3. Updates version in package.json
4. Generates/updates CHANGELOG.md
5. Creates a git commit
6. Creates a git tag

---

## Option 2: semantic-release (Full Automation)

Fully automated versioning, changelog, and GitHub releases. Best for CI/CD.

### Installation

```bash
npm install -D semantic-release \
  @semantic-release/git \
  @semantic-release/changelog \
  @semantic-release/exec
```

### Configuration

Create `.releaserc.json`:

```json
{
  "branches": ["main"],
  "plugins": [
    "@semantic-release/commit-analyzer",
    "@semantic-release/release-notes-generator",
    [
      "@semantic-release/changelog",
      {
        "changelogFile": "CHANGELOG.md"
      }
    ],
    [
      "@semantic-release/git",
      {
        "assets": ["CHANGELOG.md", "package.json"],
        "message": "chore(release): ${nextRelease.version} [skip ci]\n\n${nextRelease.notes}"
      }
    ],
    "@semantic-release/github"
  ]
}
```

### Usage

```bash
# Local (for testing)
npx semantic-release --dry-run

# In CI/CD
npx semantic-release
```

### GitHub Actions Integration

Create `.github/workflows/release.yml`:

```yaml
name: Release

on:
  push:
    branches:
      - main

jobs:
  release:
    name: Release
    runs-on: ubuntu-latest
    permissions:
      contents: write
      issues: write
      pull-requests: write
    steps:
      - name: Checkout
        uses: actions/checkout@v3
        with:
          fetch-depth: 0
          persist-credentials: false

      - name: Setup Node.js
        uses: actions/setup-node@v3
        with:
          node-version: 'lts/*'

      - name: Install dependencies
        run: npm ci

      - name: Release
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
        run: npx semantic-release
```

**What it does:**
1. Runs on every push to main
2. Analyzes commits
3. Determines next version
4. Updates CHANGELOG.md
5. Creates git tag
6. Creates GitHub release with notes
7. Publishes packages (if configured)

---

## Option 3: git-cliff with Manual Versioning

git-cliff can suggest versions but requires manual confirmation.

### Usage

```bash
# Suggest next version based on commits
git-cliff --bump

# Generate changelog for suggested version
git-cliff --bump -o CHANGELOG.md

# Tag and push
git tag v$(git-cliff --bumped-version)
git push --tags
```

---

## Option 4: Shell Script (Simple)

Create `scripts/bump-version.sh`:

```bash
#!/bin/bash
# Automatic semantic versioning based on conventional commits

# Get current version from latest git tag
current_version=$(git describe --tags --abbrev=0 2>/dev/null || echo "v0.0.0")
current_version=${current_version#v}  # Remove 'v' prefix

IFS='.' read -r major minor patch <<< "$current_version"

# Get commits since last tag
commits=$(git log $(git describe --tags --abbrev=0 2>/dev/null)..HEAD --oneline)

# Check for breaking changes
if echo "$commits" | grep -qE "^[a-z]+(\([a-z]+\))?!:|BREAKING CHANGE:"; then
    major=$((major + 1))
    minor=0
    patch=0
    echo "MAJOR version bump (breaking change detected)"
elif echo "$commits" | grep -q "^feat"; then
    minor=$((minor + 1))
    patch=0
    echo "MINOR version bump (new feature detected)"
elif echo "$commits" | grep -qE "^fix|^perf"; then
    patch=$((patch + 1))
    echo "PATCH version bump (bug fix or performance improvement)"
else
    echo "No version bump needed (no feat/fix/perf commits)"
    exit 0
fi

next_version="v${major}.${minor}.${patch}"
echo "Next version: $next_version"

# Update CHANGELOG
./scripts/generate-changelog.sh > CHANGELOG.md

# Create commit and tag
git add CHANGELOG.md
git commit -m "chore(release): $next_version"
git tag -a "$next_version" -m "Release $next_version"

echo "Created tag: $next_version"
echo "Push with: git push --follow-tags"
```

### Usage

```bash
chmod +x scripts/bump-version.sh
./scripts/bump-version.sh
git push --follow-tags
```

---

## Comparison

| Tool | Complexity | Automation | Best For |
|------|------------|------------|----------|
| **standard-version** | Low | Semi-auto | Manual releases, Go projects |
| **semantic-release** | High | Full auto | CI/CD, npm packages |
| **git-cliff** | Low | Manual | Flexibility, changelog only |
| **Shell script** | Very Low | Semi-auto | Simple projects, no dependencies |

---

## Recommended Setup for This Project

Since this is a Go project without npm publishing:

### 1. Use standard-version for Local Development

```bash
npm install -D standard-version
npm run release
git push --follow-tags
```

### 2. Use semantic-release for CI/CD (Optional)

Only if you want fully automated releases on every merge to main.

---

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

```bash
# Commit with breaking change
git commit -m "feat!: change config.Load() signature

BREAKING CHANGE: config.Load() now returns (Config, error).
All callers must handle the error."
```

This would trigger a **MAJOR** version bump: v1.0.0

---

## Pre-release Versions

For alpha/beta releases:

```bash
# With standard-version
npm run release -- --prerelease alpha  # 1.0.0-alpha.0
npm run release -- --prerelease beta   # 1.0.0-beta.0

# With git tags
git tag v1.0.0-rc.1
```

---

## References

- [Semantic Versioning](https://semver.org/)
- [standard-version](https://github.com/conventional-changelog/standard-version)
- [semantic-release](https://semantic-release.gitbook.io/)
- [Keep a Changelog](https://keepachangelog.com/)
