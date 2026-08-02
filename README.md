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

Set `FIRECRAWL_API_KEY` and `OPENROUTER_API_KEY` (or `OPENAI_API_KEY`) in
`.env` for real search + LLM synthesis; without them, agents fall back to
mock data. Redis is optional (`REDIS_ADDR`, defaults to `localhost:6379`)
— search results are cached for 24h if reachable, otherwise caching falls
back to in-memory.

- `POST /research` — `{"company": "Google", "role": "Backend Engineer", "resume": "...", "jobDescription": "..."}` → `{"status": "running", "jobId": "..."}`
- `GET /research/:id` — poll for status and the merged report (company overview, culture, interview prep, skill match, parsed resume/JD)
- `POST /resume` — multipart PDF upload (field `resume`) → `{"resumeText": "...", "parsedResume": {...}}`
- `GET /healthz` — health check

See [docs/architecture.md](docs/architecture.md) for what's real vs. mock
per agent, and the remaining milestones.

## Frontend

```bash
cd frontend
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000). Set
`NEXT_PUBLIC_API_URL` in `frontend/.env.local` if the backend isn't at
`http://localhost:8080`. Requires the backend running (CORS is already
enabled on it for local dev).
