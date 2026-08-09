package agents

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"company-researcher/backend/internal/models"
	"company-researcher/backend/utils/llm"
)

//go:embed prompts/resume_parser.txt
var resumeParserSystemPrompt string

// RealResumeParser asks an LLM to normalize raw resume text into
// structured JSON.
type RealResumeParser struct {
	llm llm.Client
}

func NewRealResumeParser(llmClient llm.Client) *RealResumeParser {
	return &RealResumeParser{llm: llmClient}
}

func (a *RealResumeParser) Name() string { return "resume_parser" }

func (a *RealResumeParser) Parse(ctx context.Context, resumeText string) (models.ParsedResume, error) {
	raw, err := a.llm.Complete(ctx, resumeParserSystemPrompt, resumeText)
	if err != nil {
		return models.ParsedResume{}, fmt.Errorf("llm parsing: %w", err)
	}

	var parsed models.ParsedResume
	if err := json.Unmarshal([]byte(llm.StripCodeFences(raw)), &parsed); err != nil {
		return models.ParsedResume{}, fmt.Errorf("parsing llm response: %w", err)
	}
	return parsed, nil
}

// MockResumeParser is used when no LLM is configured.
type MockResumeParser struct{}

func NewMockResumeParser() *MockResumeParser { return &MockResumeParser{} }

func (a *MockResumeParser) Name() string { return "resume_parser" }

func (a *MockResumeParser) Parse(ctx context.Context, resumeText string) (models.ParsedResume, error) {
	return models.ParsedResume{
		Skills:       []string{"Go (mock)", "Kubernetes (mock)"},
		Experience:   []string{"Software Engineer at Example Corp (mock)"},
		Projects:     []string{"Sample project (mock)"},
		Achievements: []string{"Sample achievement (mock)"},
	}, nil
}
