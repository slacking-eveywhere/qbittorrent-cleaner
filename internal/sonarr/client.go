package sonarr

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Client represents a Sonarr API client.
// It provides methods to interact with the Sonarr v3 API
// for retrieving TV series episode information.
type Client struct {
	host   string
	apiKey string
	client *http.Client
}

// Series represents a simplified series/episode entry from Sonarr.
// It contains the original folder/file name used to match against torrent names.
type Series struct {
	Name string
}

// seriesResponse represents the JSON response structure from Sonarr /api/v3/series endpoint.
// It contains the series ID used to fetch episode files.
type seriesResponse struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// episodeFileResponse represents the JSON response structure from Sonarr /api/v3/episodefile endpoint.
// It contains episode file information including original paths and scene names for torrent matching.
type episodeFileResponse struct {
	ID               int    `json:"id"`
	SeriesID         int    `json:"seriesId"`
	Path             string `json:"path"`
	RelativePath     string `json:"relativePath"`
	SceneName        string `json:"sceneName"`
	OriginalFilePath string `json:"originalFilePath"`
}

// NewClient creates and returns a new Sonarr API client.
// The client is initialized with a 60-second timeout for all HTTP requests.
func NewClient(host, apiKey string) *Client {
	return &Client{
		host:   host,
		apiKey: apiKey,
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

// GetSeries retrieves all TV series episodes from Sonarr that have associated files.
// It first fetches all series, then retrieves episode files for each series.
// Priority for matching: sceneName > originalFilePath > path first folder.
// Returns a flat array of unique episode/series names to match against qBittorrent torrents.
func (c *Client) GetSeries() ([]Series, error) {
	// Step 1: Fetch all series
	req, err := http.NewRequest("GET", c.host+"/api/v3/series", nil)
	if err != nil {
		return nil, fmt.Errorf("create series request failed: %w", err)
	}
	req.Header.Set("X-Api-Key", c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get series failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read series response failed: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		snippet := string(body)
		if len(snippet) > 300 {
			snippet = snippet[:300] + "..."
		}
		return nil, fmt.Errorf("get series returned status %d: %s", resp.StatusCode, snippet)
	}

	var allSeries []seriesResponse
	if err := json.Unmarshal(body, &allSeries); err != nil {
		return nil, fmt.Errorf("decode series failed: %w", err)
	}

	// Step 2: Fetch episode files for each series
	var result []Series
	episodeMap := make(map[string]bool)

	for _, series := range allSeries {
		episodeFiles, err := c.getEpisodeFilesForSeries(series.ID)
		if err != nil {
			log.Printf("sonarr: get episode files failed for series %d: %v", series.ID, err)
			continue
		}

		for _, episode := range episodeFiles {
			// Priority: sceneName > originalFilePath > path first folder
			var name string

			if episode.SceneName != "" {
				name = episode.SceneName
			} else if episode.OriginalFilePath != "" {
				// Extract first non-empty folder from originalFilePath
				for part := range strings.SplitSeq(episode.OriginalFilePath, "/") {
					if part != "" {
						name = part
						break
					}
				}
			} else if episode.Path != "" {
				// Fallback to first folder from path
				for part := range strings.SplitSeq(episode.Path, "/") {
					if part != "" {
						name = part
						break
					}
				}
			}

			// Only add if not already in map
			if name != "" && !episodeMap[name] {
				episodeMap[name] = true
				result = append(result, Series{Name: name})
			}
		}
	}

	return result, nil
}

// getEpisodeFilesForSeries retrieves all episode files for a specific series ID.
// It calls the Sonarr /api/v3/episodefile endpoint with the seriesId parameter.
// Returns episode file information including paths and scene names.
func (c *Client) getEpisodeFilesForSeries(seriesID int) ([]episodeFileResponse, error) {
	url := c.host + "/api/v3/episodefile?seriesId=" + strconv.Itoa(seriesID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create episode files request failed: %w", err)
	}
	req.Header.Set("X-Api-Key", c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("get episode files failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read episode files response failed: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		snippet := string(body)
		if len(snippet) > 300 {
			snippet = snippet[:300] + "..."
		}
		return nil, fmt.Errorf("get episode files returned status %d: %s", resp.StatusCode, snippet)
	}

	var episodeFiles []episodeFileResponse
	if err := json.Unmarshal(body, &episodeFiles); err != nil {
		return nil, fmt.Errorf("decode episode files failed: %w", err)
	}

	return episodeFiles, nil
}
