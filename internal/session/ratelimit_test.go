package session

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/oracle"
)

type fakeClock struct {
	t     time.Time
	slept []time.Duration
}

func (c *fakeClock) clock() Clock {
	return Clock{Now: func() time.Time { return c.t }, Sleep: func(d time.Duration) { c.t = c.t.Add(d); c.slept = append(c.slept, d) }}
}

func ledger(t *testing.T, now int64, lines ...string) string {
	p := filepath.Join(t.TempDir(), ".rate-usage")
	var b strings.Builder
	for _, l := range lines {
		parts := strings.Fields(l)
		off, _ := strconv.ParseInt(parts[0], 10, 64)
		b.WriteString(strconv.FormatInt(now-off, 10) + " " + strings.Join(parts[1:], " ") + "\n")
	}
	os.WriteFile(p, []byte(b.String()), 0o644)
	return p
}

// WaitFor must agree with the awk program of rate_wait_for (run with a fixed clock).
func TestWaitForAgainstBash(t *testing.T) {
	src, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	fn := regexp.MustCompile(`(?ms)^rate_wait_for\(\) \{.*?^\}`).FindString(string(src))
	now := int64(1_800_000_000)
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "date"), []byte("#!/bin/sh\necho "+strconv.FormatInt(now, 10)+"\n"), 0o755)
	// ledger lines: seconds ago, input, output
	p := ledger(t, now, "10 100 50", "30 200 80", "50 300 100", "3000 10 10", "90000 999 999")
	for _, c := range []struct {
		metric        string
		win, lim, est int64
	}{
		{"req", 60, 3, 1}, {"req", 60, 10, 1}, {"tok", 60, 700, 100}, {"tok", 60, 100, 50}, {"in", 60, 500, 100},
		{"out", 60, 200, 50}, {"req", 86400, 4, 1}, {"tok", 86400, 5000, 10}, {"req", 60, 0, 1}, {"tok", 60, 600, 5000},
	} {
		cmd := exec.Command("bash", "-c", fn+`
RATE_LEDGER="$1"; rate_wait_for "$2" "$3" "$4" "$5"`, "x", p, c.metric, strconv.FormatInt(c.win, 10), strconv.FormatInt(c.lim, 10), strconv.FormatInt(c.est, 10))
		cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"))
		out, _ := cmd.Output()
		fc := &fakeClock{t: time.Unix(now, 0)}
		l := &Limiter{Ledger: p, Clock: fc.clock()}
		if got := strconv.FormatInt(l.WaitFor(c.metric, c.win, c.lim, c.est), 10); got != strings.TrimSpace(string(out)) {
			t.Errorf("%+v: go %s bash %s", c, got, strings.TrimSpace(string(out)))
		}
	}
}

func TestWaitSecsPicksTheLongestAndNamesIt(t *testing.T) {
	now := int64(1_800_000_000)
	p := ledger(t, now, "40 100 100", "20 100 100", "5 100 100") // oldest first, like the real ledger
	fc := &fakeClock{t: time.Unix(now, 0)}
	l := &Limiter{Ledger: p, Clock: fc.clock(), Limits: Limits{RPM: 3, TPM: 100000}}
	secs, why := l.WaitSecs(0, 0)
	if secs != 21 || why != "RPM (3)" { // the oldest request leaves the window in 60-40+1 seconds
		t.Fatalf("%d %q", secs, why)
	}
	l.Limits = Limits{}
	if secs, _ := l.WaitSecs(0, 0); secs != 0 {
		t.Fatal("no limits, no wait")
	}
}

func TestHoldPausesWaitsInSlicesAndUnpauses(t *testing.T) {
	now := int64(1_800_000_000)
	p := ledger(t, now, "10 1 1", "5 1 1")
	fc := &fakeClock{t: time.Unix(now, 0)}
	run := &execx.Fake{}
	var status []string
	log := filepath.Join(t.TempDir(), "s.jsonl")
	os.WriteFile(log, nil, 0o644)
	l := &Limiter{Ledger: p, Clock: fc.clock(), Limits: Limits{RPM: 2}, Run: run, Container: func() string { return "agentloop-1-1" }, LogFile: log, Status: func(s string) { status = append(status, s) }}
	l.Hold(0, 0)
	if got := strings.Join(run.Lines(), "|"); got != "docker pause agentloop-1-1|docker unpause agentloop-1-1" {
		t.Fatalf("%q", got)
	}
	// the oldest request is 10 s old: 51 s to wait, in slices of at most 20
	want := []time.Duration{20 * time.Second, 20 * time.Second, 11 * time.Second}
	if len(fc.slept) != 3 || fc.slept[0] != want[0] || fc.slept[1] != want[1] || fc.slept[2] != want[2] {
		t.Fatalf("%v", fc.slept)
	}
	if len(status) != 1 || !strings.HasPrefix(status[0], "  ⏸ rate limit RPM (2): waiting 51s (until ") {
		t.Fatalf("%v", status)
	}
	// without a running container the limiter still waits, but pauses nothing
	fc2 := &fakeClock{t: time.Unix(now, 0)}
	run2 := &execx.Fake{}
	l2 := &Limiter{Ledger: p, Clock: fc2.clock(), Limits: Limits{RPM: 2}, Run: run2, Container: func() string { return "" }}
	l2.Hold(0, 0)
	if len(run2.Calls) != 0 || len(fc2.slept) == 0 {
		t.Fatalf("%v %v", run2.Lines(), fc2.slept)
	}
	// a container that cannot be paused has already ended: no waiting
	fc3 := &fakeClock{t: time.Unix(now, 0)}
	l3 := &Limiter{Ledger: p, Clock: fc3.clock(), Limits: Limits{RPM: 2}, Run: &execx.Fake{Handler: func(execx.Cmd) execx.Result { return execx.Result{Code: 1} }}, Container: func() string { return "gone" }}
	l3.Hold(0, 0)
	if len(fc3.slept) != 0 {
		t.Fatal("a session that has ended must not be waited for")
	}
}

