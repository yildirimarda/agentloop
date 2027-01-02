package engine

import (
	"math"
	"strings"
)

// Tail follows a growing transcript: feed it the bytes appended since the last call and it keeps
// the running token total and the repeat count of the last tool call, so a watchdog never has to
// parse the whole log again. A line that is not finished yet is held back until its newline arrives.
type Tail struct {
	rest   string
	tokens float64
	seen   map[string]bool
	last   string
	n      int
}

// Feed adds the next chunk of the transcript.
func (t *Tail) Feed(chunk string) {
	s := t.rest + chunk
	i := strings.LastIndex(s, "\n")
	if i < 0 {
		t.rest = s
		if len(t.rest) > 8<<20 { // one endless line: nothing in it is worth keeping
			t.rest = ""
		}
		return
	}
	t.rest = s[i+1:]
	if t.seen == nil {
		t.seen = map[string]bool{}
	}
	for _, e := range Events(s[:i+1]) {
		t.tokens += eventTokens(e, t.seen)
		for _, c := range toolCalls(e) {
			if t.n > 0 && c == t.last {
				t.n++
			} else {
				t.last, t.n = c, 1
			}
		}
	}
}

// Tokens is SessionTokens of everything fed so far.
func (t *Tail) Tokens() int { return int(math.Floor(t.tokens)) }

// Repeat is RepeatTail of everything fed so far.
func (t *Tail) Repeat() (int, string) {
	if t.n == 0 {
		return 0, ""
	}
	return t.n, Slice(t.last, 0, 100)
}
