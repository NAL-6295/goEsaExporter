package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/NAL-6295/goEsaExporter/config"
	"github.com/NAL-6295/goEsaExporter/model"
)

// Client communicates with the esa.io API.
type Client struct {
	httpClient *http.Client
	token      string
	endpoint   string
	team       string
}

// New creates a new esa.io API client.
func New(cfg *config.Config) *Client {
	return &Client{
		httpClient: &http.Client{},
		token:      cfg.Token,
		endpoint:   config.Endpoint,
		team:       cfg.Team,
	}
}

// FetchPosts fetches a page of posts from the esa.io API.
func (c *Client) FetchPosts(ctx context.Context, page int) (*model.Posts, error) {
	url := c.endpoint + "/teams/" + c.team + "/posts?page=" + strconv.Itoa(page)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Add("Authorization", "Bearer "+c.token)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch posts (page %d): %w", page, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code %d for page %d", resp.StatusCode, page)
	}

	var posts model.Posts
	if err := json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		return nil, fmt.Errorf("failed to decode response for page %d: %w", page, err)
	}

	return &posts, nil
}
