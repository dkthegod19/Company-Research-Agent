package storage

import (
	"fmt"
	"sync"
	"time"

	"company-researcher/backend/internal/models"

	"github.com/google/uuid"
)

// JobStore is an in-memory job store. Swap for a Postgres-backed
// implementation later without touching callers.
type JobStore struct {
	mu   sync.RWMutex
	jobs map[string]*models.ResearchJob
}

func NewJobStore() *JobStore {
	return &JobStore{jobs: make(map[string]*models.ResearchJob)}
}

func (s *JobStore) Create(req models.ResearchRequest) *models.ResearchJob {
	job := &models.ResearchJob{
		ID:        uuid.NewString(),
		Status:    models.StatusRunning,
		Request:   req,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	s.mu.Lock()
	s.jobs[job.ID] = job
	s.mu.Unlock()
	return job
}

func (s *JobStore) Get(id string) (*models.ResearchJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[id]
	if !ok {
		return nil, fmt.Errorf("job %s not found", id)
	}
	return job, nil
}

func (s *JobStore) Complete(id string, report *models.ResearchReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.jobs[id]
	if !ok {
		return
	}
	job.Status = models.StatusDone
	job.Report = report
	job.UpdatedAt = time.Now()
}

func (s *JobStore) Fail(id string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	job, ok := s.jobs[id]
	if !ok {
		return
	}
	job.Status = models.StatusFailed
	job.Error = err.Error()
	job.UpdatedAt = time.Now()
}
