package llm

import "strings"

// StripCodeFences defensively removes ```json ... ``` wrapping in case a
// model ignores a "respond with JSON only" instruction.
func StripCodeFences(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	return strings.TrimSpace(s)
}
