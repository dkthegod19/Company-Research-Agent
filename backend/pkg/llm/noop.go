package llm

import (
	"context"
	"errors"
)

// NoopClient is used when no LLM API key is configured.
type NoopClient struct{}

func (NoopClient) Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	return "", errors.New("no LLM configured: set OPENAI_API_KEY (or another provider key) in .env")
}
