# Interview Story Bank — Company Researcher AI Agent

A reference for talking about this project in interviews: the 30-second
pitch, every non-obvious architecture decision with its real alternatives
and trade-offs, and STAR-format stories built from things that actually
went wrong (and got fixed) while building it.

---

## 30-second pitch

"A full-stack AI research platform that automates interview prep — enter
a company and role, get back a synthesized report (company overview,
engineering culture, interview process, resume-to-JD skill match) instead
of manually digging through Glassdoor, Blind, Reddit, and LinkedIn. Go
backend orchestrating 6+ AI agents concurrently through a dependency-aware
task graph, Next.js frontend, Redis caching, pluggable search/LLM
providers. I also added company-comparison mode and an outreach-message
generator as V2 features."

---

## System architecture (as it stands)

```
Frontend (Next.js, client component, polling)
        |
   REST API (Go, stdlib net/http, CORS)
        |
 ResearchService / ComparisonService
        |
   utils/planner (DAG task executor)
        |
 ------------------------------------------------
 |        |         |         |          |       |
Company  Culture  Interview  Resume    JD       Skill
 Agent    Agent     Agent    Parser   Parser    Match
 (search+LLM agents call SearchService, never a provider directly)
        |                                  |
 utils/searchprovider                 utils/llm
 (Firecrawl, Noop fallback)      (OpenRouter/OpenAI, Noop fallback)
        |
 utils/cache (Redis, 24h TTL, in-memory fallback)
```

Two async job patterns:
- `POST /research`, `POST /compare` → `{status, jobId}` immediately, poll
  `GET /research/:id` / `GET /compare/:id` every 2s (multi-agent, 10-20s+).
- `POST /resume`, `POST /messages` → synchronous, single response (one
  LLM call, a few seconds).

---

## Architecture decisions, alternatives, and trade-offs

### 1. Interfaces at every external boundary (`SearchProvider`, `LLM Client`)

**Decision:** every agent depends on a small interface
(`Search(ctx, query) ([]Result, error)`, `Complete(ctx, sys, user) (string, error)`),
never a concrete vendor SDK.

**Why:** proven the first time it mattered — switching the LLM backend
from direct OpenAI to OpenRouter (mid-project, on request) touched exactly
one new file (`utils/llm/openrouter.go`) and one line in `main.go`'s
provider-selection switch. Zero changes to any of the 6 agents.

**Alternative considered:** call `openai-go` / an HTTP client directly
inside each agent. Faster to write once, but every future provider swap
(and there were two — Firecrawl chosen for search, OpenRouter added after
OpenAI) would mean touching N agent files instead of 1.

**Trade-off:** one extra layer of indirection and a bit more boilerplate
per agent constructor. Worth it — this codebase changed providers twice
during development, exactly the case the abstraction is for.

### 2. Breaking the `agents` ↔ `services` import cycle with structural typing

**Problem:** `internal/services` imports `internal/agents` (to hold agent
references inside `ResearchService`). When the Company Agent needed to
call `SearchService.Search()`, that would require `agents` to import
`services` back — an illegal Go import cycle.

**Decision:** declare a minimal `Searcher` interface *inside* the `agents`
package itself (`Search(ctx, query) ([]searchprovider.Result, error)`).
`*services.SearchService` already has exactly that method, so it satisfies
the interface structurally — no import needed in either direction.

**Alternative considered:** move `SearchService` into its own package
(e.g. `internal/searchsvc`) so both `agents` and `services` could import
it. Would have worked, but meant moving a file mid-development for a
problem structural typing solves for free.

**Why this matters as a story:** it's the textbook Go idiom "accept
interfaces, return structs" applied at the package level, not just
function level — define the interface where it's *consumed*, not where
it's implemented.

### 3. Concurrency: flat goroutine fan-out → dependency-aware DAG planner

