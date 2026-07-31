package main

import (
	"log"
	"net/http"

	"company-researcher/backend/internal/agents"
	"company-researcher/backend/internal/api"
	"company-researcher/backend/internal/config"
	"company-researcher/backend/internal/services"
	"company-researcher/backend/internal/storage"
	"company-researcher/backend/pkg/llm"
	"company-researcher/backend/pkg/searchprovider"
)

func main() {
	cfg := config.Load()

	searchService := services.NewSearchService(newSearchProvider(cfg))
	llmClient := newLLMClient(cfg)
	companyAgent := newCompanyAgent(cfg, searchService, llmClient)

	store := storage.NewJobStore()
	researchService := services.NewResearchService(store, companyAgent)
	router := api.NewRouter(researchService)

	log.Printf("listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, router); err != nil {
		log.Fatal(err)
	}
}

// newSearchProvider picks a provider based on which API key is configured.
// Agents never call a provider directly — they go through SearchService.
func newSearchProvider(cfg config.Config) searchprovider.Provider {
	switch {
	case cfg.FirecrawlAPIKey != "":
		return searchprovider.NewFirecrawlProvider(cfg.FirecrawlAPIKey)
	default:
		return searchprovider.NoopProvider{}
	}
}

func newLLMClient(cfg config.Config) llm.Client {
	if cfg.OpenAIAPIKey == "" {
		return llm.NoopClient{}
	}
	return llm.NewOpenAIClient(cfg.OpenAIAPIKey, cfg.OpenAIModel)
}

// newCompanyAgent uses the real search+LLM pipeline only when both a search
// provider and an LLM are configured; otherwise it falls back to mock data
// so the app still runs for anyone cloning the repo without API keys.
func newCompanyAgent(cfg config.Config, search agents.Searcher, llmClient llm.Client) agents.CompanyAgent {
	if cfg.FirecrawlAPIKey == "" || cfg.OpenAIAPIKey == "" {
		return agents.NewMockCompanyAgent()
	}
	return agents.NewRealCompanyAgent(search, llmClient)
}
