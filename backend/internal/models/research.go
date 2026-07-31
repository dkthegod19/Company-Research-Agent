package models

import "time"

type JobStatus string

const (
	StatusRunning JobStatus = "running"
	StatusDone    JobStatus = "done"
	StatusFailed  JobStatus = "failed"
)

// ResearchRequest is the payload for POST /research.
type ResearchRequest struct {
	Company string `json:"company"`
	Role    string `json:"role"`
	Resume  string `json:"resume"`
}

// ResearchJob tracks the async state of a research request.
type ResearchJob struct {
	ID        string          `json:"jobId"`
	Status    JobStatus       `json:"status"`
	Request   ResearchRequest `json:"request"`
	Report    *ResearchReport `json:"report,omitempty"`
	Error     string          `json:"error,omitempty"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

// ResearchReport is the merged output of all agents.
type ResearchReport struct {
	Company    CompanyOverview `json:"company"`
	Culture    CultureInsights `json:"culture"`
	Interview  InterviewPrep   `json:"interview"`
	SkillMatch *SkillMatch     `json:"skillMatch,omitempty"`
}

type CompanyOverview struct {
	Summary     string   `json:"summary"`
	Mission     string   `json:"mission"`
	Products    []string `json:"products"`
	Competitors []string `json:"competitors"`
	RecentNews  []string `json:"recentNews"`
}

type CultureInsights struct {
	Pros                []string `json:"pros"`
	Cons                []string `json:"cons"`
	WorkLifeBalance     string   `json:"workLifeBalance"`
	InterviewDifficulty string   `json:"interviewDifficulty"`
}

type InterviewRound struct {
	Name   string   `json:"name"`
	Topics []string `json:"topics"`
}

type InterviewPrep struct {
	Rounds          []InterviewRound `json:"rounds"`
	CommonQuestions []string         `json:"commonQuestions"`
}

type SkillMatch struct {
	MatchPercent  int      `json:"matchPercent"`
	Strengths     []string `json:"strengths"`
	Weaknesses    []string `json:"weaknesses"`
	MissingSkills []string `json:"missingSkills"`
}