func TestRecordAndPrune(t *testing.T) {
	now := int64(1_800_000_000)
	p := ledger(t, now, "100000 1 1", "100 2 2")
	fc := &fakeClock{t: time.Unix(now, 0)}
	l := &Limiter{Ledger: p, Clock: fc.clock()}
	l.Record(7, 8)
	l.Prune()
	b, _ := os.ReadFile(p)
	want := strconv.FormatInt(now-100, 10) + " 2 2\n" + strconv.FormatInt(now, 10) + " 7 8\n"
	if string(b) != want {
		t.Fatalf("%q", b)
	}
}

// The request a transcript line stands for must match the jq program of rate_gate.
func TestRequestOfAgainstJQ(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		oracle.Skip(t, "no jq in this environment")
	}
	src, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	m := regexp.MustCompile(`(?s)rec="\$\(printf '%s\\n' "\$line" \| jq -Rr --argjson c "\$RATE_CACHE" '(.*?)' 2>/dev/null\)"`).FindSubmatch(src)
	if m == nil {
		t.Fatal("rate_gate jq program not found")
	}
	lines := []string{
		`{"type":"step_finish","part":{"tokens":{"input":100,"output":20,"total":120,"cache":{"read":50,"write":5}}}}`,
		`{"type":"step_finish","part":{"tokens":{"total":900}}}`,
		`{"type":"step_finish","part":{"tokens":{"input":0,"output":0,"total":0}}}`,
		`{"type":"turn.completed","usage":{"input_tokens":1000,"cached_input_tokens":400,"output_tokens":50}}`,
		`{"type":"turn.completed","usage":{"input_tokens":100,"cached_input_tokens":400,"output_tokens":1}}`,
		`{"type":"assistant","message":{"id":"msg_1","usage":{"input_tokens":10,"cache_read_input_tokens":20,"cache_creation_input_tokens":3,"output_tokens":4}}}`,
		`{"type":"assistant","message":{"usage":{"input_tokens":10,"output_tokens":4}}}`,
		`{"type":"assistant","message":{"content":[]}}`,
		`{"type":"text","part":{"text":"mentions tokens and usage"}}`,
		`not json but has tokens`,
		`{"type":"step_finish","part":{"tokens":{"total":5}}`,
	}
	for _, cache := range []bool{true, false} {
		for _, line := range lines {
			c := "0"
			if cache {
				c = "1"
			}
			cmd := exec.Command("bash", "-c", `printf '%s\n' "$1" | jq -Rr --argjson c "$2" '`+string(m[1])+`' 2>/dev/null`, "x", line, c)
			out, _ := cmd.Output()
			want := strings.TrimSpace(string(out))
			l := &Limiter{Cache: cache}
			in, outT, id, ok := l.RequestOf(line)
			got := ""
			if ok {
				got = strconv.Itoa(in) + " " + strconv.Itoa(outT) + " " + id
			}
			if got != want {
				t.Errorf("cache=%v %s:\n go: %q\njq: %q", cache, line, got, want)
			}
		}
	}
}

func TestGateRecordsOncePerMessageID(t *testing.T) {
	now := int64(1_800_000_000)
	p := filepath.Join(t.TempDir(), "ledger")
	fc := &fakeClock{t: time.Unix(now, 0)}
	l := &Limiter{Ledger: p, Clock: fc.clock(), Cache: true}
	msg := `{"type":"assistant","message":{"id":"m1","usage":{"input_tokens":5,"output_tokens":6}}}`
	l.Gate(msg)
	l.Gate(msg) // the same message again (claude repeats it per content block)
	l.Gate(`{"type":"assistant","message":{"id":"m2","usage":{"input_tokens":1,"output_tokens":2}}}`)
	b, _ := os.ReadFile(p)
	if strings.Count(string(b), "\n") != 2 {
		t.Fatalf("%q", b)
	}
}

