# Prompts

Prompt templates live next to the agent that embeds them (e.g.
[`backend/internal/agents/prompts/company_agent.txt`](../backend/internal/agents/prompts/company_agent.txt)),
not here — `go:embed` requires the file to be in the same directory tree
as the `.go` file doing the embedding. This directory is kept as the
conceptual placeholder from the original repo layout. Company synthesis
is the first prompt built; culture clustering, interview summarization,
and resume/JD matching still use mock data.
