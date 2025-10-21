package recipes

import "errors"

var (
	// ErrInvalidURL indicates the supplied url could not be parsed or is missing a host.
	ErrInvalidURL = errors.New("recipes: invalid url")
	// ErrUnsupportedSite indicates the provider could not locate recipe data for the url.
	ErrUnsupportedSite = errors.New("recipes: unsupported site")
	// ErrScrapeFailed indicates the provider failed due to network or parsing errors.
	ErrScrapeFailed = errors.New("recipes: scrape failed")
)
