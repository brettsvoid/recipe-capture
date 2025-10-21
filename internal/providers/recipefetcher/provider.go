package recipefetcher

import (
	"context"
	"time"
)

// Recipe contains raw recipe fields returned by a provider implementation.
type Recipe struct {
	Title         string
	Description   string
	Author        string
	ImageURL      string
	Language      string
	Ingredients   []string
	Instructions  []string
	Yield         string
	TotalTime     time.Duration
	Categories    []string
	Cuisines      []string
	SuitableDiets []string
}

// Provider defines behavior for fetching recipes from remote sources.
type Provider interface {
	Fetch(ctx context.Context, url string) (Recipe, error)
}
