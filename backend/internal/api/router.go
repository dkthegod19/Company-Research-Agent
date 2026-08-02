package api

import (
	"encoding/json"
	"net/http"

	"company-researcher/backend/internal/agents"
	"company-researcher/backend/internal/api/handlers"
	"company-researcher/backend/internal/services"
)

func NewRouter(researchService *services.ResearchService, resumeParser agents.ResumeParserAgent) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	researchHandler := handlers.NewResearchHandler(researchService)
	mux.HandleFunc("POST /research", researchHandler.PostResearch)
	mux.HandleFunc("GET /research/{id}", researchHandler.GetResearch)

	resumeHandler := handlers.NewResumeHandler(resumeParser)
	mux.HandleFunc("POST /resume", resumeHandler.PostResume)

	return withCORS(mux)
}
