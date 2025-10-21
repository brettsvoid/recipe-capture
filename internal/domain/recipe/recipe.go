package recipe

import "time"

// Recipe captures normalized recipe information.
type Recipe struct {
	ID           string
	Title        string
	Description  string
	Author       string
	ImageURL     string
	Language     string
	Ingredients  []string
	Instructions []string
	Yield        string
	TotalTime    time.Duration
	Tags         []string
	SourceURL    string
	FetchedAt    time.Time
}
