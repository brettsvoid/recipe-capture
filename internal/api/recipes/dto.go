package recipes

import "time"

// fetchRequest represents the expected payload for recipe fetch requests.
type fetchRequest struct {
	URL string `json:"url"`
}

type fetchResponse struct {
	RequestID string    `json:"requestId"`
	Recipe    recipeDTO `json:"recipe"`
}

type recipeDTO struct {
	ID               string    `json:"id"`
	Title            string    `json:"title"`
	Description      string    `json:"description,omitempty"`
	Author           string    `json:"author,omitempty"`
	ImageURL         string    `json:"imageUrl,omitempty"`
	Language         string    `json:"language,omitempty"`
	Ingredients      []string  `json:"ingredients,omitempty"`
	Instructions     []string  `json:"instructions,omitempty"`
	Yield            string    `json:"yield,omitempty"`
	TotalTimeSeconds int       `json:"totalTimeSeconds,omitempty"`
	Tags             []string  `json:"tags,omitempty"`
	Source           sourceDTO `json:"source"`
}

type sourceDTO struct {
	URL       string    `json:"url"`
	FetchedAt time.Time `json:"fetchedAt"`
}
