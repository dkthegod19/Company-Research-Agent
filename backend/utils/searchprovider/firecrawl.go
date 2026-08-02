package searchprovider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const firecrawlSearchURL = "https://api.firecrawl.dev/v1/search"

type FirecrawlProvider struct {
	apiKey string
	client *http.Client
	limit  int
}

func NewFirecrawlProvider(apiKey string) *FirecrawlProvider {
	return &FirecrawlProvider{
		apiKey: apiKey,
		client: &http.Client{Timeout: 15 * time.Second},
		limit:  5,
	}
}

type firecrawlRequest struct {
	Query string `json:"query"`
	Limit int    `json:"limit"`
}

type firecrawlResponse struct {
	Success bool `json:"success"`
	Data    []struct {
		URL         string `json:"url"`
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"data"`
	Error string `json:"error"`
}

func (p *FirecrawlProvider) Search(ctx context.Context, query string) ([]Result, error) {
	body, err := json.Marshal(firecrawlRequest{Query: query, Limit: p.limit})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, firecrawlSearchURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("firecrawl request failed: %w", err)
	}
	defer resp.Body.Close()

	var parsed firecrawlResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("firecrawl response decode failed: %w", err)
	}
	if resp.StatusCode != http.StatusOK || !parsed.Success {
		return nil, fmt.Errorf("firecrawl search failed (status %d): %s", resp.StatusCode, parsed.Error)
	}

	results := make([]Result, 0, len(parsed.Data))
	for _, d := range parsed.Data {
		results = append(results, Result{Title: d.Title, URL: d.URL, Content: d.Description})
	}
	return results, nil
}
