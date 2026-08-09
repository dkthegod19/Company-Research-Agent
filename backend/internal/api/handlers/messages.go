package handlers

import (
	"encoding/json"
	"net/http"

	"company-researcher/backend/internal/agents"
	"company-researcher/backend/internal/models"
)

type MessageHandler struct {
	agent agents.MessageAgent
}

func NewMessageHandler(agent agents.MessageAgent) *MessageHandler {
	return &MessageHandler{agent: agent}
}

// PostMessages handles POST /messages: generates outreach messages
// synchronously (single LLM call, no job polling needed).
func (h *MessageHandler) PostMessages(w http.ResponseWriter, r *http.Request) {
	var req models.MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if req.Company == "" || req.Role == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "company and role are required"})
		return
	}

	messages, err := h.agent.Generate(r.Context(), req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "message generation failed: " + err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, messages)
}
