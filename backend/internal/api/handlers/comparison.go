package handlers

import (
	"encoding/json"
	"net/http"

	"company-researcher/backend/internal/models"
	"company-researcher/backend/internal/services"
)

type ComparisonHandler struct {
	service *services.ComparisonService
}

func NewComparisonHandler(service *services.ComparisonService) *ComparisonHandler {
	return &ComparisonHandler{service: service}
}

// PostComparison handles POST /compare: validates input, kicks off the
// comparison job asynchronously, and returns its id immediately.
func (h *ComparisonHandler) PostComparison(w http.ResponseWriter, r *http.Request) {
	var req models.ComparisonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return
	}
	if len(req.Companies) < 2 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "at least 2 companies are required to compare"})
		return
	}
	if req.Role == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "role is required"})
		return
	}

	job := h.service.Submit(req)
	writeJSON(w, http.StatusAccepted, map[string]string{
		"status":       string(job.Status),
		"comparisonId": job.ID,
	})
}

// GetComparison handles GET /compare/{id}: returns job status, and the
// merged comparison report once complete.
func (h *ComparisonHandler) GetComparison(w http.ResponseWriter, r *http.Request) {
	job, err := h.service.Get(r.PathValue("id"))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, job)
}
