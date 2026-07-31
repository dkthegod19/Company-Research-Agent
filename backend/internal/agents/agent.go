package agents

import (
	"context"

	"company-researcher/backend/internal/models"
)

// Agent is the common interface every research agent implements. Real
// implementations will call a SearchProvider + LLM; for now they return
// mock data so the orchestration layer can be built and tested first.
type Agent interface {
	Name() string
}

type CompanyAgent interface {
	Agent
	Research(ctx context.Context, company string) (models.CompanyOverview, error)
}

type CultureAgent interface {
	Agent
	Research(ctx context.Context, company string) (models.CultureInsights, error)
}

type InterviewAgent interface {
	Agent
	Research(ctx context.Context, company, role string) (models.InterviewPrep, error)
}

type ResumeAgent interface {
	Agent
	Match(ctx context.Context, resume, company, role string) (models.SkillMatch, error)
}
