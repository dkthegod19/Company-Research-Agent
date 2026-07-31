# Company Researcher AI Agent

Enter a company + role (+ optional resume) and get a research report:
company overview, engineering culture, interview prep, and resume/skill
match — instead of manually digging through Glassdoor, Blind, Reddit,
engineering blogs, and job postings.

See [docs/architecture.md](docs/architecture.md) for the system design and
milestone plan.

## Backend

```bash
cd backend
cp .env .env   # fill in API keys when ready
go run ./cmd/server
```

- `POST /research` — `{"company": "Google", "role": "Backend Engineer", "resume": ""}` → `{"status": "running", "jobId": "..."}`
- `GET /research/:id` — poll for status and the merged report
- `GET /healthz` — health check

Agents currently return mock data (no search/LLM wiring yet) so the
orchestration layer (concurrent agent execution, job store, API) can be
tested end-to-end first.
