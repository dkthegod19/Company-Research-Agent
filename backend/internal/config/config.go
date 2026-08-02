package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds runtime configuration, primarily API keys for services that
// aren't wired up yet (agents currently return mock data).
type Config struct {
	Port             string
	OpenAIAPIKey     string
	OpenAIModel      string
	OpenRouterAPIKey string
	OpenRouterModel  string
	AnthropicAPIKey  string
	TavilyAPIKey     string
	SerpAPIKey       string
	FirecrawlAPIKey  string
	RedisAddr        string
	RedisDB          int
}

// Load reads a .env file if present (ignored if missing) and falls back to
// process environment variables.
func Load() Config {
	_ = godotenv.Load()

	return Config{
		Port:             getEnv("PORT", "8080"),
		OpenAIAPIKey:     os.Getenv("OPENAI_API_KEY"),
		OpenAIModel:      getEnv("OPENAI_MODEL", "gpt-4o-mini"),
		OpenRouterAPIKey: os.Getenv("OPENROUTER_API_KEY"),
		OpenRouterModel:  getEnv("OPENROUTER_MODEL", "openai/gpt-4o-mini"),
		AnthropicAPIKey:  os.Getenv("ANTHROPIC_API_KEY"),
		TavilyAPIKey:     os.Getenv("TAVILY_API_KEY"),
		SerpAPIKey:       os.Getenv("SERPAPI_API_KEY"),
		FirecrawlAPIKey:  os.Getenv("FIRECRAWL_API_KEY"),
		RedisAddr:        getEnv("REDIS_ADDR", "localhost:6379"),
		RedisDB:          getEnvInt("REDIS_DB", 1),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
