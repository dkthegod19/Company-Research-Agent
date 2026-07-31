// Package searchprovider abstracts web search behind a single interface so
// agents never call a search API directly — only SearchService does, and
// swapping providers (Firecrawl, Tavily, SerpAPI, Exa) means writing one
// new file here, not touching any agent.
package searchprovider

import "context"

type Result struct {
	Title   string
	URL     string
	Content string
}

type Provider interface {
	Search(ctx context.Context, query string) ([]Result, error)
}
