package session

import (
	"bytes"
	"fmt"
	"github.com/yildirimarda/agentloop/internal/engine"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
)

const openCodeSession = `{"type":"step_start"}
{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"graphify query x"}}}}
{"type":"text","part":{"text":"all done"}}
{"type":"step_finish","part":{"tokens":{"total":1500},"cost":0.002}}
`

func newRunner(t *testing.T, stdout string, code int) (*Runner, *bytes.Buffer, *execx.Fake) {
	dir := t.TempDir()
	f := &execx.Fake{Handler: func(c execx.Cmd) execx.Result {
		if len(c.Args) > 0 && c.Args[0] == "run" {
			return execx.Result{Stdout: stdout, Code: code}
		}
		return execx.Result{Code: 1} // docker inspect etc.: not running
	}}
	var out bytes.Buffer
	r := &Runner{Docker: &dockerx.Docker{Run: f, Cfg: dockerx.Config{Image: "agent", RepoDir: dir, RunID: "9-9"}}, Stream: f, Run: f,
		Set: Settings{Engine: "opencode", Model: "v/m", SmallModel: "v/s"}, Out: &out, LogDir: filepath.Join(dir, "logs"), TmpDir: dir, RunID: "9-9",
		Clock: Clock{Now: func() time.Time { return time.Date(2026, 12, 31, 10, 11, 12, 0, time.UTC) }}}
	return r, &out, f
}

func TestOnceRunsTheEngineAndReportsTheSession(t *testing.T) {
	r, out, f := newRunner(t, openCodeSession, 0)
	if rc := r.Once("DO IT"); rc != 0 {
		t.Fatalf("rc %d", rc)
	}
	logPath := filepath.Join(r.LogDir, "20261231-101112-opencode.jsonl")
	b, _ := os.ReadFile(logPath)
	if string(b) != openCodeSession {
		t.Fatalf("the transcript must be kept as it came: %q", b)
	}
	want := "  engine: opencode\n  log: " + logPath + " (full transcript; terminal shows tool calls only)\n\n" +
		"  → bash: graphify query x\n  all done\n        · step done (1k tok)\n\n" +
		"  tools used:\n" + fmt.Sprintf("%*d     bash", engine.CountWidth, 1) + "\n  session tokens: 1500\n  session cost: $0.0020\n  graph: 1 knowledge-graph query\n"
	if out.String() != want {
		t.Fatalf("--- got\n%s--- want\n%s", out.String(), want)
	}
	line := f.Lines()[0]
	if !strings.Contains(line, "--name agentloop-9-9-1 ") || !strings.Contains(line, `OPENCODE_CONFIG_CONTENT={"small_model":"v/s"}`) || !strings.HasSuffix(line, "agent opencode run --format json -m v/m DO IT") {
		t.Fatalf("%s", line)
	}
	if r.Docker.Cfg.Name != "" || r.Docker.Cfg.OCConfig != "" {
		t.Fatal("per-session container settings must be cleared afterwards")
	}
	if r.SessionsRun != 1 || r.Item.Sessions != 1 || r.Item.Tokens != 1500 || r.Item.Graph != 1 || r.Item.Cost != 0.002 || r.RunCost != 0.002 {
		t.Fatalf("%+v %v", r.Item, r.RunCost)
	}
	r.Once("again")
	if r.Seq != 2 || r.Item.Tokens != 3000 || !strings.Contains(f.Lines()[1], "agentloop-9-9-2") {
		t.Fatalf("the second session keeps adding up: %+v", r.Item)
	}
}

func TestOnceReportsAWatchdogStop(t *testing.T) {
	r, out, f := newRunner(t, openCodeSession, 137)
	r.Set.MaxItemTokens = 100
	r.Watch.Interval = time.Millisecond
	r.Docker.Run = f
	f.Handler = func(c execx.Cmd) execx.Result {
		if len(c.Args) > 0 && c.Args[0] == "run" {
			time.Sleep(200 * time.Millisecond) // the engine is "running" while the watchdog looks at its log
			return execx.Result{Stdout: openCodeSession, Code: 137}
		}
		if c.Args[0] == "inspect" {
			return execx.Result{}
		}
		return execx.Result{}
	}
	// the log is written as lines arrive, after the handler returns: pre-seed it so the watchdog sees tokens
	os.MkdirAll(r.LogDir, 0o755)
	os.WriteFile(filepath.Join(r.LogDir, "20261231-101112-opencode.jsonl"), []byte(openCodeSession), 0o644)
	// the watchdog opens the log that Once truncates, so make the token count come from the item's earlier sessions
	r.Item.Tokens = 1000
	rc := r.Once("p")
	if rc != 124 || !r.TokenCapHit || !strings.HasPrefix(r.LastWDMsg, "item token cap reached: 1000 tokens used, over MAX_ITEM_TOKENS=100") {
		t.Fatalf("rc %d cap %v msg %q\n%s", rc, r.TokenCapHit, r.LastWDMsg, out.String())
	}
	if !strings.Contains(out.String(), "  ✖ agent stopped by watchdog: item token cap reached") {
		t.Fatal(out.String())
	}
	killed := false
	for _, l := range f.Lines() {
		if l == "docker kill agentloop-9-9-1" {
			killed = true
		}
	}
	if !killed {
		t.Fatalf("the watchdog must kill the container: %v", f.Lines())
	}
}

func TestWatchdogChecks(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "s.jsonl")
	flag := filepath.Join(dir, "flag")
	running := true
	f := &execx.Fake{Handler: func(c execx.Cmd) execx.Result {
		if c.Args[0] == "inspect" && !running {
			return execx.Result{Code: 1}
		}
		return execx.Result{}
	}}
	base := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)
	mk := func(now time.Time) *Watchdog {
		return &Watchdog{Run: f, Name: "c1", Log: log, Flag: flag, StallMin: 45, Now: func() time.Time { return now }}
	}
	read := func() string { b, _ := os.ReadFile(flag); return strings.TrimSpace(string(b)) }

	os.WriteFile(log, []byte(openCodeSession), 0o644)
	os.Chtimes(log, base, base)
	if mk(base.Add(44 * time.Minute)).Step() {
		t.Fatal("44 minutes of silence is fine")
	}
	if !mk(base.Add(46*time.Minute)).Step() || read() != "no output for 45m — model/API looks hung (--stall-timeout)" {
		t.Fatalf("stall: %q", read())
	}
	os.Remove(flag)
	running = false
	if mk(base.Add(99 * time.Minute)).Step() {
		t.Fatal("a container that is not running is not killed")
	}
	running = true

	w := mk(base)
	w.StallMin, w.MaxItemTokens, w.ItemTokens = 0, 1000, 600
	if !w.Step() || read() != "item token cap reached: 2100 tokens used, over MAX_ITEM_TOKENS=1000" {
		t.Fatalf("cap: %q", read())
	}
	os.Remove(flag)

	loop := strings.Repeat(`{"type":"tool_use","part":{"tool":"bash","state":{"input":{"command":"pytest"}}}}`+"\n", 8)
	os.WriteFile(log, []byte(loop), 0o644)
	w = mk(base)
	w.StallMin, w.LoopRepeat = 0, 8
	if !w.Step() || read() != `loop detected: the same tool call 8 times in a row (bash {"command":"pytest"}) — LOOP_REPEAT=8` {
		t.Fatalf("loop: %q", read())
	}
}
