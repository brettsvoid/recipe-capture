package recipefetcher

import (
	"context"
	"fmt"
	"strings"
	"time"

	gorecipe "github.com/kkyr/go-recipe"
	pkgrecipe "github.com/kkyr/go-recipe/pkg/recipe"
)

// GoRecipeProvider fetches recipe information using the go-recipe module.
type GoRecipeProvider struct{}

// NewGoRecipeProvider returns a Provider powered by github.com/kkyr/go-recipe.
func NewGoRecipeProvider() Provider {
	return &GoRecipeProvider{}
}

// Fetch retrieves recipe data from the supplied URL.
func (GoRecipeProvider) Fetch(ctx context.Context, url string) (Recipe, error) {
	if err := ctx.Err(); err != nil {
		return Recipe{}, err
	}

	scraper, err := pkgrecipe.ScrapeURL(url)
	if err != nil {
		if isNoRecipeErr(err) {
			return Recipe{}, ErrNoRecipe
		}
		return Recipe{}, fmt.Errorf("scrape url: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return Recipe{}, err
	}

	result := Recipe{
		Title:        valueOrDefault(scraper.Name()),
		Description:  valueOrDefault(scraper.Description()),
		Author:       valueOrDefault(scraper.Author()),
		ImageURL:     valueOrDefault(scraper.ImageURL()),
		Language:     valueOrDefault(scraper.Language()),
		Ingredients:  sliceOrNil(scraper.Ingredients()),
		Instructions: sliceOrNil(scraper.Instructions()),
		Yield:        valueOrDefault(scraper.Yields()),
		TotalTime:    durationOrZero(scraper.TotalTime()),
		Categories:   sliceOrNil(scraper.Categories()),
		Cuisines:     sliceOrNil(scraper.Cuisine()),
		SuitableDiets: dietsToStrings(func() ([]gorecipe.Diet, bool) {
			return scraper.SuitableDiets()
		}),
	}

	return result, nil
}

func isNoRecipeErr(err error) bool {
	msg := err.Error()
	if strings.Contains(msg, "could not get recipe root") {
		return true
	}
	if strings.Contains(msg, "unable to parse HTML document") {
		return true
	}
	if strings.Contains(msg, "unable to get new schema scraper") {
		return true
	}
	return false
}

func valueOrDefault(value string, ok bool) string {
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}

func sliceOrNil[T any](value []T, ok bool) []T {
	if !ok || len(value) == 0 {
		return nil
	}
	return value
}

func durationOrZero(value time.Duration, ok bool) time.Duration {
	if !ok {
		return 0
	}
	return value
}

func dietsToStrings(fn func() ([]gorecipe.Diet, bool)) []string {
	diets, ok := fn()
	if !ok || len(diets) == 0 {
		return nil
	}
	ret := make([]string, 0, len(diets))
	for _, diet := range diets {
		if diet == gorecipe.UnknownDiet {
			continue
		}
		ret = append(ret, diet.String())
	}
	if len(ret) == 0 {
		return nil
	}
	return ret
}
