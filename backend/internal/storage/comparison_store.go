package storage

import (
	"fmt"
	"sync"
	"time"

	"company-researcher/backend/internal/models"

	"github.com/google/uuid"
)

// ComparisonStore is an in-memory store for comparison jobs, mirroring
// JobStore. Kept separate rather than genericized over JobStore since the
// two hold different request/report shapes tied to different public API
// contracts — not worth the risk of reshaping the already-verified
// ResearchJob/JobStore for a small amount of shared boilerplate.
type ComparisonStore struct {
	mu   sync.RWMutex
	jobs map[string]*models.ComparisonJob
}

func NewComparisonStore() *ComparisonStore {
	return &ComparisonStore{jobs: make(map[string]*models.ComparisonJob)}
}

func (s *ComparisonStore) Create(req models.ComparisonRequest) *models.ComparisonJob {
	job := &models.ComparisonJob{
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

func (s *ComparisonStore) Get(id string) (*models.ComparisonJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	job, ok := s.jobs[id]
	if !ok {
		return nil, fmt.Errorf("comparison %s not found", id)
	}
	return job, nil
}

func (s *ComparisonStore) Complete(id string, report *models.ComparisonReport) {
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

func (s *ComparisonStore) Fail(id string, err error) {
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
