package services

import (
	"context"

	"company-researcher/backend/utils/searchprovider"
)

// SearchService is the only thing agents call for web search — never a
// provider's API directly. Swapping Firecrawl for Tavily/SerpAPI/Exa later
// means changing the provider passed in here, nothing in the agents.
type SearchService struct {
	provider searchprovider.Provider
}

func NewSearchService(provider searchprovider.Provider) *SearchService {
	return &SearchService{provider: provider}
}

func (s *SearchService) Search(ctx context.Context, query string) ([]searchprovider.Result, error) {
	return s.provider.Search(ctx, query)
}
