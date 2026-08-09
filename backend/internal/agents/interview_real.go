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

//go:embed prompts/interview_agent.txt
var interviewAgentSystemPrompt string

// RealInterviewAgent searches the web for interview experiences and asks
// an LLM to synthesize them into structured InterviewPrep.
type RealInterviewAgent struct {
	search Searcher
	llm    llm.Client
}

func NewRealInterviewAgent(search Searcher, llmClient llm.Client) *RealInterviewAgent {
	return &RealInterviewAgent{search: search, llm: llmClient}
}

func (a *RealInterviewAgent) Name() string { return "interview_agent" }

func (a *RealInterviewAgent) Research(ctx context.Context, company, role string) (models.InterviewPrep, error) {
	queries := []string{
		fmt.Sprintf("%s %s interview process rounds", company, role),
		fmt.Sprintf("%s %s interview questions", company, role),
		fmt.Sprintf("%s system design interview", company),
		fmt.Sprintf("%s interview experience leetcode glassdoor", company),
	}

	var snippets strings.Builder
	for _, q := range queries {
		results, err := a.search.Search(ctx, q)
		if err != nil {
			return models.InterviewPrep{}, fmt.Errorf("search %q: %w", q, err)
		}
		for _, r := range results {
			fmt.Fprintf(&snippets, "- %s (%s): %s\n", r.Title, r.URL, r.Content)
		}
	}

	userPrompt := fmt.Sprintf("Company: %s\nRole: %s\n\nSearch results:\n%s", company, role, snippets.String())
	raw, err := a.llm.Complete(ctx, interviewAgentSystemPrompt, userPrompt)
	if err != nil {
		return models.InterviewPrep{}, fmt.Errorf("llm synthesis: %w", err)
	}

	var prep models.InterviewPrep
	if err := json.Unmarshal([]byte(llm.StripCodeFences(raw)), &prep); err != nil {
		return models.InterviewPrep{}, fmt.Errorf("parsing llm response: %w", err)
	}
	return prep, nil
}
