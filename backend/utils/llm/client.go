// Package llm abstracts LLM calls behind a single interface, mirroring
// pkg/searchprovider: agents call Client, never a provider's API directly,
// so swapping OpenAI for Anthropic/Gemini later means adding one file.
package llm

import "context"

type Client interface {
	// Complete sends a system + user prompt and returns the model's raw
	// text response.
	Complete(ctx context.Context, systemPrompt, userPrompt string) (string, error)
}
