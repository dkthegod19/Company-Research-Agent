package agents

import (
	"context"
	"fmt"

	"company-researcher/backend/internal/models"
)

// MockCompanyAgent returns static data. Swap for a real implementation that
// calls a SearchProvider + LLM once search API keys are wired up.
type MockCompanyAgent struct{}

func NewMockCompanyAgent() *MockCompanyAgent { return &MockCompanyAgent{} }

func (a *MockCompanyAgent) Name() string { return "company_agent" }

func (a *MockCompanyAgent) Research(ctx context.Context, company string) (models.CompanyOverview, error) {
	return models.CompanyOverview{
		Summary:     fmt.Sprintf("%s is a technology company (mock data — real search/LLM pipeline not yet wired up).", company),
		Mission:     "Mock mission statement.",
		Products:    []string{"Product A", "Product B"},
		Competitors: []string{"Competitor A", "Competitor B"},
		RecentNews:  []string{fmt.Sprintf("%s announced a new initiative (mock).", company)},
	}, nil
}
