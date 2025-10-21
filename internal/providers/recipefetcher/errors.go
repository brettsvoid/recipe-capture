package recipefetcher

import "errors"

var (
	// ErrNoRecipe indicates the provider couldn't locate recipe data for the url.
	ErrNoRecipe = errors.New("recipefetcher: no recipe data found")
)
