package agents

import (
	"context"

	"company-researcher/backend/internal/models"
)

// MockResumeAgent returns static data until resume/JD parsing + LLM-based
// matching is implemented.
type MockResumeAgent struct{}

func NewMockResumeAgent() *MockResumeAgent { return &MockResumeAgent{} }

func (a *MockResumeAgent) Name() string { return "resume_agent" }

func (a *MockResumeAgent) Match(ctx context.Context, resumeText, jdText, company, role string) (models.SkillMatch, error) {
	if resumeText == "" {
		return models.SkillMatch{}, nil
	}
	return models.SkillMatch{
		MatchPercent:      72,
		Strengths:         []string{"Go (mock)", "Kubernetes (mock)", "Distributed Systems (mock)"},
		Weaknesses:        []string{"Kafka (mock)", "Redis (mock)"},
		MissingSkills:     []string{"AWS IAM (mock)"},
		ProjectsToMention: []string{"Sample project (mock)"},
	}, nil
}
