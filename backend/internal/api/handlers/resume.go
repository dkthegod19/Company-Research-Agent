package handlers

import (
	"net/http"
	"strings"

	"company-researcher/backend/internal/agents"
	"company-researcher/backend/utils/pdftext"
)

const maxResumeUploadSize = 10 << 20 // 10MB

type ResumeHandler struct {
	parser agents.ResumeParserAgent
}

func NewResumeHandler(parser agents.ResumeParserAgent) *ResumeHandler {
	return &ResumeHandler{parser: parser}
}

// PostResume handles POST /resume: accepts a multipart PDF upload under
// the "resume" field, extracts its text, and returns the LLM-parsed
// structured resume.
func (h *ResumeHandler) PostResume(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxResumeUploadSize)
	if err := r.ParseMultipartForm(maxResumeUploadSize); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file too large or invalid multipart form"})
		return
	}

	file, header, err := r.FormFile("resume")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing \"resume\" file field"})
		return
	}
	defer file.Close()

	if !strings.HasSuffix(strings.ToLower(header.Filename), ".pdf") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "only PDF files are supported"})
		return
	}

	text, err := pdftext.Extract(file, header.Size)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not extract text from PDF: " + err.Error()})
		return
	}
	if strings.TrimSpace(text) == "" {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": "no text found in PDF (is it a scanned image?)"})
		return
	}

	parsed, err := h.parser.Parse(r.Context(), text)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "resume parsing failed: " + err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"resumeText":   text,
		"parsedResume": parsed,
	})
}
