package engine

import (
	"github.com/yildirimarda/agentloop/internal/oracle"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var transcripts = map[string]string{
	"opencode": `{"type":"step_start"}
{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"ls -la\nwc -l *.go","description":"x"}},"metadata":{"openrouter":{"reasoning_details":[{"text":"think one\nthink two"},{"text":null}]}}}}
{"type":"tool_use","part":{"tool":"read","state":{"input":{"filePath":"/work/a.py"}}}}
{"type":"tool_use","part":{"tool":"grep","state":{"input":{"pattern":"def main"}}}}
{"type":"tool_use","part":{"tool":"graphify_query_graph","state":{"input":{"question":"where is the loop?"}}}}
{"type":"text","part":{"text":"Done.\nSecond line"}}
{"type":"step_finish","part":{"tokens":{"total":1500},"cost":0.002,"reason":"tool-calls"}}
{"type":"step_finish","part":{"tokens":{"total":420},"cost":0,"reason":"stop"}}
{"type":"error","error":{"message":"boom"}}
{"type":"tool_use","tool":"edit","part":{"state":{"input":{"name":"x","extra":[1,2,{"a":"b"}]}}}}
this line is not json
{"type":"step_finish","part":{"tokens":{"tot`,
	"opencode-loop": strings.Repeat(`{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"pytest -q"}}}}`+"\n", 5) +
		`{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"ls"}}}}` + "\n" + strings.Repeat(`{"type":"tool_use","part":{"tool":"read","state":{"input":{"filePath":"/a/very/long/path/`+strings.Repeat("d/", 60)+`f.py"}}}}`+"\n", 3),
	"claude": `{"type":"system","subtype":"init","model":"claude-sonnet","mcp_servers":[{"name":"graphify","status":"connected"},{"name":"x"}]}
{"type":"assistant","message":{"content":[{"type":"thinking","thinking":"hmm\nright"},{"type":"tool_use","name":"Bash","input":{"command":"git status\ngit diff"}},{"type":"tool_use","name":"Read","input":{"file_path":"/w/a.py"}},{"type":"tool_use","name":"Skill","input":{"skill":"agentloop-testing"}},{"type":"text","text":"ok\nthen"}],"usage":{"input_tokens":100,"output_tokens":25}}}
{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Task","input":{"description":"look around","prompt":"p"}}],"usage":{"input_tokens":50,"output_tokens":5}}}
{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"graphify query x"}}],"usage":{"input_tokens":1,"output_tokens":1}}}
{"type":"result","subtype":"success","is_error":false,"total_cost_usd":0.4321,"usage":{"input_tokens":151,"output_tokens":31}}
{"type":"result","is_error":true,"result":"API Error: 529 overloaded","api_error_status":529}`,
	"codex": `{"type":"item.started","item":{"type":"command_execution","command":"ls\npwd"}}
{"type":"item.completed","item":{"type":"command_execution","command":"ls"}}
{"type":"item.completed","item":{"type":"reasoning","text":"plan\nmore"}}
{"type":"item.completed","item":{"type":"file_change"}}
{"type":"item.completed","item":{"type":"agent_message","text":"done\nthat's it"}}
{"type":"item.started","item":{"type":"command_execution","command":"graphify explain x"}}
{"type":"turn.completed","usage":{"input_tokens":1200,"output_tokens":300}}
{"type":"turn.completed","usage":{"input_tokens":0,"output_tokens":0}}
{"type":"turn.failed","error":{"message":"stream disconnected"}}`,
	"empty": "",
}

func runShFunc(t *testing.T, names ...string) string {
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	var s strings.Builder
	for _, n := range names {
		m := regexp.MustCompile(`(?ms)^` + n + `\(\) \{.*?^\}`).FindString(string(b))
		if m == "" {
			t.Fatalf("%s not found in run.sh", n)
		}
		s.WriteString(m + "\n")
	}
	return s.String()
}

func needJQ(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		oracle.Skip(t, "no jq in this environment")
	}
}

func bash(t *testing.T, script, file string, args ...string) string {
	cmd := exec.Command("bash", append([]string{"-c", script, "x", file}, args...)...)
	out, _ := cmd.Output()
	return string(out)
}

func writeTemp(t *testing.T, content string) string {
	f := t.TempDir() + "/log.jsonl"
	os.WriteFile(f, []byte(content), 0o644)
	return f
}

func TestViewAgainstJQ(t *testing.T) {
	needJQ(t)
	fn := runShFunc(t, "stream_view")
	for name, content := range transcripts {
		f := writeTemp(t, content)
		want := bash(t, fn+`stream_view < "$1"`, f)
		var got strings.Builder
		for _, e := range Events(content) {
			for _, l := range ViewLines(e) {
				got.WriteString(l + "\n")
			}
		}
		if got.String() != want {
			t.Errorf("%s:\n--- go\n%s--- jq\n%s", name, got.String(), want)
		}
	}
}

