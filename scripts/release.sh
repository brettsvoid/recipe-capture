#!/bin/bash
# Automated release using git-cliff for versioning and changelog

set -e

# Check if git-cliff is installed
if ! command -v git-cliff &> /dev/null; then
    echo "Error: git-cliff is not installed"
    echo "Install with: brew install git-cliff"
    exit 1
fi

# Determine next version using git-cliff
echo "Analyzing commits to determine next version..."
next_version=$(git-cliff --bumped-version 2>&1 | grep -v "WARN\|ERROR" | tail -1)

if [ -z "$next_version" ]; then
    echo "Error: Could not determine next version"
    echo "Make sure you have commits with feat/fix/etc since last tag"
    exit 1
fi

# Add 'v' prefix if not present
if [[ ! $next_version =~ ^v ]]; then
    next_version="v${next_version}"
fi

echo "Next version: $next_version"
echo ""

# Show what will be in the release
echo "Changes in this release:"
git-cliff --unreleased --strip header,footer
echo ""

# Ask for confirmation
read -p "Create release $next_version? (y/N) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "Cancelled"
    exit 1
fi

# Generate changelog
echo "Generating CHANGELOG.md..."
git-cliff --tag "$next_version" -o CHANGELOG.md

# Commit and tag
echo "Creating release commit and tag..."
git add CHANGELOG.md
git commit -m "chore(release): $next_version"
git tag -a "$next_version" -m "Release $next_version"

echo ""
echo "✅ Created release: $next_version"
echo ""
echo "Review the changes:"
echo "  git show"
echo "  git log --oneline -5"
echo ""
echo "To push:"
echo "  git push --follow-tags"
echo ""
echo "To undo (before pushing):"
echo "  git tag -d $next_version"
echo "  git reset --hard HEAD~1"
