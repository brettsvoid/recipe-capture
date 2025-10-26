# recipe-capture

A Go HTTP service for fetching and normalizing recipe data from websites. Extracts structured recipe information (ingredients, instructions, metadata) from URLs and returns it in a consistent JSON format using the [go-recipe](https://github.com/kkyr/go-recipe) library.

## Quick Start

```bash
# Clone and run
git clone <repository-url>
cd recipe-capture
go run ./cmd/recipe-capture

# Test the API
curl -X POST http://localhost:8080/v1/recipes:fetch \
  -H "Content-Type: application/json" \
  -d '{"url": "https://www.allrecipes.com/recipe/12345/some-recipe"}'
```

## Installation

### From Source

```bash
go build -o recipe-capture ./cmd/recipe-capture
./recipe-capture
```

### Docker

```bash
# Build image
docker build -t recipe-capture .

# Run container
docker run -p 8080:8080 recipe-capture

# Run with custom configuration
docker run -p 3000:3000 -e HTTP_PORT=3000 -e LOG_LEVEL=debug recipe-capture
```

## Configuration

Configure via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_HOST` | `0.0.0.0` | Server host |
| `HTTP_PORT` | `8080` | Server port |
| `HTTP_READ_TIMEOUT` | `15s` | Request read timeout |
| `HTTP_WRITE_TIMEOUT` | `30s` | Response write timeout |
| `HTTP_IDLE_TIMEOUT` | `60s` | Keep-alive timeout |
| `LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |

Example:

```bash
HTTP_PORT=3000 LOG_LEVEL=debug ./recipe-capture
```

## API Documentation

### Fetch Recipe

Extracts recipe data from a given URL.

**Endpoint:** `POST /v1/recipes:fetch`

**Request:**

```json
{
  "url": "https://example.com/recipe"
}
```

**Success Response (200 OK):**

```json
{
  "requestId": "550e8400-e29b-41d4-a716-446655440000",
  "recipe": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "title": "Chocolate Chip Cookies",
    "description": "Classic homemade chocolate chip cookies",
    "author": "Chef Name",
    "imageURL": "https://example.com/image.jpg",
    "language": "en",
    "ingredients": [
      "2 cups all-purpose flour",
      "1 cup butter, softened",
      "1 cup chocolate chips"
    ],
    "instructions": [
      "Preheat oven to 375°F",
      "Mix flour and butter",
      "Add chocolate chips",
      "Bake for 10-12 minutes"
    ],
    "yield": "24 cookies",
    "totalTimeSeconds": 1800,
    "tags": ["dessert", "baking", "cookies"],
    "source": {
      "url": "https://example.com/recipe",
      "fetchedAt": "2025-10-26T12:00:00Z"
    }
  }
}
```

**Error Response:**

```json
{
  "requestId": "550e8400-e29b-41d4-a716-446655440000",
  "code": "invalid_url",
  "message": "url must be a valid absolute URL",
  "status": 400
}
```

### Error Codes

| Code | Status | Description |
|------|--------|-------------|
| `invalid_request` | 400 | Malformed request body |
| `invalid_url` | 400 | Invalid or missing URL |
| `unsupported_site` | 422 | No recipe found at URL |
| `scrape_failed` | 502 | Failed to fetch from upstream |
| `timeout` | 504 | Request timeout |
| `request_too_large` | 413 | Request body exceeds 1 MB limit |
| `method_not_allowed` | 405 | Only POST is allowed |

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [go-recipe](https://github.com/kkyr/go-recipe) - Recipe extraction library that powers the scraping functionality
