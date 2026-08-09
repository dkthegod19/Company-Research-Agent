package services

import (
	"context"
	"log"
	"strings"

	"company-researcher/backend/internal/agents"
	"company-researcher/backend/internal/models"
	"company-researcher/backend/internal/storage"
	"company-researcher/backend/utils/planner"
)

// ResearchService orchestrates the individual agents and merges their
// output into a single report. Agents run as a dependency graph (see
// utils/planner) rather than a flat fan-out: independent agents run
// concurrently, and skillMatch waits on resumeParser/jdParser so it can
// use their structured output, not just raw text.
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
		company        models.CompanyOverview
		culture        models.CultureInsights
		interview      models.InterviewPrep
		skillMatch     models.SkillMatch
		parsedResume   models.ParsedResume
		jobDescription models.JobDescription
	)

	p := planner.New()

	p.Add("company", nil, func(ctx context.Context) error {
		var err error
		company, err = s.company.Research(ctx, req.Company)
		return err
	})
	p.Add("culture", nil, func(ctx context.Context) error {
		var err error
		culture, err = s.culture.Research(ctx, req.Company)
		return err
	})
	p.Add("interview", nil, func(ctx context.Context) error {
		var err error
		interview, err = s.interview.Research(ctx, req.Company, req.Role)
		return err
	})

	var skillMatchDeps []string
	if req.Resume != "" {
		p.Add("resumeParser", nil, func(ctx context.Context) error {
			var err error
			parsedResume, err = s.resumeParser.Parse(ctx, req.Resume)
			return err
		})
		skillMatchDeps = append(skillMatchDeps, "resumeParser")
	}
	if req.JobDescription != "" {
		p.Add("jdParser", nil, func(ctx context.Context) error {
			var err error
			jobDescription, err = s.jdParser.Parse(ctx, req.JobDescription)
			return err
		})
		skillMatchDeps = append(skillMatchDeps, "jdParser")
	}

	// skillMatch depends on resumeParser/jdParser (when scheduled) so it
	// can enrich the raw text with their structured output below.
	p.Add("skillMatch", skillMatchDeps, func(ctx context.Context) error {
		resumeInput := req.Resume
		if len(parsedResume.Skills) > 0 {
			resumeInput += "\n\n(Parsed skills: " + strings.Join(parsedResume.Skills, ", ") + ")"
		}
		jdInput := req.JobDescription
		if len(jobDescription.RequiredSkills) > 0 {
			jdInput += "\n\n(Parsed required skills: " + strings.Join(jobDescription.RequiredSkills, ", ") + ")"
		}
		var err error
		skillMatch, err = s.resume.Match(ctx, resumeInput, jdInput, req.Company, req.Role)
		return err
	})

	if err := p.Run(ctx); err != nil {
		log.Printf("job %s: %v", jobID, err)
	}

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
