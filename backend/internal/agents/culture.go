package agents

import (
	"context"

	"company-researcher/backend/internal/models"
)

// MockCultureAgent returns static data until Reddit/Glassdoor/Blind
// scraping + theme clustering is implemented.
type MockCultureAgent struct{}

func NewMockCultureAgent() *MockCultureAgent { return &MockCultureAgent{} }

func (a *MockCultureAgent) Name() string { return "culture_agent" }

func (a *MockCultureAgent) Research(ctx context.Context, company string) (models.CultureInsights, error) {
	return models.CultureInsights{
		Pros:                []string{"Strong mentorship (mock)", "Good work-life balance (mock)"},
		Cons:                []string{"Slow promotion cycle (mock)"},
		WorkLifeBalance:     "Generally positive, occasional crunch (mock).",
		InterviewDifficulty: "Medium-Hard (mock).",
	}, nil
}
