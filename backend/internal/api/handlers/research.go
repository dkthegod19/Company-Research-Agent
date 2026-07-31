package handlers

import (
	"encoding/json"
	"net/http"

	"company-researcher/backend/internal/models"
	"company-researcher/backend/internal/services"
)

type ResearchHandler struct {
	service *services.ResearchService
}

func NewResearchHandler(service *services.ResearchService) *ResearchHandler {
	return &ResearchHandler{service: service}
}

// PostResearch handles POST /research: validates input, kicks off the
// research job asynchronously, and returns its id immediately.
func (h *ResearchHandler) PostResearch(w http.ResponseWriter, r *http.Request) {
	var req models.ResearchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if req.Company == "" || req.Role == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "company and role are required"})
		return
	}

	job := h.service.Submit(req)
	writeJSON(w, http.StatusAccepted, map[string]string{
		"status": string(job.Status),
		"jobId":  job.ID,
	})
}

// GetResearch handles GET /research/{id}: returns job status, and the
// merged report once complete.
func (h *ResearchHandler) GetResearch(w http.ResponseWriter, r *http.Request) {
	job, err := h.service.Get(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, job)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
