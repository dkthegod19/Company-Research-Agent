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
	store        *storage.JobStore
	company      agents.CompanyAgent
	culture      agents.CultureAgent
	interview    agents.InterviewAgent
	resume       agents.ResumeAgent
	resumeParser agents.ResumeParserAgent
	jdParser     agents.JDParserAgent
}

func NewResearchService(store *storage.JobStore, company agents.CompanyAgent, culture agents.CultureAgent, interview agents.InterviewAgent, resume agents.ResumeAgent, resumeParser agents.ResumeParserAgent, jdParser agents.JDParserAgent) *ResearchService {
	return &ResearchService{
		store:        store,
		company:      company,
		culture:      culture,
		interview:    interview,
		resume:       resume,
		resumeParser: resumeParser,
		jdParser:     jdParser,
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
		wg             sync.WaitGroup
		company        models.CompanyOverview
		culture        models.CultureInsights
		interview      models.InterviewPrep
		skillMatch     models.SkillMatch
		parsedResume   models.ParsedResume
		jobDescription models.JobDescription
	)

	wg.Add(4)
	go func() {
		defer wg.Done()
		var err error
		if company, err = s.company.Research(ctx, req.Company); err != nil {
			log.Printf("job %s: company agent failed: %v", jobID, err)
		}
	}()
	go func() {
		defer wg.Done()
		var err error
		if culture, err = s.culture.Research(ctx, req.Company); err != nil {
			log.Printf("job %s: culture agent failed: %v", jobID, err)
		}
	}()
	go func() {
		defer wg.Done()
		var err error
		if interview, err = s.interview.Research(ctx, req.Company, req.Role); err != nil {
			log.Printf("job %s: interview agent failed: %v", jobID, err)
		}
	}()
	go func() {
		defer wg.Done()
		var err error
		if skillMatch, err = s.resume.Match(ctx, req.Resume, req.JobDescription, req.Company, req.Role); err != nil {
			log.Printf("job %s: resume match agent failed: %v", jobID, err)
		}
	}()

	if req.Resume != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var err error
			if parsedResume, err = s.resumeParser.Parse(ctx, req.Resume); err != nil {
				log.Printf("job %s: resume parser failed: %v", jobID, err)
			}
		}()
	}
	if req.JobDescription != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var err error
			if jobDescription, err = s.jdParser.Parse(ctx, req.JobDescription); err != nil {
				log.Printf("job %s: jd parser failed: %v", jobID, err)
			}
		}()
	}
	wg.Wait()

	report := &models.ResearchReport{
		Company:   company,
		Culture:   culture,
		Interview: interview,
	}
	if req.Resume != "" {
		report.SkillMatch = &skillMatch
		report.ParsedResume = &parsedResume
	}
	if req.JobDescription != "" {
		report.JobDescription = &jobDescription
	}

	s.store.Complete(jobID, report)
}

func (s *ResearchService) Get(jobID string) (*models.ResearchJob, error) {
	return s.store.Get(jobID)
}