**V1:** `ResearchService.run()` was a flat `sync.WaitGroup` fan-out — spin
up a goroutine per agent, `wg.Wait()`, merge results. Simple, correct,
fully concurrent. Optional resume/JD-parsing goroutines were added with
ad hoc `if req.Resume != ""` conditionals.

**V2 (after a feature request for "multi-agent planning"):** built
`utils/planner` — a small generic task executor: named tasks + declared
dependencies, each task's goroutine blocks on a `chan struct{}` per
dependency before running, independent tasks run fully concurrently.
Rewrote `ResearchService.run()` on top of it, and used the new dependency
edges for something real: the skill-match agent now depends on
`resumeParser`/`jdParser` and enriches its prompt with their *structured*
output (parsed skills list), not just raw resume/JD text.

**Why not just leave V1 alone:** V1 worked, but "planning" wasn't really
demonstrated by a flat fan-out with no edges — and there was a genuine
quality win available (richer skill-match input) that only made sense
once there was a dependency to hang it on.

**The LangGraph question — a real scoping decision, not a default:**
the feature request explicitly said "multi-agent planning with
LangGraph." LangGraph is Python-only; this backend is Go. I surfaced the
fork to the user directly instead of silently picking one: (a) a Go-native
DAG planner capturing the same nodes/edges/dependency-execution idea, or
(b) a real Python microservice using actual LangGraph, called over HTTP.
They chose (a). This is worth being able to explain clearly: LangGraph's
*value* is declarative, dependency-aware agent orchestration with
concurrent execution where possible — that's a pattern, not something
tied to a specific Python library, and it's fully expressible in ~70 lines
of Go with `chan struct{}` completion signals.

**Testing:** `utils/planner` has unit tests for (1) dependency order is
respected, (2) an unregistered dependency name doesn't deadlock — proven
by asserting `Run()` returns within a timeout on a separate goroutine, and
(3) all tasks still run to completion even if one errors (first error is
collected, not fail-fast), verified with `-race`.

**Alternative considered:** a real job queue (Kafka/RabbitMQ) for agent
orchestration. Rejected — that's solving decoupling-across-services /
horizontal-scaling-of-workers, not needed when one HTTP request's
lifecycle is "run ≤9 tasks, wait ~20s, respond." Would reconsider only if
jobs needed to survive process restarts or run on a separate worker fleet.

### 4. Async job + polling, not WebSockets/SSE

**Decision:** `POST /research` returns `{jobId, status: "running"}`
immediately; frontend polls `GET /research/:id` every 2 seconds.

