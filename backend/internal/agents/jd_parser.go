package agents

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"company-researcher/backend/internal/models"
	"company-researcher/backend/utils/llm"
)

//go:embed prompts/jd_parser.txt
var jdParserSystemPrompt string

// RealJDParser asks an LLM to normalize a raw job description into
// structured JSON.
type RealJDParser struct {
	llm llm.Client
}

func NewRealJDParser(llmClient llm.Client) *RealJDParser {
	return &RealJDParser{llm: llmClient}
}

func (a *RealJDParser) Name() string { return "jd_parser" }

func (a *RealJDParser) Parse(ctx context.Context, jdText string) (models.JobDescription, error) {
	raw, err := a.llm.Complete(ctx, jdParserSystemPrompt, jdText)
	if err != nil {
		return models.JobDescription{}, fmt.Errorf("llm parsing: %w", err)
	}

	var parsed models.JobDescription
	if err := json.Unmarshal([]byte(llm.StripCodeFences(raw)), &parsed); err != nil {
		return models.JobDescription{}, fmt.Errorf("parsing llm response: %w", err)
	}
	return parsed, nil
}

// MockJDParser is used when no LLM is configured.
type MockJDParser struct{}

func NewMockJDParser() *MockJDParser { return &MockJDParser{} }

func (a *MockJDParser) Name() string { return "jd_parser" }

func (a *MockJDParser) Parse(ctx context.Context, jdText string) (models.JobDescription, error) {
	return models.JobDescription{
		RequiredSkills:   []string{"Go (mock)", "Distributed Systems (mock)"},
		PreferredSkills:  []string{"Kafka (mock)"},
		Responsibilities: []string{"Design and build backend services (mock)"},
		NiceToHave:       []string{"Open source contributions (mock)"},
	}, nil
}
