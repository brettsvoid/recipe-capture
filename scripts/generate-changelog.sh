#!/bin/bash
# Generate changelog from conventional commits

echo "# Changelog"
echo ""
echo "All notable changes to this project will be documented in this file."
echo "The format is based on [Keep a Changelog](https://keepachangelog.com/)."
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
