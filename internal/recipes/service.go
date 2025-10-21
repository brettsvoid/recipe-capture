package recipes

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"

	domain "recipe-capture/internal/domain/recipe"
	"recipe-capture/internal/providers/recipefetcher"
)

// Service describes behavior for retrieving recipes.
type Service interface {
	Fetch(ctx context.Context, rawURL string) (domain.Recipe, error)
}

// Option configures Service.
type Option func(*service)

// WithClock allows injecting a deterministic clock (useful for tests).
func WithClock(now func() time.Time) Option {
	return func(s *service) {
		if now != nil {
			s.now = now
		}
	}
}

// WithIDGenerator allows overriding recipe ID creation.
func WithIDGenerator(fn func() string) Option {
	return func(s *service) {
		if fn != nil {
			s.newID = fn
		}
	}
}

// NewService constructs a Service using the provided recipe Provider.
func NewService(provider recipefetcher.Provider, opts ...Option) Service {
	s := &service{
		provider: provider,
		now:      time.Now,
		newID:    uuid.NewString,
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

type service struct {
	provider recipefetcher.Provider
	now      func() time.Time
	newID    func() string
}

func (s *service) Fetch(ctx context.Context, rawURL string) (domain.Recipe, error) {
	normalized, err := normalizeURL(rawURL)
	if err != nil {
		return domain.Recipe{}, ErrInvalidURL
	}

	if s.provider == nil {
		return domain.Recipe{}, fmt.Errorf("%w: no provider configured", ErrScrapeFailed)
	}

	result, err := s.provider.Fetch(ctx, normalized)
	if err != nil {
		switch {
		case errors.Is(err, recipefetcher.ErrNoRecipe):
			return domain.Recipe{}, ErrUnsupportedSite
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			return domain.Recipe{}, err
		default:
			return domain.Recipe{}, fmt.Errorf("%w: %v", ErrScrapeFailed, err)
		}
	}

	tags := buildTags(result)

	return domain.Recipe{
		ID:           s.newID(),
		Title:        result.Title,
		Description:  result.Description,
		Author:       result.Author,
		ImageURL:     result.ImageURL,
		Language:     result.Language,
		Ingredients:  cloneStrings(result.Ingredients),
		Instructions: cloneStrings(result.Instructions),
		Yield:        result.Yield,
		TotalTime:    result.TotalTime,
		Tags:         tags,
		SourceURL:    normalized,
		FetchedAt:    s.now().UTC(),
	}, nil
}

func normalizeURL(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", ErrInvalidURL
	}

	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return "", ErrInvalidURL
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return "", ErrInvalidURL
	}

	return parsed.String(), nil
}

func buildTags(r recipefetcher.Recipe) []string {
	collect := func(values []string, dest *[]string, seen map[string]struct{}) {
		for _, v := range values {
			trimmed := strings.TrimSpace(v)
			if trimmed == "" {
				continue
			}
			key := strings.ToLower(trimmed)
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			*dest = append(*dest, trimmed)
		}
	}

	var tags []string
	seen := make(map[string]struct{})
	collect(r.Categories, &tags, seen)
	collect(r.Cuisines, &tags, seen)
	collect(r.SuitableDiets, &tags, seen)

	if len(tags) == 0 {
		return nil
	}
	return tags
}

func cloneStrings(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	cp := make([]string, len(values))
	copy(cp, values)
	return cp
}
