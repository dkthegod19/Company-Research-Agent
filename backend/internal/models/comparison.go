package models

import "time"

// ComparisonRequest is the payload for POST /compare.
type ComparisonRequest struct {
	Companies []string `json:"companies"`
	Role      string   `json:"role"`
}

// CompanyEntry is one company's slice of a comparison report — the same
// data /research produces, minus resume-specific fields which don't apply
// when comparing companies rather than matching a candidate to one.
type CompanyEntry struct {
	Company   string          `json:"company"`
	Overview  CompanyOverview `json:"overview"`
	Culture   CultureInsights `json:"culture"`
	Interview InterviewPrep   `json:"interview"`
}

// ComparisonSummary is the LLM-synthesized comparison across all entries.
type ComparisonSummary struct {
	CultureComparison   string   `json:"cultureComparison"`
	InterviewComparison string   `json:"interviewComparison"`
	KeyDifferentiators  []string `json:"keyDifferentiators"`
	Recommendation      string   `json:"recommendation"`
}

type ComparisonReport struct {
	Companies []CompanyEntry    `json:"companies"`
	Summary   ComparisonSummary `json:"summary"`
}

// ComparisonJob tracks the async state of a comparison request.
type ComparisonJob struct {
	ID        string            `json:"comparisonId"`
	Status    JobStatus         `json:"status"`
	Request   ComparisonRequest `json:"request"`
	Report    *ComparisonReport `json:"report,omitempty"`
	Error     string            `json:"error,omitempty"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}
