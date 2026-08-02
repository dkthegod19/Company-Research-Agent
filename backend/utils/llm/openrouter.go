package llm

import (
	"net/http"
	"time"
)

const openRouterChatURL = "https://openrouter.ai/api/v1/chat/completions"

// NewOpenRouterClient talks to OpenRouter, which proxies many providers
// (OpenAI, Anthropic, etc.) behind the same chat-completions schema as
// OpenAI itself — model must be provider-prefixed, e.g. "openai/gpt-4o-mini"
// or "anthropic/claude-3.5-sonnet".
func NewOpenRouterClient(apiKey, model string) *chatCompletionsClient {
	if model == "" {
		model = "openai/gpt-4o-mini"
	}
	return &chatCompletionsClient{
		provider: "openrouter",
		baseURL:  openRouterChatURL,
		apiKey:   apiKey,
		model:    model,
		client:   &http.Client{Timeout: 30 * time.Second},
	}
}
