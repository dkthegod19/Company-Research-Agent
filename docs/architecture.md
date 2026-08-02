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

## Current milestone: 0 + 1 + 2 + 3 + 4 + 5 + 6 + 7 + 8 + 10 + 12

Note: `backend/pkg/` was renamed to `backend/utils/` (searchprovider, llm,
pdftext) — all import paths updated accordingly.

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

- `utils/searchprovider`: `Provider` interface (`Search(ctx, query) ([]Result, error)`)
  with a `FirecrawlProvider` implementation (`/v1/search`) and a `NoopProvider`
  fallback when no key is set. `internal/services/SearchService` wraps the
  provider — agents will call `SearchService`, never a provider directly, so
  swapping Firecrawl for Tavily/SerpAPI/Exa later means adding one file, not
  touching agents. `ResearchService` now holds a `*SearchService` reference,
  unused until Milestone 3 switches the Company Agent off mock data.
  Verified against the real Firecrawl API (returned 5 live results for
  "Google engineering culture").

- `utils/llm`: `Client` interface (`Complete(ctx, systemPrompt, userPrompt) (string, error)`).
  `NewOpenAIClient` and `NewOpenRouterClient` share one `chatCompletionsClient`
  (OpenRouter speaks the same chat-completions schema as OpenAI, just a
  different base URL and provider-prefixed model names, e.g.
  `openai/gpt-4o-mini` or `anthropic/claude-3.5-sonnet`), plus a `NoopClient`
  fallback. `main.go` prefers `OPENROUTER_API_KEY` over `OPENAI_API_KEY` if
  both are set.
- `internal/agents/company_real.go`: `RealCompanyAgent` runs 4 search
  queries (overview/mission/products, engineering blog, recent news,
  competitors) through a `Searcher` (structurally satisfied by
  `*services.SearchService` — no import cycle, since `agents` never
  imports `services`), concatenates the snippets, and asks the LLM to
  synthesize them into `CompanyOverview` JSON using the prompt embedded
  from `internal/agents/prompts/company_agent.txt`.
- `cmd/server/main.go` only wires the real agent in when both
  `FIRECRAWL_API_KEY` and `OPENAI_API_KEY` are set; otherwise it falls back
  to `MockCompanyAgent` so the app runs without keys.
- `ResearchService` now logs (not swallows) company-agent errors and
  degrades gracefully — the job still completes with the other three
  (mock) sections filled in even if the company section comes back empty.
- Verified live end-to-end against Stripe: search queries ran for real
  against Firecrawl; the LLM call surfaced a real `429 quota exceeded`
  from the configured OpenAI key (account/billing issue, not a code bug)
  and the job still completed instead of crashing, proving the
  error-handling path works.

- `utils/pdftext`: `Extract(io.ReaderAt, size)` wraps `github.com/ledongthuc/pdf`
  (pure Go, no heavy transitive deps) to pull plain text out of an uploaded
  PDF.
