package agents

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"company-researcher/backend/internal/models"
	"company-researcher/backend/utils/llm"
)

//go:embed prompts/skill_match.txt
var skillMatchSystemPrompt string

// RealResumeAgent asks an LLM to score a resume against a job description
// (or, if none was provided, against the role/company alone).
type RealResumeAgent struct {
	llm llm.Client
}

func NewRealResumeAgent(llmClient llm.Client) *RealResumeAgent {
	return &RealResumeAgent{llm: llmClient}
}

func (a *RealResumeAgent) Name() string { return "resume_agent" }

func (a *RealResumeAgent) Match(ctx context.Context, resumeText, jdText, company, role string) (models.SkillMatch, error) {
	if resumeText == "" {
		return models.SkillMatch{}, nil
	}

	jd := jdText
	if jd == "" {
		jd = fmt.Sprintf("(not provided — infer typical expectations for a %s role at %s)", role, company)
	}
	userPrompt := fmt.Sprintf("Role: %s at %s\n\nResume:\n%s\n\nJob Description:\n%s", role, company, resumeText, jd)

	raw, err := a.llm.Complete(ctx, skillMatchSystemPrompt, userPrompt)
	if err != nil {
		return models.SkillMatch{}, fmt.Errorf("llm skill match: %w", err)
	}

	var match models.SkillMatch
	if err := json.Unmarshal([]byte(llm.StripCodeFences(raw)), &match); err != nil {
		return models.SkillMatch{}, fmt.Errorf("parsing llm response: %w", err)
	}
	return match, nil
}
