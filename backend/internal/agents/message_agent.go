package agents

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"company-researcher/backend/internal/models"
	"company-researcher/backend/utils/llm"
)

//go:embed prompts/message_agent.txt
var messageAgentSystemPrompt string

// RealMessageAgent asks an LLM to draft outreach messages personalized
// with the candidate's resume and any extra context.
type RealMessageAgent struct {
	llm llm.Client
}

func NewRealMessageAgent(llmClient llm.Client) *RealMessageAgent {
	return &RealMessageAgent{llm: llmClient}
}

func (a *RealMessageAgent) Name() string { return "message_agent" }

func (a *RealMessageAgent) Generate(ctx context.Context, req models.MessageRequest) (models.MessageSet, error) {
	userPrompt := fmt.Sprintf(
		"Company: %s\nRole: %s\n\nResume:\n%s\n\nExtra context:\n%s",
		req.Company, req.Role, req.Resume, req.Context,
	)

	raw, err := a.llm.Complete(ctx, messageAgentSystemPrompt, userPrompt)
	if err != nil {
		return models.MessageSet{}, fmt.Errorf("llm generation: %w", err)
	}

	var messages models.MessageSet
	if err := json.Unmarshal([]byte(llm.StripCodeFences(raw)), &messages); err != nil {
		return models.MessageSet{}, fmt.Errorf("parsing llm response: %w", err)
	}
	return messages, nil
}

// MockMessageAgent is used when no LLM is configured.
type MockMessageAgent struct{}

func NewMockMessageAgent() *MockMessageAgent { return &MockMessageAgent{} }

func (a *MockMessageAgent) Name() string { return "message_agent" }

func (a *MockMessageAgent) Generate(ctx context.Context, req models.MessageRequest) (models.MessageSet, error) {
	return models.MessageSet{
		ColdEmail:       fmt.Sprintf("Dear Hiring Team at %s (mock),\n\nI'm excited about the %s role...", req.Company, req.Role),
		LinkedInMessage: fmt.Sprintf("Hi! I'd love to connect about the %s role at %s (mock).", req.Role, req.Company),
		ReferralRequest: "Would you be open to referring me for this role? (mock)",
		FollowUp:        "Just following up on my application (mock).",
		ThankYouNote:    "Thank you for taking the time to speak with me (mock).",
	}, nil
}
