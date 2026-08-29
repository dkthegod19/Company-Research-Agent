package agents

import (
	"context"

	"company-researcher/backend/internal/models"
	"company-researcher/backend/utils/searchprovider"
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
	Match(ctx context.Context, resumeText, jdText, company, role string) (models.SkillMatch, error)
}

// ResumeParserAgent normalizes raw resume text (from a pasted string or a
// PDF upload extracted via pkg/pdftext) into structured JSON.
type ResumeParserAgent interface {
	Agent
	Parse(ctx context.Context, resumeText string) (models.ParsedResume, error)
}

// JDParserAgent normalizes a raw job description into structured JSON.
type JDParserAgent interface {
	Agent
	Parse(ctx context.Context, jdText string) (models.JobDescription, error)
}

// MessageAgent generates outreach messages (cold email, LinkedIn message,
// referral request, follow-up, thank-you note) for a role.
type MessageAgent interface {
	Agent
	Generate(ctx context.Context, req models.MessageRequest) (models.MessageSet, error)
}

// MessageAgent generates outreach messages (cold email, LinkedIn message,
// referral request, follow-up, thank-you note) for a role.
type MessageAgent interface {
	Agent
	Generate(ctx context.Context, req models.MessageRequest) (models.MessageSet, error)
}
