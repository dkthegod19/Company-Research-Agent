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

//go:embed prompts/company_agent.txt
var companyAgentSystemPrompt string

// RealCompanyAgent searches the web for company info and asks an LLM to
// synthesize the raw snippets into a structured CompanyOverview.
type RealCompanyAgent struct {
	search Searcher
	llm    llm.Client
}

func NewRealCompanyAgent(search Searcher, llmClient llm.Client) *RealCompanyAgent {
	return &RealCompanyAgent{search: search, llm: llmClient}
}

func (a *RealCompanyAgent) Name() string { return "company_agent" }

func (a *RealCompanyAgent) Research(ctx context.Context, company string) (models.CompanyOverview, error) {
	queries := []string{
		fmt.Sprintf("%s company overview mission products", company),
		fmt.Sprintf("%s engineering blog technology stack", company),
		fmt.Sprintf("%s recent news", company),
		fmt.Sprintf("%s competitors", company),
	}

	var snippets strings.Builder
	for _, q := range queries {
		results, err := a.search.Search(ctx, q)
		if err != nil {
			return models.CompanyOverview{}, fmt.Errorf("search %q: %w", q, err)
		}
		for _, r := range results {
			fmt.Fprintf(&snippets, "- %s (%s): %s\n", r.Title, r.URL, r.Content)
		}
	}

	userPrompt := fmt.Sprintf("Company: %s\n\nSearch results:\n%s", company, snippets.String())
	raw, err := a.llm.Complete(ctx, companyAgentSystemPrompt, userPrompt)
	if err != nil {
		return models.CompanyOverview{}, fmt.Errorf("llm synthesis: %w", err)
	}

	var overview models.CompanyOverview
	if err := json.Unmarshal([]byte(stripCodeFences(raw)), &overview); err != nil {
		return models.CompanyOverview{}, fmt.Errorf("parsing llm response: %w", err)
	}
	return overview, nil
}

// stripCodeFences defensively removes ```json ... ``` wrapping in case the
// model ignores the "respond with JSON only" instruction.
func stripCodeFences(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
