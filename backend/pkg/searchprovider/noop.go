package searchprovider

import (
	"context"
	"errors"
)

// NoopProvider is used when no search API key is configured. Agents get a
// clear error instead of a nil-pointer panic, and mock agents (which don't
// call Search) are unaffected.
type NoopProvider struct{}

func (NoopProvider) Search(ctx context.Context, query string) ([]Result, error) {
	return nil, errors.New("no search provider configured: set FIRECRAWL_API_KEY (or another provider key) in .env")
}
