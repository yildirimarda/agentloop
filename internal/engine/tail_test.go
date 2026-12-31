package engine

import "testing"

func TestTailMatchesTheWholeLogFunctions(t *testing.T) {
	log := `{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"ls"}}}}
{"type":"step_finish","part":{"tokens":{"total":120}}}
{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"ls"}}}}
{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"ls"}}}}
{"type":"step_finish","part":{"tokens":{"total":30}}}
`
	var tl Tail
	// feed in awkward pieces, a line split in two
	for _, p := range []string{log[:50], log[50:200], log[200:]} {
		tl.Feed(p)
	}
	if tl.Tokens() != SessionTokens(log) {
		t.Errorf("tokens %d want %d", tl.Tokens(), SessionTokens(log))
	}
	n, c := tl.Repeat()
	wn, wc := RepeatTail(log)
	if n != wn || c != wc || n != 3 {
		t.Errorf("repeat %d %q want %d %q", n, c, wn, wc)
	}
}