func TestTokensAndRepeatTailAgainstJQ(t *testing.T) {
	needJQ(t)
	fn := runShFunc(t, "session_tokens", "repeat_tail")
	for name, content := range transcripts {
		f := writeTemp(t, content)
		want := strings.TrimSpace(bash(t, fn+`session_tokens "$1"`, f))
		if got := strconv.Itoa(SessionTokens(content)); got != want {
			t.Errorf("%s tokens: go %s jq %s", name, got, want)
		}
		wantRT := strings.TrimSuffix(bash(t, fn+`repeat_tail "$1"`, f), "\n")
		n, call := RepeatTail(content)
		if got := strconv.Itoa(n) + "\t" + call; got != wantRT {
			t.Errorf("%s repeat_tail: go %q jq %q", name, got, wantRT)
		}
	}
}

// The metrics jq program lives inline in run_agent_once: take it from there.
func TestMetricsAndToolsAgainstJQ(t *testing.T) {
	needJQ(t)
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	m := regexp.MustCompile(`(?s)metrics="\$\(jq -Rnr '(.*?)' "\$log"`).FindSubmatch(b)
	if m == nil {
		t.Fatal("metrics program not found")
	}
	tools := regexp.MustCompile(`(?s)\{\n(\s+jq -Rr 'fromjson\? \| objects \| select\(.type=="tool_use"\).*?)\} \| sed 's/\^/    /' \| sort \| uniq -c \| sort -rn`).FindSubmatch(b)
	if tools == nil {
		t.Fatal("tools block not found")
	}
	for name, content := range transcripts {
		f := writeTemp(t, content)
		out := strings.Fields(bash(t, `jq -Rnr '`+string(m[1])+`' "$1"`, f))
		want := Metrics{}
		if len(out) == 3 {
			want.Tokens, _ = strconv.Atoi(out[0])
			want.Cost, _ = strconv.ParseFloat(out[1], 64)
			want.Graph, _ = strconv.Atoi(out[2])
		}
		got := SessionMetrics(content)
		if got.Tokens != want.Tokens || got.Graph != want.Graph || got.Cost < want.Cost-1e-9 || got.Cost > want.Cost+1e-9 {
			t.Errorf("%s: go %+v jq %+v", name, got, want)
		}
		wantTools := strings.TrimSuffix(bash(t, `log="$1"; { `+string(tools[1])+` } | sed 's/^/    /' | sort | uniq -c | sort -rn`, f), "\n")
		if g := strings.Join(ToolsUsed(content), "\n"); g != wantTools {
			t.Errorf("%s tools:\n--- go\n%s\n--- jq\n%s", name, g, wantTools)
		}
	}
}

func TestTransientErrorAgainstJQ(t *testing.T) {
	needJQ(t)
	fn := runShFunc(t, "session_transient_error")
	cases := map[string]string{
		"length":        `{"type":"tool_use","part":{"tool":"bash"}}` + "\n" + `{"type":"step_finish","part":{"reason":"length","tokens":{"total":5}}}`,
		"429":           `{"type":"tool_use","part":{"tool":"bash"}}` + "\n" + `{"type":"error","error":{"data":{"statusCode":429,"message":"Too many\nrequests","responseHeaders":{"retry-after":"30"}}}}`,
		"retry-after-n": `{"type":"error","error":{"data":{"statusCode":503,"message":"x","responseHeaders":{"retry-after":12.5}}}}`,
		"401":           `{"type":"error","error":{"data":{"statusCode":401,"message":"bad key"}}}`,
		"overloaded":    `{"type":"error","error":{"message":"The service is Overloaded, try later"}}`,
		"unauthorized":  `{"type":"error","error":{"message":"unauthorized: invalid API key, rate limit hint"}}`,
		"retryable":     `{"type":"error","error":{"data":{"isRetryable":true,"message":"hiccup"}}}`,
		"after":         `{"type":"error","error":{"data":{"statusCode":500,"message":"x"}}}` + "\n" + `{"type":"step_finish","part":{"reason":"stop"}}`,
		"result-529":    `{"type":"result","is_error":true,"result":"API Error: 529 overloaded","api_error_status":529}`,
		"codex-failed":  `{"type":"turn.failed","error":{"message":"stream disconnected before completion: connection reset"}}`,
		"codex-plain":   `{"type":"turn.failed","error":{"message":"stream disconnected"}}`,
		"result-text":   `{"type":"result","is_error":true,"result":"Request timed out"}`,
		"noerror":       `{"type":"text","part":{"text":"hi"}}`,
		"empty":         ``,
		"string-error":  `{"type":"error","error":"gateway timeout"}`,
		"no-message":    `{"type":"error"}`,
		"long":          `{"type":"error","error":{"message":"rate limit ` + strings.Repeat("x", 300) + `"}}`,
	}
	for name, content := range cases {
		f := writeTemp(t, content)
		want := strings.TrimSuffix(bash(t, fn+`session_transient_error "$1"`, f), "\n")
		code, msg, ra, ok := TransientError(content)
		got := ""
		if ok {
			got = code + "\t" + msg + "\t" + strconv.FormatFloat(ra, 'f', -1, 64)
		}
		if got != want {
			t.Errorf("%s:\n go: %q\njq: %q", name, got, want)
		}
	}
}
