package agents

import (
	"context"

	"company-researcher/backend/internal/models"
)

// MockInterviewAgent returns static data until real interview-experience
// search + summarization is implemented.
type MockInterviewAgent struct{}

func NewMockInterviewAgent() *MockInterviewAgent { return &MockInterviewAgent{} }

func (a *MockInterviewAgent) Name() string { return "interview_agent" }

func (a *MockInterviewAgent) Research(ctx context.Context, company, role string) (models.InterviewPrep, error) {
	return models.InterviewPrep{
		Rounds: []models.InterviewRound{
			{Name: "Round 1: DSA", Topics: []string{"Arrays", "Graphs"}},
			{Name: "Round 2: Backend", Topics: []string{"Concurrency", "APIs"}},
			{Name: "Round 3: System Design", Topics: []string{"Caching", "Scaling"}},
			{Name: "Round 4: Behavioral", Topics: []string{"Leadership", "Conflict resolution"}},
		},
		CommonQuestions: []string{
			"Tell me about a time you disagreed with a teammate (mock).",
			"Design a rate limiter (mock).",
		},
	}, nil
}
