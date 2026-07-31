package services

import (
	"context"
	"log"
	"sync"

	"company-researcher/backend/internal/agents"
	"company-researcher/backend/internal/models"
	"company-researcher/backend/internal/storage"
)

// ResearchService orchestrates the individual agents and merges their
// output into a single report. Agents run concurrently since they're
// independent of each other.
type ResearchService struct {
	store     *storage.JobStore
	company   agents.CompanyAgent
	culture   agents.CultureAgent
	interview agents.InterviewAgent
	resume    agents.ResumeAgent
}

func NewResearchService(store *storage.JobStore, company agents.CompanyAgent) *ResearchService {
	return &ResearchService{
		store:     store,
		company:   company,
		culture:   agents.NewMockCultureAgent(),
		interview: agents.NewMockInterviewAgent(),
		resume:    agents.NewMockResumeAgent(),
	}
}

// Submit creates a job and kicks off research asynchronously, returning
// immediately with the job's id.
func (s *ResearchService) Submit(req models.ResearchRequest) *models.ResearchJob {
	job := s.store.Create(req)
	go s.run(job.ID, req)
	return job
}

func (s *ResearchService) run(jobID string, req models.ResearchRequest) {
	ctx := context.Background()

	var (
		wg         sync.WaitGroup
		company    models.CompanyOverview
		culture    models.CultureInsights
		interview  models.InterviewPrep
		skillMatch models.SkillMatch
	)

	wg.Add(4)
	go func() {
		defer wg.Done()
		var err error
		if company, err = s.company.Research(ctx, req.Company); err != nil {
			log.Printf("job %s: company agent failed: %v", jobID, err)
		}
	}()
	go func() { defer wg.Done(); culture, _ = s.culture.Research(ctx, req.Company) }()
	go func() { defer wg.Done(); interview, _ = s.interview.Research(ctx, req.Company, req.Role) }()
	go func() { defer wg.Done(); skillMatch, _ = s.resume.Match(ctx, req.Resume, req.Company, req.Role) }()
	wg.Wait()

	report := &models.ResearchReport{
		Company:   company,
		Culture:   culture,
		Interview: interview,
	}
	if req.Resume != "" {
		report.SkillMatch = &skillMatch
	}

	s.store.Complete(jobID, report)
}

func (s *ResearchService) Get(jobID string) (*models.ResearchJob, error) {
	return s.store.Get(jobID)
}