**Why:** research takes 10-20+ real seconds (multiple concurrent LLM
calls + up to ~24 search queries for a full report) — too long for one
synchronous request safely. Polling needs no persistent connection
management, works through any proxy/load balancer without special
handling, and the UX requirement ("show a loading state, then the full
report") doesn't need incremental/partial updates.

**Alternative considered:** Server-Sent Events streaming each agent's
result as it completes. Would give a nicer "watch it fill in" UX (agents
finish at different times) and is the natural next upgrade — rejected for
V1 as unnecessary complexity for a report that's only useful once
complete anyway (a half-filled report mid-poll isn't actionable).

### 5. In-memory job store — a deliberate, named simplification

**Decision:** `JobStore`/`ComparisonStore` are mutex-guarded
`map[string]*Job`, no persistence.

**Trade-off, accepted explicitly:** state is lost on restart; doesn't
scale past one process. The code comment says so directly ("swap for a
Postgres-backed implementation later without touching callers" — the
interface shape was chosen so that swap doesn't ripple through handlers).

**Real consequence of this trade-off:** when a "daily company monitoring"
feature was requested, I flagged that it needs real persistence (snapshots
that survive restarts, a diff mechanism) — the user chose to skip that
feature rather than build persistence prematurely for a feature that
wasn't going to ship yet. Good example of a trade-off being surfaced
*before* it caused a problem, not discovered after.

### 6. Redis cache, best-effort not hard dependency — fixed a real bug

**Decision:** `utils/cache.Cache` interface; `RedisCache` is pinged with a
2s timeout at startup — if unreachable, silently fall back to
`InMemoryCache` (same interface, mutex-guarded map). The app never fails
to start or fails a request just because Redis is down.

**The bug this fixed (see STAR story below):** Firecrawl's free tier caps
around 11-12 requests/minute. Once 3+ real search-backed agents ran
concurrently (each firing 3-4 queries), one or two would reliably 429 on
a cold cache. A 24h cache keyed by exact query string eliminates repeat
calls entirely.

**Non-obvious but important detail:** only *successful* searches are
cached (`Set` is called after a successful `provider.Search`, never on
error). Caching a 429 would "memoize" a transient failure for 24 hours —
worse than no cache at all.

**Alternative considered:** a token-bucket rate limiter in front of the
search provider instead of/in addition to caching. Caching was chosen
first because it also cuts cost and latency for repeat queries (a company
searched twice in one day shouldn't hit the API twice); a rate
limiter is the natural next addition for *first-time* queries on a burst
of concurrent agents, which caching alone doesn't help with.

### 7. Graceful degradation, never fail-fast, on agent errors

**Decision:** every agent's error is logged (`log.Printf("job %s: X agent
failed: %v", ...)`) and the job still completes with that section left at
its zero value. One agent's failure never takes down the other five.

**Why:** the report is still useful with 4/5 sections filled in; a
candidate prepping for an interview gets partial value instantly rather
than a hard failure. Verified directly: a real Firecrawl 429 during a
live test left the culture section empty while company and interview
still rendered correctly.

### 8. Dropped Gin mid-Milestone-1 for stdlib `net/http`

**What happened:** the original plan specified Gin. `go get
github.com/gin-gonic/gin` pulled in `go-playground/validator`'s optional
MongoDB ObjectID binding support, which pulled in
`go.mongodb.org/mongo-driver/v2` — a large, completely irrelevant
dependency that repeatedly timed out downloading from
`proxy.golang.org`.

**Decision:** switch to Go 1.22+'s enhanced `http.ServeMux`, which
natively supports method+pattern routing (`"POST /research"`,
`"GET /research/{id}"`) — no router dependency needed at all for a
handful of JSON/multipart endpoints.

**Trade-off:** lost Gin's request-binding/validation helpers and
middleware ecosystem; wrote a few lines of manual `json.Decode` +
required-field checks instead. Worth it for zero extra dependencies and
no more flaky installs of a library the project didn't actually need
anything from besides routing.

### 9. PDF parsing: pure-Go extraction, in-process, no OCR

**Decision:** `github.com/ledongthuc/pdf` for text extraction inside the
Go binary — no separate document-processing service, no CGO, no system
package dependency.

**Trade-off, accepted:** works well for typical text-based single-column
resumes; has no OCR fallback for scanned/image-based PDFs. Acceptable for
the target use case (candidates upload text resumes, not scans).

**Alternative considered:** shell out to a Python library (`pdfplumber`)
or a cloud document-AI API. Rejected — adds a second runtime or an
external paid dependency for a problem a small pure-Go library solves
adequately.

### 10. LLM JSON parsing: `response_format: json_object` + defensive fence-stripping

**Decision:** every real agent requests `response_format: {"type":
"json_object"}` from the LLM, then still runs the raw response through
`llm.StripCodeFences()` before `json.Unmarshal`.

**Why the extra defensiveness:** LLM output is untrusted external input
even when you've asked nicely for JSON — models sometimes wrap the answer
in ` ```json ... ``` ` fences anyway. This is a real trust boundary
(external, non-typed text), so it gets the same "don't blindly trust it"
treatment as any other external input, not special-cased as "probably
fine because it's an LLM."

### 11. Composition over duplication: comparison mode reuses the research agents

**Decision:** `ComparisonService` doesn't have its own company/culture/
interview logic — it runs the *existing* `agents.CompanyAgent` /
`CultureAgent` / `InterviewAgent` instances N times (once per company)
through the same planner, then adds exactly one new step: an LLM
synthesis comparing the collected results. This was possible specifically
*because* of decision #1 (agents behind interfaces) — `main.go` just
passes the same already-constructed agent instances into both
`ResearchService` and `ComparisonService`.

### 12. CORS wide open, explicitly flagged as a pre-deployment TODO

**Decision:** `Access-Control-Allow-Origin: *` in `internal/api/cors.go`.

**Why not tighter:** there's no deployed frontend origin yet to allow-list
— locking down to `http://localhost:3000` would be correct for this
machine and wrong for anyone else running it. Explicitly called out in
conversation and in the architecture doc as "fine for local dev, tighten
before any real deployment," not silently left as a loose end.

---

## STAR-format stories

### Story: diagnosing a rate-limit failure and fixing it with caching

**Situation:** after building real (search + LLM) implementations of the
Company, Culture, and Interview agents, running all three concurrently
for one `/research` call fired roughly a dozen search queries in a tight
burst.

**Task:** get a fully-populated, real end-to-end research report working
reliably.

**Action:** ran a live test against Airbnb; the culture section came back
completely empty. Instead of assuming a parsing bug, checked the server
log first and found a genuine `429 Rate limit exceeded` from Firecrawl
(free tier, ~11-12 req/min) — an external quota, not a code defect. Built
a Redis-backed cache (`utils/cache`) in front of every `SearchService`
call, 24h TTL, keyed by exact query string, with an in-memory fallback if
Redis is unreachable at startup. Made the one non-obvious correctness
call explicit: only cache *successful* results, never a failure, so a
transient rate-limit can't get memoized as a permanent one.

**Result:** verified with two identical requests back-to-back — the
first hit 2 real 429s (logged, degraded gracefully, job still completed
with those 2 sections empty); the second had *zero* new Firecrawl calls
(confirmed via server log and `redis-cli dbsize` showing all 12 queries
cached) and came back fully populated, including the two queries that
failed the first time around (they succeeded and got cached once retried
after the rate-limit window passed).

### Story: an import cycle forced a cleaner design, not a workaround

**Situation:** the Company Agent needed to call web search, but the
natural place for `SearchService` (the `services` package) already
imports `agents` — so `agents` importing `services` back would be an
illegal Go compile-time cycle.

**Task:** give agents access to search without restructuring already-
tested orchestration code (job store, `ResearchService`) under time
pressure.

**Action:** recognized this didn't need a file move at all — declared a
minimal interface (`Searcher`, one method) inside the `agents` package
itself, satisfied structurally by `*services.SearchService` since Go
interfaces don't require explicit implementation declarations.

**Result:** zero import cycle, zero risk to working code, and arguably a
*better* design than the original plan — the interface now documents
exactly what an agent needs from search, decoupled from any particular
implementation.

### Story: isolating a "phantom bug" down to a corporate security policy, not code

**Situation:** while building browser automation (chromedp) for
JS-rendered pages, a from-scratch test against `https://example.com`
failed with `net::ERR_NAME_NOT_RESOLVED` — despite every other network
call all session (curl, the Go HTTP client, real Firecrawl/OpenRouter
calls) working fine.

**Task:** determine whether this was a bug in the new code or an
environment issue, without guessing.

**Action:** bypassed chromedp entirely and invoked the actual installed
Chrome binary directly from the command line with
`--headless=new --dump-dom` — same DNS failure, proving it had nothing to
do with the Go library. Inspected the running Chrome process's arguments
and found `enrollment-domain=flipkart.com`, revealing the machine's Chrome
is under corporate MDM policy, which most likely requires a security
agent/proxy that only attaches during a normal interactive browser launch
— not a bare subprocess spawned from a shell.

**Result:** correctly diagnosed an environment/corporate-security
constraint instead of chasing a phantom bug in new code, and — just as
importantly — didn't attempt to bypass or work around a corporate
security control to force the feature to "work." Reported the finding
plainly and kept the `Fetcher` interface/implementation as clean,
correct, standard chromedp usage that would work in an unmanaged
environment or in production.

### Story: scoping a feature request instead of silently reinterpreting it

**Situation:** a feature request explicitly asked for "multi-agent
planning with LangGraph" — but LangGraph is a Python-only library, and
this is an all-Go codebase.

**Task:** decide how (or whether) to honor the letter of the request
without silently making an architecture decision the user hadn't actually
agreed to.

**Action:** surfaced the fork directly before writing any code: build a
Go-native DAG planner capturing the same concept (nodes, edges,
concurrent execution respecting dependencies), or stand up a genuine
Python microservice running real LangGraph, called over HTTP from the Go
backend. Explained the real cost of the second option (a second language,
runtime, and deployment unit to maintain) rather than downplaying it.

**Result:** user chose the Go-native option. Built it as a small, tested,
reusable package (`utils/planner`), then made sure the new capability
wasn't just architectural theater — used the dependency edges to actually
improve the skill-match agent's output quality (it now consumes the
resume/JD parser's structured results, not just raw text).

---

## Likely interview questions and how to answer them

**"Why Go for the backend?"** Goroutines + channels make "fan out to N
independent agents, wait for all, merge" both idiomatic and cheap —
no async/await ceremony, no thread-pool tuning. Static typing and a single
compiled binary are nice operationally. Also directly aligned with prior
Kubernetes/distributed-systems background.

**"Why not microservices per agent?"** All agents run inside one request/
response lifecycle (~10-20s), share nothing that needs independent
scaling or independent deployment cadence yet. Splitting them into
separate services would add network hops and serialization for no
current benefit — the interface boundaries (`CompanyAgent`,
`Searcher`, `llm.Client`) already give the same seam a service boundary
would, without the operational cost, and could become real service
boundaries later if one agent's load profile diverged enough to need it.

**"How would you scale this to production?"** Move the job store from
an in-memory map to Postgres (interface shape already isolates this —
`JobStore`'s callers don't know it's in-memory) so any instance behind a
load balancer can serve `GET /research/:id`; Redis is already shared
infrastructure so the cache benefit carries over to multiple instances
for free. Add a rate limiter (token bucket) in front of the search
provider rather than relying solely on caching to avoid 429s on
first-time queries. Tighten CORS to a real origin allow-list. Move
secrets from `.env` to a real secrets manager.

**"What's the biggest risk / tech debt right now?"** In-memory
job/comparison stores don't survive a restart or scale past one process.
CORS is wide open (explicitly flagged, not an oversight). No retry/
backoff on search calls beyond what caching incidentally provides. PDF
parsing has no OCR fallback for scanned resumes.

**"What would you do differently starting over?"** Honestly, not much
about the sequencing — building the simple flat-fan-out concurrency
first, and only introducing the DAG planner once there was a concrete
second reason for it (dependency-aware skill matching), was the right
call, not premature abstraction. If anything, I'd add the search-provider
rate limiter *before* hitting the 429 live rather than after — though
finding it live and fixing it with caching is itself a stronger story
than never having the problem.

**"Walk me through what happens on a single `/research` request."**
Handler validates company/role → `ResearchService.Submit` creates a job
(status `running`) and returns the id immediately → a goroutine builds a
`planner.Planner`: company/culture/interview/resumeParser/jdParser as
independent root tasks (conditionally added if resume/JD text is
present), skillMatch depends on resumeParser+jdParser → `Run()` executes
independent tasks concurrently, blocks dependents on completion channels
→ each real agent calls `SearchService` (cache-checked, provider-backed)
and/or `llm.Client.Complete` (JSON-mode, fence-stripped, parsed) → any
error is logged and that section stays zero-valued, job still completes
→ merged `ResearchReport` stored against the job id → frontend's 2s poll
picks up `status: done` and renders the dashboard.
