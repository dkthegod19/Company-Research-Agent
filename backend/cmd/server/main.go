package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"company-researcher/backend/internal/agents"
	"company-researcher/backend/internal/api"
	"company-researcher/backend/internal/config"
	"company-researcher/backend/internal/services"
	"company-researcher/backend/internal/storage"
	"company-researcher/backend/utils/cache"
	"company-researcher/backend/utils/llm"
	"company-researcher/backend/utils/searchprovider"
)

func main() {
	cfg := config.Load()

	searchService := services.NewSearchService(newSearchProvider(cfg), newCache(cfg))
	llmClient := newLLMClient(cfg)
	companyAgent := newCompanyAgent(cfg, searchService, llmClient)
	cultureAgent := newCultureAgent(cfg, searchService, llmClient)
	interviewAgent := newInterviewAgent(cfg, searchService, llmClient)
	resumeAgent := newResumeAgent(cfg, llmClient)
	resumeParser := newResumeParser(cfg, llmClient)
	jdParser := newJDParser(cfg, llmClient)
	messageAgent := newMessageAgent(cfg, llmClient)

	store := storage.NewJobStore()
	researchService := services.NewResearchService(store, companyAgent, cultureAgent, interviewAgent, resumeAgent, resumeParser, jdParser)

	comparisonStore := storage.NewComparisonStore()
	comparisonService := services.NewComparisonService(comparisonStore, companyAgent, cultureAgent, interviewAgent, llmClient)

	router := api.NewRouter(researchService, comparisonService, resumeParser, messageAgent)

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

// newCache tries Redis (24h search cache, shared across processes/restarts)
// and falls back to an in-memory cache if Redis is unreachable, so caching
// degrades gracefully rather than failing every search.
func newCache(cfg config.Config) cache.Cache {
	redisCache := cache.NewRedisCache(cfg.RedisAddr, cfg.RedisDB)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := redisCache.Ping(ctx); err != nil {
		log.Printf("redis unreachable at %s (db %d), falling back to in-memory cache: %v", cfg.RedisAddr, cfg.RedisDB, err)
		return cache.NewInMemoryCache()
	}
	log.Printf("using redis cache at %s (db %d)", cfg.RedisAddr, cfg.RedisDB)
	return redisCache
}

// newLLMClient prefers OpenRouter (one key, many providers/models) and
// falls back to calling OpenAI directly if only that key is set.
func newLLMClient(cfg config.Config) llm.Client {
	switch {
	case cfg.OpenRouterAPIKey != "":
		return llm.NewOpenRouterClient(cfg.OpenRouterAPIKey, cfg.OpenRouterModel)
	case cfg.OpenAIAPIKey != "":
		return llm.NewOpenAIClient(cfg.OpenAIAPIKey, cfg.OpenAIModel)
	default:
		return llm.NoopClient{}
	}
}

func hasLLMConfigured(cfg config.Config) bool {
	return cfg.OpenRouterAPIKey != "" || cfg.OpenAIAPIKey != ""
}

// newCompanyAgent uses the real search+LLM pipeline only when both a search
// provider and an LLM are configured; otherwise it falls back to mock data
// so the app still runs for anyone cloning the repo without API keys.
func newCompanyAgent(cfg config.Config, search agents.Searcher, llmClient llm.Client) agents.CompanyAgent {
	if cfg.FirecrawlAPIKey == "" || !hasLLMConfigured(cfg) {
		return agents.NewMockCompanyAgent()
	}
	return agents.NewRealCompanyAgent(search, llmClient)
}

func newCultureAgent(cfg config.Config, search agents.Searcher, llmClient llm.Client) agents.CultureAgent {
	if cfg.FirecrawlAPIKey == "" || !hasLLMConfigured(cfg) {
		return agents.NewMockCultureAgent()
	}
	return agents.NewRealCultureAgent(search, llmClient)
}

func newInterviewAgent(cfg config.Config, search agents.Searcher, llmClient llm.Client) agents.InterviewAgent {
	if cfg.FirecrawlAPIKey == "" || !hasLLMConfigured(cfg) {
		return agents.NewMockInterviewAgent()
	}
	return agents.NewRealInterviewAgent(search, llmClient)
}

func newResumeAgent(cfg config.Config, llmClient llm.Client) agents.ResumeAgent {
	if !hasLLMConfigured(cfg) {
		return agents.NewMockResumeAgent()
	}
	return agents.NewRealResumeAgent(llmClient)
}

func newResumeParser(cfg config.Config, llmClient llm.Client) agents.ResumeParserAgent {
	if !hasLLMConfigured(cfg) {
		return agents.NewMockResumeParser()
	}
	return agents.NewRealResumeParser(llmClient)
}

func newJDParser(cfg config.Config, llmClient llm.Client) agents.JDParserAgent {
	if !hasLLMConfigured(cfg) {
		return agents.NewMockJDParser()
	}
	return agents.NewRealJDParser(llmClient)
}

func newMessageAgent(cfg config.Config, llmClient llm.Client) agents.MessageAgent {
	if !hasLLMConfigured(cfg) {
		return agents.NewMockMessageAgent()
	}
	return agents.NewRealMessageAgent(llmClient)
}
