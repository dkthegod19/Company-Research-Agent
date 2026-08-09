package agents

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"company-researcher/backend/internal/models"
	"company-researcher/backend/utils/llm"
)

//go:embed prompts/culture_agent.txt
var cultureAgentSystemPrompt string

// RealCultureAgent searches Reddit/Glassdoor/Blind-style sources and asks
// an LLM to cluster recurring themes rather than just list opinions.
type RealCultureAgent struct {
	search Searcher
	llm    llm.Client
}

func NewRealCultureAgent(search Searcher, llmClient llm.Client) *RealCultureAgent {
	return &RealCultureAgent{search: search, llm: llmClient}
}

func (a *RealCultureAgent) Name() string { return "culture_agent" }

func (a *RealCultureAgent) Research(ctx context.Context, company string) (models.CultureInsights, error) {
	queries := []string{
		fmt.Sprintf("%s culture reddit", company),
		fmt.Sprintf("%s glassdoor reviews", company),
		fmt.Sprintf("%s blind app reviews", company),
		fmt.Sprintf("%s engineering work life balance", company),
	}

	var snippets strings.Builder
	for _, q := range queries {
		results, err := a.search.Search(ctx, q)
		if err != nil {
			return models.CultureInsights{}, fmt.Errorf("search %q: %w", q, err)
		}
		for _, r := range results {
			fmt.Fprintf(&snippets, "- %s (%s): %s\n", r.Title, r.URL, r.Content)
		}
	}

	userPrompt := fmt.Sprintf("Company: %s\n\nSearch results:\n%s", company, snippets.String())
	raw, err := a.llm.Complete(ctx, cultureAgentSystemPrompt, userPrompt)
	if err != nil {
		return models.CultureInsights{}, fmt.Errorf("llm synthesis: %w", err)
	}

	var insights models.CultureInsights
	if err := json.Unmarshal([]byte(llm.StripCodeFences(raw)), &insights); err != nil {
		return models.CultureInsights{}, fmt.Errorf("parsing llm response: %w", err)
	}
	return insights, nil
}