func TestWaitSeconds(t *testing.T) {
	for _, c := range []struct {
		tries, wait int
		ra          float64
		code        string
		want        int
	}{{1, 60, 0, "429", 60}, {2, 60, 0, "429", 120}, {3, 60, 0, "503", 240}, {1, 60, 300, "429", 300}, {1, 60, 10, "429", 60}, {9, 60, 0, "429", 900}, {1, 60, 0, "length", 5}, {1, 4, 7, "429", 7}} {
		if got := WaitSeconds(c.tries, c.wait, c.ra, c.code); got != c.want {
			t.Errorf("%+v: %d", c, got)
		}
	}
}

func TestRetrierWaitsRebasesAndPrefixesThePrompt(t *testing.T) {
	logs := []string{
		`{"type":"error","error":{"data":{"statusCode":429,"message":"Too Many Requests"}}}`,
		`{"type":"error","error":{"data":{"statusCode":503,"message":"Unavailable"}}}`,
		`{"type":"step_finish","part":{"tokens":{"total":1},"reason":"stop"}}`,
	}
	n := 0
	var prompts, out []string
	var slept time.Duration
	rebased := 0
	r := &Retrier{RetryErr: 3, RetryWait: 40, Base: "main",
		Once:    func(p string) int { prompts = append(prompts, p); n++; return 0 },
		LastLog: func() string { return logs[n-1] },
		Rebase:  func() { rebased++ }, Sleep: func(d time.Duration) { slept += d },
		ClockIn: func(s int64) string { return "12:00" }, Out: func(s string) { out = append(out, s) }}
	if rc := r.Run("DO THE THING"); rc != 0 || n != 3 || r.Tries != 2 || rebased != 2 {
		t.Fatalf("rc %d n %d tries %d rebased %d", rc, n, r.Tries, rebased)
	}
	if slept != 120*time.Second { // 40 s, then 80 s
		t.Fatalf("slept %v", slept)
	}
	if prompts[0] != "DO THE THING" || !strings.HasPrefix(prompts[1], "NOTE: your previous session was cut off by a temporary provider error\n(429: Too Many Requests)") || !strings.HasSuffix(prompts[1], "The task (unchanged):\nDO THE THING") {
		t.Fatalf("%q", prompts[1])
	}
	if out[0] != "  ⏸ session cut off (429: Too Many Requests) — retry 1/3 for this task in 40s (until 12:00)" {
		t.Fatalf("%q", out[0])
	}
}

func TestRetrierBudgetAndOff(t *testing.T) {
	log := `{"type":"error","error":{"data":{"statusCode":429,"message":"x"}}}`
	var out []string
	r := &Retrier{RetryErr: 1, RetryWait: 1, Once: func(string) int { return 7 }, LastLog: func() string { return log }, Sleep: func(time.Duration) {}, Out: func(s string) { out = append(out, s) }}
	if rc := r.Run("p"); rc != 7 || r.Tries != 1 || !strings.Contains(out[len(out)-1], "the 1 retries for this task are used up") {
		t.Fatalf("%d %d %v", rc, r.Tries, out)
	}
	off := &Retrier{RetryErr: 0, Once: func(string) int { return 3 }, LastLog: func() string { return log }}
	if off.Run("p") != 3 || off.Tries != 0 {
		t.Fatal("RETRY_ERR=0 turns retries off")
	}
}

func TestFallbackAndEscalation(t *testing.T) {
	f := NewFallback("a/x, b/y")
	m, msg, ok := f.Next("")
	if !ok || m != "a/x" || msg != "  the default model produced nothing (no commits, no PR) — switching to a/x for the rest of this run" {
		t.Fatalf("%q %q", m, msg)
	}
	if m, _, _ := f.Next("a/x"); m != "b/y" {
		t.Fatal(m)
	}
	if _, _, ok := f.Next("b/y"); ok {
		t.Fatal("the list is used up")
	}
	e := &Escalation{Model: "big"}
	if m, note, ch := e.On("cheap", false); m != "big" || note != "escalating this fix session to big" || !ch {
		t.Fatal(m, note)
	}
	if e.Off("big") != "cheap" || e.Off("cheap") != "cheap" {
		t.Fatal("Off puts the item's model back, once")
	}
	if _, _, ch := e.On("cheap", true); ch {
		t.Fatal("a routed item keeps its own model")
	}
	if _, _, ch := (&Escalation{Model: "big"}).On("big", false); ch {
		t.Fatal("nothing to escalate to")
	}
}

func TestErrorRetryPromptAgainstBash(t *testing.T) {
	src, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	fn := regexp.MustCompile(`(?ms)^prompt_error_retry\(\) \{.*?^\}`).FindString(string(src))
	for _, c := range [][2]string{{"429", "Too Many Requests"}, {"length", "the model ran out"}, {"", ""}} {
		cmd := exec.Command("bash", "-c", fn+"\nBASE_BRANCH=main\nprompt_error_retry \"$1\" \"$2\"", "x", c[0], c[1])
		want, _ := cmd.Output()
		if got := ErrorRetryPrompt(c[0], c[1], "main"); got != string(want) {
			t.Errorf("%v:\n--- go\n%q\n--- bash\n%q", c, got, want)
		}
	}
}
