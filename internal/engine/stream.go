package engine

import (
	"fmt"
	"math"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// Events parses a transcript: every line that is a JSON object, in order. A session killed
// mid-write (watchdog, Ctrl+C) leaves a truncated last line, which must not drop the session.
func Events(log string) []*Obj {
	var out []*Obj
	for _, l := range strings.Split(log, "\n") {
		if o, ok := ParseLine(l); ok {
			out = append(out, o)
		}
	}
	return out
}

func tokK(prefix string, n float64) string {
	if n >= 1000 {
		return fmt.Sprintf("%s(%dk tok)", prefix, int(math.Floor(n/1000)))
	}
	return fmt.Sprintf("%s(%s tok)", prefix, strconv.FormatFloat(n, 'f', -1, 64))
}

func detail(in *Obj, rules []struct {
	key  string
	cut  int
	nl   bool
	text bool
}) string {
	for _, r := range rules {
		v := Get(in, r.key)
		if !Truthy(v) {
			continue
		}
		s := ToString(v)
		if r.nl {
			s = GsubNL(s, " ⏎ ")
		}
		if r.cut > 0 {
			s = Slice(s, 0, r.cut)
		}
		return ": " + s
	}
	return ""
}

type rule = struct {
	key  string
	cut  int
	nl   bool
	text bool
}

var openCodeRules = []rule{{"command", 100, true, false}, {"filePath", 0, false, false}, {"pattern", 80, false, false}, {"question", 100, false, false}, {"name", 80, false, false}, {"url", 100, false, false}}
var claudeRules = []rule{{"command", 100, true, false}, {"file_path", 0, false, false}, {"pattern", 80, false, false}, {"skill", 0, false, false}, {"question", 100, false, false}, {"description", 80, false, false}, {"url", 100, false, false}}

func asObj(v any) *Obj {
	o, _ := v.(*Obj)
	if o == nil {
		return &Obj{M: map[string]any{}}
	}
	return o
}

func indentNL(s string) string { return "  " + strings.ReplaceAll(s, "\n", "\n  ") }

// ViewLines is stream_view for one event: the terminal lines it prints (tool calls, the model's
// reasoning and text, step totals, errors), each possibly holding newlines of its own.
func ViewLines(e *Obj) []string {
	typ := ToString(Get(e, "type"))
	var out []string
	switch {
	case typ == "tool_use":
		if rd, ok := Get(e, "part", "metadata", "openrouter", "reasoning_details").([]any); ok {
			for _, d := range rd {
				if t := Or(Get(d, "text")); t != nil {
					out = append(out, "  ⋯ "+GsubNL(ToString(t), "\n  ⋯ "))
				}
			}
		}
		name := Or(Get(e, "part", "tool"), Get(e, "tool"), Get(e, "name"))
		if name == nil {
			name = "tool"
		}
		in := asObj(Or(Get(e, "part", "state", "input")))
		out = append(out, "  → "+ToString(name)+detail(in, openCodeRules))
	case typ == "text":
		if t := Or(Get(e, "part", "text"), Get(e, "text")); t != nil {
			out = append(out, indentNL(ToString(t)))
		}
	case typ == "step_finish":
		if v := Or(Get(e, "part", "tokens", "total")); v != nil {
			out = append(out, "        · step done "+tokK("", Num(v)))
		}
	case typ == "error":
		out = append(out, "  ✖ "+ToString(Or(Get(e, "error", "message"), Get(e, "error"), Get(e, "message"), "error")))
	case typ == "system" && Get(e, "subtype") == "init":
		s := "  · " + ToString(Or(Get(e, "model"), "claude"))
		if mcp, ok := Get(e, "mcp_servers").([]any); ok && len(mcp) > 0 {
			var parts []string
			for _, m := range mcp {
				parts = append(parts, ToString(Or(Get(m, "name"), "?"))+" "+ToString(Or(Get(m, "status"), "?")))
			}
			s += " · mcp: " + strings.Join(parts, ", ")
		}
		out = append(out, s)
	case typ == "assistant":
		blocks, _ := Get(e, "message", "content").([]any)
		for _, b := range blocks {
			switch ToString(Get(b, "type")) {
			case "tool_use":
				out = append(out, "  → "+ToString(Get(b, "name"))+detail(asObj(Or(Get(b, "input"))), claudeRules))
			case "thinking":
				if t := Or(Get(b, "thinking")); t != nil {
					out = append(out, "  ⋯ "+GsubNL(ToString(t), "\n  ⋯ "))
				}
			case "text":
				out = append(out, indentNL(ToString(Get(b, "text"))))
			}
		}
	case typ == "result" && Get(e, "is_error") == true:
		out = append(out, "  ✖ "+Slice(ToString(Or(Get(e, "result"), Get(e, "subtype"), "session failed")), 0, 200))
	case typ == "item.started" && Get(e, "item", "type") == "command_execution":
		out = append(out, "  → exec: "+Slice(GsubNL(ToString(Or(Get(e, "item", "command"), "")), " ⏎ "), 0, 100))
	case typ == "item.completed":
		item := Get(e, "item")
		switch ToString(Get(item, "type")) {
		case "reasoning":
			if t := Or(Get(item, "text")); t != nil {
				out = append(out, "  ⋯ "+GsubNL(ToString(t), "\n  ⋯ "))
			}
		case "agent_message":
			if t := Or(Get(item, "text")); t != nil {
				out = append(out, indentNL(ToString(t)))
			}
		case "command_execution":
		default:
			out = append(out, "  → "+ToString(Get(item, "type")))
		}
	case typ == "turn.completed":
		if n := Num(Get(e, "usage", "input_tokens")) + Num(Get(e, "usage", "output_tokens")); n > 0 {
			out = append(out, "        · turn done "+tokK("", n))
		}
	case typ == "turn.failed":
		s := "  ✖ turn failed"
		if m := Or(Get(e, "error", "message")); m != nil && ToString(m) != "" {
			s += ": " + ToString(m)
		}
		out = append(out, s)
	}
	return out
}

// SessionTokens is session_tokens: the running token total of a session, in the units of the
// history column: opencode's per-step totals, codex's turn usage and, for claude, the assistant
// messages' usage (the final "result" event repeats those tokens, so it is not counted here).
func SessionTokens(log string) int {
	var t float64
	seen := map[string]bool{}
	for _, e := range Events(log) {
		t += eventTokens(e, seen)
	}
	return int(math.Floor(t))
}

// eventTokens counts one event; a claude message split into several assistant events (one per content
// block) shares its id and usage, so seen makes it count once.
func eventTokens(e *Obj, seen map[string]bool) float64 {
	switch ToString(Get(e, "type")) {
	case "step_finish":
		return Num(Get(e, "part", "tokens", "total"))
	case "turn.completed":
		return Num(Get(e, "usage", "input_tokens")) + Num(Get(e, "usage", "output_tokens"))
	case "assistant":
		if id := ToString(Or(Get(e, "message", "id"), "")); id != "" {
			if seen[id] {
				return 0
			}
			seen[id] = true
		}
		return Num(Get(e, "message", "usage", "input_tokens")) + Num(Get(e, "message", "usage", "output_tokens"))
	}
	return 0
}

// toolCall renders one tool call of an event as "name input", or "" when the event has none.
// (a claude assistant message may hold several; they come back one by one)
func toolCalls(e *Obj) []string {
	switch ToString(Get(e, "type")) {
	case "tool_use":
		name := Or(Get(e, "part", "tool"), Get(e, "tool"), Get(e, "name"))
		if name == nil {
			name = "tool"
		}
		return []string{ToString(name) + " " + Compact(Or(Get(e, "part", "state", "input"), &Obj{M: map[string]any{}}))}
	case "assistant":
		var out []string
		blocks, _ := Get(e, "message", "content").([]any)
		for _, b := range blocks {
			if ToString(Get(b, "type")) == "tool_use" {
				out = append(out, ToString(Get(b, "name"))+" "+Compact(Or(Get(b, "input"), &Obj{M: map[string]any{}})))
			}
		}
		return out
	case "item.started":
		if Get(e, "item", "type") == "command_execution" {
			return []string{"exec " + ToString(Or(Get(e, "item", "command"), ""))}
		}
	}
	return nil
}

// RepeatTail is repeat_tail: how many identical tool calls end the session, and the call
// (cut to 100 characters). A model stuck in a loop repeats one call dozens of times.
func RepeatTail(log string) (n int, call string) {
	var calls []string
	for _, e := range Events(log) {
		calls = append(calls, toolCalls(e)...)
	}
	if len(calls) == 0 {
		return 0, ""
	}
	last := calls[len(calls)-1]
	for i := len(calls) - 1; i >= 0 && calls[i] == last; i-- {
		n++
	}
	return n, Slice(last, 0, 100)
}

// Metrics are what a finished session adds to the item's row: tokens (all engines), cost (claude's
// reported total; opencode's per-step cost, 0 on free models) and how often the knowledge graph was asked.
type Metrics struct {
	Tokens int
	Cost   float64
	Graph  int
}

var graphifyRe = regexp.MustCompile(`graphify`)

// SessionMetrics reads tokens, cost and graph queries out of a transcript.
func SessionMetrics(log string) Metrics {
	var tok, stepCost, lastResultCost float64
	graph := 0
	for _, e := range Events(log) {
		switch typ := ToString(Get(e, "type")); typ {
		case "step_finish":
			tok += Num(Get(e, "part", "tokens", "total"))
			stepCost += Num(Get(e, "part", "cost"))
		case "turn.completed":
			tok += Num(Get(e, "usage", "input_tokens")) + Num(Get(e, "usage", "output_tokens"))
		case "result":
			tok += Num(Get(e, "usage", "input_tokens")) + Num(Get(e, "usage", "output_tokens"))
			if c := Get(e, "total_cost_usd"); c != nil {
				lastResultCost = Num(c)
			}
		}
		switch ToString(Get(e, "type")) {
		case "tool_use":
			s := ToString(Or(Get(e, "part", "tool"), "")) + " " + ToString(Or(Get(e, "part", "state", "input", "command"), ""))
			if graphifyRe.MatchString(s) {
				graph++
			}
		case "assistant":
			blocks, _ := Get(e, "message", "content").([]any)
			for _, b := range blocks {
				if ToString(Get(b, "type")) == "tool_use" {
					s := ToString(Or(Get(b, "name"), "")) + " " + ToString(Or(Get(b, "input", "command"), ""))
					if graphifyRe.MatchString(s) {
						graph++
					}
				}
			}
		case "item.started":
			if graphifyRe.MatchString(ToString(Or(Get(e, "item", "command"), ""))) {
				graph++
			}
		}
	}
	return Metrics{Tokens: int(tok), Cost: stepCost + lastResultCost, Graph: graph}
}

// CountWidth is how wide `uniq -c` pads its counts: BSD (macOS) uses 4, GNU 7. The "tools used" block
// looks like the platform's own, as the bash code's does.
var CountWidth = func() int {
	if runtime.GOOS == "darwin" {
		return 4
	}
	return 7
}()

// ToolsUsed is the "tools used:" block: each tool name with how many times it ran, most used first.
func ToolsUsed(log string) []string {
	count := map[string]int{}
	for _, e := range Events(log) {
		switch ToString(Get(e, "type")) {
		case "tool_use":
			if n := Or(Get(e, "part", "tool"), Get(e, "tool"), Get(e, "name")); n != nil {
				count[ToString(n)]++
			}
		case "assistant":
			blocks, _ := Get(e, "message", "content").([]any)
			for _, b := range blocks {
				if ToString(Get(b, "type")) == "tool_use" {
					if n := Or(Get(b, "name")); n != nil {
						count[ToString(n)]++
					}
				}
			}
		case "item.completed":
			if t := ToString(Get(e, "item", "type")); t != "null" && t != "agent_message" && t != "reasoning" {
				count[t]++
			}
		}
	}
	type kv struct {
		k string
		n int
	}
	var all []kv
	for k, n := range count {
		all = append(all, kv{k, n})
	}
	// uniq -c | sort -rn: by count descending, ties by the text of the whole line (as sort -rn does)
	sort.Slice(all, func(i, j int) bool {
		if all[i].n != all[j].n {
			return all[i].n > all[j].n
		}
		return fmt.Sprintf("%*d     %s", CountWidth, all[i].n, all[i].k) > fmt.Sprintf("%*d     %s", CountWidth, all[j].n, all[j].k)
	})
	var out []string
	for _, x := range all {
		out = append(out, fmt.Sprintf("%*d     %s", CountWidth, x.n, x.k))
	}
	return out
}