- `POST /resume` (multipart, field `resume`, PDF only, 10MB max): extracts
  text, runs it through `RealResumeParser`/`MockResumeParser`
  (`agents/resume_parser.go`), and returns `{resumeText, parsedResume}`
  synchronously (no job polling — it's a quick single LLM call).
- `POST /research` gained `jobDescription` (pasted text, mirrors `resume`).
  Both `resume` and `jobDescription`, when present, are parsed concurrently
  alongside the other agents via `ResumeParserAgent`/`JDParserAgent` and
  land in the report as `parsedResume` / `jobDescription`
  (`internal/agents/jd_parser.go`, `resume_parser.go`). Both fall back to
  mock output when no LLM key is configured.
- Verified live: a real PDF (generated via `cupsfilter` from plain text)
  uploaded to `/resume` extracted correctly and parsed into structured
  skills/experience/projects/achievements. A JD passed to `/research`
  parsed into required/preferred skills, responsibilities, and nice-to-have.
  Also confirms the OpenRouter switch works — Stripe's `CompanyOverview`
  came back fully synthesized this time (the 429 from Milestone 3 is gone).

- `internal/agents/resume_match_real.go`: `RealResumeAgent` replaces
  `MockResumeAgent`'s `Match` when an LLM is configured. Compares raw
  resume text against raw JD text (falls back to inferring typical
  expectations from role/company if no JD was given) and returns
  `matchPercent`, `strengths`, `weaknesses`, `missingSkills`, plus a new
  `projectsToMention` field (added to `models.SkillMatch`) highlighting
  resume projects worth bringing up in the interview.
- `ResumeAgent.Match` signature grew a `jdText` parameter; `ResearchService`
  now passes `req.JobDescription` through and logs (rather than swallows)
  match failures.
- Verified live: resume + JD together against Stripe/Backend Engineer
  returned a 90% match, correctly flagged Kafka and financial-systems
  experience as missing, and surfaced the rate-limiter project as worth
  mentioning.

- `internal/agents/interview_real.go`: `RealInterviewAgent` replaces
  `MockInterviewAgent` when both Firecrawl and an LLM are configured. Runs
  4 search queries (interview process/rounds, interview questions, system
  design interview, interview experience on Glassdoor/Blind/LeetCode) and
  synthesizes into `InterviewPrep` (rounds + up to 10 real reported
  questions) via the prompt in `prompts/interview_agent.txt`.
- Verified live against Stripe/Backend Engineer: got back a real 3-round
  structure (phone screen → technical screen → onsite) and 10 real
  reported questions (ledger design, rate limiter, distributed LRU cache,
  etc.) pulled from actual search results, not invented.

- `internal/agents/culture_real.go`: `RealCultureAgent` replaces
  `MockCultureAgent`. Runs 4 search queries (Reddit, Glassdoor, Blind,
  work-life balance) and — per the original brief's "cluster recurring
  themes instead of listing opinions" — the prompt
  (`prompts/culture_agent.txt`) explicitly instructs the LLM to only keep
  a theme if it recurs across multiple snippets, not list every one-off
  comment.
- Verified live against Airbnb: got back correctly clustered pros/cons
  (pay/benefits/mentorship vs. pressure/disorganization/ethics), a
  work-life balance summary, and interview difficulty — not a raw dump of
  search snippets.
- **Known limitation surfaced by this milestone:** with company + culture
  + interview all real now, one `/research` call fires ~12 search queries
  in a tight burst. Firecrawl's free tier caps at ~11-12 req/min, so one of
  the three agents reliably 429s per request (logged, degrades gracefully
  — never crashes the job, just leaves that section empty). This is an
  argument for prioritizing Redis caching (Milestone 12) or adding
  request throttling/backoff in `SearchService` sooner rather than later.

- `utils/cache`: `Cache` interface (`Get`/`Set` with TTL). `RedisCache`
  (go-redis) is tried first with a 2s ping at startup; on failure it falls
  back to `InMemoryCache` (mutex-guarded map) so caching degrades
  gracefully rather than crashing the app when Redis isn't available.
  `REDIS_ADDR` (default `localhost:6379`) / `REDIS_DB` (default `1`, kept
  off DB 0 to avoid colliding with unrelated Redis instances on the same
  host during local dev).
- `SearchService` now wraps every call in a 24h cache keyed
  `search:<query>` (JSON-encoded results). Failed searches are never
  cached — only successful ones — so a rate-limited query gets retried
  next time rather than permanently caching an error.
- Verified live: two identical `/research` calls for "Notion" — the first
  hit 2 real Firecrawl rate limits (logged, degraded gracefully, as
  before); the second had **zero** new Firecrawl calls (confirmed via
  server log and `redis-cli dbsize` showing all 12 queries cached) and
  came back fully populated, including the 2 queries that failed on the
  first pass (they succeeded and got cached once the rate-limit window
  had passed). This directly fixes the Milestone 8 rate-limit finding.

- `frontend/`: Next.js 16 (App Router, Turbopack) + TypeScript + Tailwind,
  scaffolded via `create-next-app`. Node.js was installed via Homebrew for
  this (wasn't present on the machine). One client component
  (`src/components/ResearchApp.tsx`) holds the form (company, role,
  resume paste-or-PDF-upload, optional JD paste), submits to
  `POST /research` (uploading to `POST /resume` first if a PDF was
  chosen), and polls `GET /research/:id` every 2s until done/failed.
  `src/components/ReportDashboard.tsx` renders the merged report as cards
  (company, culture, interview, skill match, parsed resume, JD
  breakdown — each only shown if present). `src/lib/api.ts` /
  `src/lib/types.ts` mirror the Go models exactly.
- Backend gained CORS (`internal/api/cors.go`, wide open — fine for local
  dev, tighten before any real deployment) so the browser can call it
  directly from `localhost:3000`.
- Verified live in-browser: submitted Notion/Backend Engineer, watched the
  loading state, got back a fully rendered report (company overview,
  culture pros/cons, 5-round interview structure with real questions) —
  all from cache, confirming the whole stack end-to-end. `tsc --noEmit`,
  `next build`, and `eslint` all clean. PDF upload wasn't re-tested
  through the browser (the browser tool has no file-upload action) but
  the frontend calls the same `POST /resume` endpoint already verified
  live in Milestone 4.

## Next milestones

All 12 original milestones are now done in some form (agents 1/2/6/9/11
real, 3/4/5/7/8/10/12 real, resume/JD parsing real). Everything left is
"Advanced Features" / V2 territory: PDF/Markdown report export, chat with
the research (RAG), salary agent, mock interview agent, recruiter message
generator, daily re-fetch scheduling, competitor comparison mode.
