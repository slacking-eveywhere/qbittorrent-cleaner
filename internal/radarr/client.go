package radarr

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client represents a Radarr API client.
// It provides methods to interact with the Radarr v3 API
// for retrieving movie information.
type Client struct {
	host   string
	apiKey string
	client *http.Client
}

// Movie represents a simplified movie entry from Radarr.
// It contains the original folder name used to match against torrent names.
type Movie struct {
	Name string
}

// movieResponse represents the JSON response structure from Radarr API.
// It contains the movieFile object with originalFilePath for matching torrents.
type movieResponse struct {
	MovieFile *struct {
		OriginalFilePath string `json:"originalFilePath"`
	} `json:"movieFile"`
}

// NewClient creates and returns a new Radarr API client.
// The client is initialized with a 30-second timeout for all HTTP requests.
func NewClient(host, apiKey string) *Client {
	return &Client{
		host:   host,
		apiKey: apiKey,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// GetMovies retrieves all movies from Radarr that have associated files.
// It extracts the first folder name from the originalFilePath to match
// against qBittorrent torrent names. Returns only movies with valid file paths.
func (c *Client) GetMovies() ([]Movie, error) {
	req, err := http.NewRequest("GET", c.host+"/api/v3/movie", nil)
	if err != nil {
		return nil, fmt.Errorf("create request failed: %w", err)
	}

	req.Header.Set("X-Api-Key", c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get movies failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response failed: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		snippet := string(body)
		if len(snippet) > 300 {
			snippet = snippet[:300] + "..."
		}
		return nil, fmt.Errorf("get movies returned status %d: %s", resp.StatusCode, snippet)
	}

	var movies []movieResponse
	if err := json.Unmarshal(body, &movies); err != nil {
		return nil, fmt.Errorf("decode movies failed: %w", err)
	}

	var result []Movie
	for _, movie := range movies {
		if movie.MovieFile == nil || movie.MovieFile.OriginalFilePath == "" {
			continue
		}

		normalizedPath := strings.ReplaceAll(movie.MovieFile.OriginalFilePath, "\\", "/")
		for part := range strings.SplitSeq(normalizedPath, "/") {
			if part != "" {
				result = append(result, Movie{Name: part})
				break
			}
		}
	}

	return result, nil
}
