package api

import (
	"encoding/json"
	"net/http"

	"company-researcher/backend/internal/agents"
	"company-researcher/backend/internal/api/handlers"
	"company-researcher/backend/internal/services"
)

func NewRouter(researchService *services.ResearchService, comparisonService *services.ComparisonService, resumeParser agents.ResumeParserAgent, messageAgent agents.MessageAgent) http.Handler {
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

	messageHandler := handlers.NewMessageHandler(messageAgent)
	mux.HandleFunc("POST /messages", messageHandler.PostMessages)

	comparisonHandler := handlers.NewComparisonHandler(comparisonService)
	mux.HandleFunc("POST /compare", comparisonHandler.PostComparison)
	mux.HandleFunc("GET /compare/{id}", comparisonHandler.GetComparison)

	return withCORS(mux)
}
