package recipes_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	domain "recipe-capture/internal/domain/recipe"
	"recipe-capture/internal/providers/recipefetcher"
	"recipe-capture/internal/recipes"
)

type stubProvider struct {
	fetchFunc func(ctx context.Context, url string) (recipefetcher.Recipe, error)
}

func (s stubProvider) Fetch(ctx context.Context, url string) (recipefetcher.Recipe, error) {
	if s.fetchFunc != nil {
		return s.fetchFunc(ctx, url)
	}
	return recipefetcher.Recipe{}, nil
}

func TestService_Fetch(t *testing.T) {
	now := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		name      string
		url       string
		setup     func() recipes.Service
		wantErr   error
		wantCheck func(domain.Recipe) error
	}{
		{
			name: "success",
			url:  "https://example.com/recipe",
			setup: func() recipes.Service {
				return recipes.NewService(stubProvider{
					fetchFunc: func(ctx context.Context, url string) (recipefetcher.Recipe, error) {
						if url != "https://example.com/recipe" {
							t.Fatalf("unexpected url: %s", url)
						}
						return recipefetcher.Recipe{
							Title:        "Example Pie",
							Description:  "Tasty treat",
							Author:       "Chef Bot",
							ImageURL:     "https://example.com/pie.jpg",
							Language:     "en-US",
							Ingredients:  []string{"1 cup flour"},
							Instructions: []string{"Mix ingredients"},
							Yield:        "1 pie",
							TotalTime:    90 * time.Minute,
							Categories:   []string{"Dessert", "Dessert"},
							Cuisines:     []string{"American"},
							SuitableDiets: []string{
								"VeganDiet",
								"VeganDiet",
							},
						}, nil
					},
				}, recipes.WithClock(func() time.Time { return now }), recipes.WithIDGenerator(func() string { return "recipe-123" }))
			},
			wantCheck: func(r domain.Recipe) error {
				if r.ID != "recipe-123" {
					return fmt.Errorf("expected id recipe-123, got %s", r.ID)
				}
				if r.Title != "Example Pie" {
					return fmt.Errorf("unexpected title: %s", r.Title)
				}
				if r.TotalTime != 90*time.Minute {
					return fmt.Errorf("unexpected total time: %s", r.TotalTime)
				}
				if got := len(r.Tags); got != 3 {
					return fmt.Errorf("expected 3 tags, got %d", got)
				}
				if !r.FetchedAt.Equal(now) {
					return fmt.Errorf("expected fetchedAt %v, got %v", now, r.FetchedAt)
				}
				return nil
			},
		},
		{
			name:    "invalid url",
			url:     "://bad",
			setup:   func() recipes.Service { return recipes.NewService(stubProvider{}) },
			wantErr: recipes.ErrInvalidURL,
		},
		{
			name: "unsupported",
			url:  "https://example.com/recipe",
			setup: func() recipes.Service {
				return recipes.NewService(stubProvider{
					fetchFunc: func(ctx context.Context, url string) (recipefetcher.Recipe, error) {
						return recipefetcher.Recipe{}, recipefetcher.ErrNoRecipe
					},
				})
			},
			wantErr: recipes.ErrUnsupportedSite,
		},
		{
			name: "scrape failure",
			url:  "https://example.com/recipe",
			setup: func() recipes.Service {
				return recipes.NewService(stubProvider{
					fetchFunc: func(ctx context.Context, url string) (recipefetcher.Recipe, error) {
						return recipefetcher.Recipe{}, errors.New("network down")
					},
				})
			},
			wantErr: recipes.ErrScrapeFailed,
		},
		{
			name: "context canceled",
			url:  "https://example.com/recipe",
			setup: func() recipes.Service {
				return recipes.NewService(stubProvider{
					fetchFunc: func(ctx context.Context, url string) (recipefetcher.Recipe, error) {
						return recipefetcher.Recipe{}, context.Canceled
					},
				})
			},
			wantErr: context.Canceled,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := tt.setup()
			result, err := svc.Fetch(context.Background(), tt.url)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantCheck != nil {
				if checkErr := tt.wantCheck(result); checkErr != nil {
					t.Fatalf("result validation failed: %v", checkErr)
				}
			}
		})
	}
}
