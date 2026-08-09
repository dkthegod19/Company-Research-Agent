package services

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"company-researcher/backend/internal/agents"
	"company-researcher/backend/internal/models"
	"company-researcher/backend/internal/storage"
	"company-researcher/backend/utils/llm"
	"company-researcher/backend/utils/planner"
)

//go:embed prompts/comparison_agent.txt
var comparisonSystemPrompt string

// ComparisonService researches multiple companies concurrently (via
// planner, same as ResearchService) and asks an LLM to synthesize a
// comparative summary across them.
type ComparisonService struct {
	store     *storage.ComparisonStore
	company   agents.CompanyAgent
	culture   agents.CultureAgent
	interview agents.InterviewAgent
	llm       llm.Client
}

func NewComparisonService(store *storage.ComparisonStore, company agents.CompanyAgent, culture agents.CultureAgent, interview agents.InterviewAgent, llmClient llm.Client) *ComparisonService {
	return &ComparisonService{store: store, company: company, culture: culture, interview: interview, llm: llmClient}
}

func (s *ComparisonService) Submit(req models.ComparisonRequest) *models.ComparisonJob {
	job := s.store.Create(req)
	go s.run(job.ID, req)
	return job
}

func (s *ComparisonService) run(jobID string, req models.ComparisonRequest) {
	ctx := context.Background()

	entries := make([]models.CompanyEntry, len(req.Companies))
	p := planner.New()
	var summaryDeps []string

	for i, company := range req.Companies {
		i, company := i, company
		entries[i].Company = company

		companyTask := fmt.Sprintf("company_%d", i)
		cultureTask := fmt.Sprintf("culture_%d", i)
		interviewTask := fmt.Sprintf("interview_%d", i)

		p.Add(companyTask, nil, func(ctx context.Context) error {
			overview, err := s.company.Research(ctx, company)
			entries[i].Overview = overview
			return err
		})
		p.Add(cultureTask, nil, func(ctx context.Context) error {
			culture, err := s.culture.Research(ctx, company)
			entries[i].Culture = culture
			return err
		})
		p.Add(interviewTask, nil, func(ctx context.Context) error {
			interview, err := s.interview.Research(ctx, company, req.Role)
			entries[i].Interview = interview
			return err
		})

		summaryDeps = append(summaryDeps, companyTask, cultureTask, interviewTask)
	}

	var summary models.ComparisonSummary
	p.Add("summary", summaryDeps, func(ctx context.Context) error {
		var err error
		summary, err = s.synthesize(ctx, req.Role, entries)
		return err
	})

	if err := p.Run(ctx); err != nil {
		log.Printf("comparison %s: %v", jobID, err)
	}

	s.store.Complete(jobID, &models.ComparisonReport{Companies: entries, Summary: summary})
}

func (s *ComparisonService) synthesize(ctx context.Context, role string, entries []models.CompanyEntry) (models.ComparisonSummary, error) {
	var condensed strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&condensed, "## %s\n", e.Company)
		fmt.Fprintf(&condensed, "Overview: %s\n", e.Overview.Summary)
		fmt.Fprintf(&condensed, "Culture pros: %s\n", strings.Join(e.Culture.Pros, "; "))
		fmt.Fprintf(&condensed, "Culture cons: %s\n", strings.Join(e.Culture.Cons, "; "))
		fmt.Fprintf(&condensed, "Interview difficulty: %s\n\n", e.Culture.InterviewDifficulty)
	}

	userPrompt := fmt.Sprintf("Role: %s\n\n%s", role, condensed.String())
	raw, err := s.llm.Complete(ctx, comparisonSystemPrompt, userPrompt)
	if err != nil {
		return models.ComparisonSummary{}, fmt.Errorf("llm synthesis: %w", err)
	}

	var summary models.ComparisonSummary
	if err := json.Unmarshal([]byte(llm.StripCodeFences(raw)), &summary); err != nil {
		return models.ComparisonSummary{}, fmt.Errorf("parsing llm response: %w", err)
	}
	return summary, nil
}

func (s *ComparisonService) Get(id string) (*models.ComparisonJob, error) {
	return s.store.Get(id)
}
