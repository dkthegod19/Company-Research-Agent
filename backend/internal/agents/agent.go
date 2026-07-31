package agents

import (
	"context"

	"company-researcher/backend/internal/models"
	"company-researcher/backend/pkg/searchprovider"
)

// Agent is the common interface every research agent implements. Real
// implementations call a SearchProvider + LLM; agents not yet upgraded
// still return mock data so the rest of the pipeline can be exercised.
type Agent interface {
	Name() string
}

// Searcher is the minimal interface a real agent needs for web search.
// *services.SearchService satisfies this structurally — agents never
// import the services package (would create an import cycle, since
// services already imports agents), they just declare what they need.
type Searcher interface {
	Search(ctx context.Context, query string) ([]searchprovider.Result, error)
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
