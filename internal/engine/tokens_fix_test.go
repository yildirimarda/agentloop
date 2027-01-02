package engine

import "testing"

// Blocks of one claude message arrive as several assistant events sharing message.id and usage.
func TestClaudeMessageUsageCountsOncePerMessageID(t *testing.T) {
	log := `{"type":"assistant","message":{"id":"m1","usage":{"input_tokens":10,"output_tokens":5},"content":[{"type":"text"}]}}
{"type":"assistant","message":{"id":"m1","usage":{"input_tokens":10,"output_tokens":5},"content":[{"type":"tool_use","name":"Bash","input":{}}]}}
{"type":"assistant","message":{"id":"m2","usage":{"input_tokens":1,"output_tokens":1},"content":[]}}
`
	if got := SessionTokens(log); got != 17 {
		t.Fatalf("SessionTokens = %d, want 17", got)
	}
	var tl Tail
	tl.Feed(log[:120])
	tl.Feed(log[120:])
	if tl.Tokens() != 17 {
		t.Fatalf("Tail tokens = %d, want 17", tl.Tokens())
	}
}
