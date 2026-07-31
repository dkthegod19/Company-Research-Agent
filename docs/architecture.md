# Architecture

## Overview

```
Frontend (Next.js)
        |
   REST API (Go)
        |
 Research Orchestrator (ResearchService)
        |
  -----------------------------
  |        |         |        |
Company  Culture  Interview  Resume
 Agent    Agent     Agent     Agent
        |
   Vector DB (later)
        |
      LLM (later)
```

## Backend layout

```
backend/
  cmd/server/       entrypoint (main.go)
  internal/
    api/            gin router + HTTP handlers
    agents/         one file per agent, behind an interface (agents/agent.go)
    services/       ResearchService — orchestrates agents, merges results
    storage/        JobStore — in-memory now, swappable for Postgres later
    models/         shared request/response/report structs
    config/         env-based config (.env via godotenv)
```

## Current milestone: 0 + 1

- Repo scaffolded (backend/frontend/crawler/docs/deployment/prompts).
- `POST /research` accepts `{company, role, resume}`, creates a job, and
  runs all four agents **concurrently** via goroutines (see
  `internal/services/research_service.go`). Agents currently return mock
  data — no search/LLM calls yet.
- `GET /research/:id` polls job status and returns the merged report once
  `status == "done"`.
- Config layer reads `OPENAI_API_KEY` / `ANTHROPIC_API_KEY` /
  `TAVILY_API_KEY` / `SERPAPI_API_KEY` / `FIRECRAWL_API_KEY` from `.env` so
  real providers can be wired in without touching agent interfaces.

## Next milestones

1. `SearchProvider` interface (`Search(query) ([]Result, error)`) with a
   Tavily/SerpAPI/Firecrawl implementation — agents call this, never the
   provider APIs directly.
2. Company Agent: real search + LLM synthesis.
3. Resume/JD parsing (PDF upload → LLM → structured JSON).
4. Culture/Interview agents: real search + theme clustering.
5. Redis caching of search results (24h TTL).
6. Next.js frontend: search bar → loading state → report dashboard.
