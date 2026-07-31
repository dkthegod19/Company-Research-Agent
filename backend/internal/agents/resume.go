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

func (a *MockResumeAgent) Match(ctx context.Context, resume, company, role string) (models.SkillMatch, error) {
	if resume == "" {
		return models.SkillMatch{}, nil
	}
	return models.SkillMatch{
		MatchPercent:  72,
		Strengths:     []string{"Go", "Kubernetes", "Distributed Systems"},
		Weaknesses:    []string{"Kafka", "Redis"},
		MissingSkills: []string{"AWS IAM"},
	}, nil
}
