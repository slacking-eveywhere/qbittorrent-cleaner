package qbittorrent

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

// Client represents a qBittorrent API client.
// It maintains authentication state through cookies and provides methods
// to interact with the qBittorrent Web API.
type Client struct {
	host     string
	username string
	password string
	client   *http.Client
}

// Torrent represents a torrent entry from qBittorrent API.
// It contains basic torrent information including name, category, and hash values.
type Torrent struct {
	Name       string `json:"name"`
	Category   string `json:"category"`
	InfoHashV1 string `json:"infohash_v1"`
	InfoHashV2 string `json:"infohash_v2"`
	AddedOn    int    `json:"added_on"`
}

// Movie represents a simplified torrent entry with essential information.
// Used for filtering and comparing torrents by category.
type Movie struct {
	Name     string
	InfoHash string
	AddedOn  int
}

// NewClient creates and returns a new qBittorrent API client.
// The client is initialized with cookie jar for session management
// and a 30-second timeout for all HTTP requests.
func NewClient(host, username, password string) *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{
		host:     host,
		username: username,
		password: password,
		client: &http.Client{
			Jar:     jar,
			Timeout: 30 * time.Second,
		},
	}
}

// getBaseURL normalizes and returns host as scheme://host, preserving port.
// If scheme is missing, http:// is assumed.
func (c *Client) getBaseURL() string {
	host := strings.TrimSpace(c.host)
	if host == "" {
		return ""
	}
	if !strings.Contains(host, "://") {
		host = "http://" + host
	}

	u, err := url.Parse(host)
	if err != nil {
		return host
	}
	if u.Scheme == "" {
		u.Scheme = "http"
	}
	if u.Host == "" {
		u.Host = u.Path
		u.Path = ""
	}
	return u.Scheme + "://" + u.Host
}

// Login authenticates with the qBittorrent Web API.
// It must be called before any other API operations.
// The session is maintained through cookies in the HTTP client.
func (c *Client) Login() error {
	data := url.Values{}
	data.Set("username", c.username)
	data.Set("password", c.password)

	req, err := http.NewRequest("POST", c.getBaseURL()+"/api/v2/auth/login", strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("create request failed: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Referer", c.getBaseURL())

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read login response failed: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		snippet := string(body)
		if len(snippet) > 300 {
			snippet = snippet[:300] + "..."
		}
		return fmt.Errorf("login failed with status %d: %s", resp.StatusCode, snippet)
	}

	status := strings.TrimSpace(string(body))
	if status != "Ok." {
		return fmt.Errorf("login failed: unexpected response body %q", status)
	}

	return nil
}

// GetTorrents retrieves all torrents from qBittorrent.
// Returns a slice of Torrent objects with full torrent information.
func (c *Client) GetTorrents() ([]Torrent, error) {
	resp, err := c.client.Get(c.getBaseURL() + "/api/v2/torrents/info")
	if err != nil {
		return nil, fmt.Errorf("get torrents failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read torrents response failed: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		snippet := string(body)
		if len(snippet) > 300 {
			snippet = snippet[:300] + "..."
		}
		return nil, fmt.Errorf("get torrents failed with status %d: %s", resp.StatusCode, snippet)
	}

	var torrents []Torrent
	if err := json.Unmarshal(body, &torrents); err != nil {
		return nil, fmt.Errorf("decode torrents failed: %w", err)
	}

	return torrents, nil
}

// GetTorrentsByCategory retrieves torrents filtered by the specified category.
// Returns a simplified Movie slice containing only name, hash, and addedOn timestamp.
// Prefers InfoHashV2 over InfoHashV1 when available.
func (c *Client) GetTorrentsByCategory(category string) ([]Movie, error) {
	torrents, err := c.GetTorrents()
	if err != nil {
		return nil, err
	}

	var result []Movie
	for _, torrent := range torrents {
		if torrent.Category == category {
			infoHash := torrent.InfoHashV2
			if infoHash == "" {
				infoHash = torrent.InfoHashV1
			}
			result = append(result, Movie{
				Name:     torrent.Name,
				InfoHash: infoHash,
				AddedOn:  torrent.AddedOn,
			})
		}
	}

	return result, nil
}

// DeleteTorrents removes torrents from qBittorrent by their info hashes.
// Files are preserved (deleteFiles=false). Returns nil if hashes slice is empty.
// Multiple hashes are joined with "|" separator as required by the API.
func (c *Client) DeleteTorrents(hashes []string) error {
	if len(hashes) == 0 {
		return nil
	}

	data := url.Values{}
	data.Set("hashes", strings.Join(hashes, "|"))
	data.Set("deleteFiles", "false")

	resp, err := c.client.PostForm(c.getBaseURL()+"/api/v2/torrents/delete", data)
	if err != nil {
		return fmt.Errorf("delete torrents failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("delete torrents failed with status: %d", resp.StatusCode)
	}

	return nil
}
