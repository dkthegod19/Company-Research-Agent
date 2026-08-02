package services

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"company-researcher/backend/utils/cache"
	"company-researcher/backend/utils/searchprovider"
)

const searchCacheTTL = 24 * time.Hour

// SearchService is the only thing agents call for web search — never a
// provider's API directly. Swapping Firecrawl for Tavily/SerpAPI/Exa later
// means changing the provider passed in here, nothing in the agents.
// Results are cached for 24h since search is the expensive, rate-limited
// step and the same company/role gets searched repeatedly.
type SearchService struct {
	provider searchprovider.Provider
	cache    cache.Cache
}

func NewSearchService(provider searchprovider.Provider, c cache.Cache) *SearchService {
	return &SearchService{provider: provider, cache: c}
}

func (s *SearchService) Search(ctx context.Context, query string) ([]searchprovider.Result, error) {
	key := "search:" + query

	if cached, found, err := s.cache.Get(ctx, key); err != nil {
		log.Printf("search cache get failed for %q: %v", query, err)
	} else if found {
		var results []searchprovider.Result
		if err := json.Unmarshal([]byte(cached), &results); err == nil {
			return results, nil
		}
		log.Printf("search cache entry for %q was corrupt, ignoring: %v", query, err)
	}

	results, err := s.provider.Search(ctx, query)
	if err != nil {
		return nil, err
	}

	if encoded, err := json.Marshal(results); err != nil {
		log.Printf("search cache encode failed for %q: %v", query, err)
	} else if err := s.cache.Set(ctx, key, string(encoded), searchCacheTTL); err != nil {
		log.Printf("search cache set failed for %q: %v", query, err)
	}

	return results, nil
}
