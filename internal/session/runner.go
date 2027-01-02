package session

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/engine"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/safefs"
)

// Settings are the parts of the configuration a session reads.
type Settings struct {
	Engine, Model, SmallModel           string
	Headroom                            bool
	StallMin, MaxItemTokens, LoopRepeat int
}

// ItemTotals are what the sessions of one plan item add up to (the open row of the history).
type ItemTotals struct {
	Sessions, Tokens, Graph int
	Cost                    float64
}

// Runner runs engine sessions in the agent container.
type Runner struct {
	Docker  *dockerx.Docker
	Stream  execx.Streamer
	Run     execx.Runner
	Set     Settings
	Limiter *Limiter // nil when no rate limit is configured
	Out     io.Writer
	Clock   Clock
	LogDir  string
	TmpDir  string
	RunID   string
	Watch   Watchdog // StallMin etc. are copied from Set; Interval and Sleep for tests

	Seq         int
	Item        ItemTotals // the open item's totals so far
	RunCost     float64
	SessionsRun int
	LastLog     string // path of the most recent transcript
	LastWDMsg   string
	TokenCapHit bool
}

func (r *Runner) printf(format string, a ...any) { fmt.Fprintf(r.Out, format, a...) }

// Once runs one engine session on the prompt and returns the exit code (124 when a watchdog ended it).
// Callers use Retrier, which adds the transient-provider-error retries around it.
func (r *Runner) Once(prompt string) int {
	now := r.Clock.now()
	logDir := r.LogDir
	if logDir == "" {
		logDir = "logs"
	}
	log := filepath.Join(logDir, now.Format("20060102-150405")+"-"+r.Set.Engine+".jsonl")
	r.LastLog = log
	if r.Limiter != nil && r.Limiter.Limits.Any() {
		r.Limiter.Prune()
		r.Limiter.Hold(0, 0) // not even start a session into a full window
		r.Limiter.LogFile = log
	}
	r.printf("  engine: %s\n", r.Set.Engine)
	r.printf("  log: %s (full transcript; terminal shows tool calls only)\n", log)
	r.printf("\n")
	r.Seq++
	name := fmt.Sprintf("agentloop-%s-%d", r.RunID, r.Seq)
	r.Docker.Cfg.Name = name
	defer func() { r.Docker.Cfg.OCConfig, r.Docker.Cfg.ClaudeSmall, r.Docker.Cfg.Name = "", "", "" }() // also on a panic (Ctrl+C unwinding)
	if r.Limiter != nil {
		r.Limiter.Container = func() string { return r.Docker.Cfg.Name }
	}
	flag, _ := os.CreateTemp(r.TmpDir, "agentloop-wd.")
	flagPath := ""
	if flag != nil {
		flagPath = flag.Name()
		flag.Close()
	} else { // without a flag file a watchdog kill would be read as a plain failure (137, not 124)
		flagPath = filepath.Join(os.TempDir(), fmt.Sprintf("agentloop-wd.%d.%d", os.Getpid(), now.UnixNano()))
	}
	defer os.Remove(flagPath)
	_ = os.MkdirAll(logDir, 0o755)
	logFile, err := safefs.Create(log)
	if err != nil {
		r.printf("  ✖ cannot write %s: %v\n", log, err)
		return 1
	}
	defer logFile.Close()

	done := make(chan struct{})
	finished := make(chan struct{})
	var closeDone sync.Once
	stop := func() { closeDone.Do(func() { close(done) }) }
	defer stop() // a panic (Ctrl+C unwinding) must not leave the watchdog goroutine running
	if r.Set.StallMin > 0 || r.Set.MaxItemTokens > 0 || r.Set.LoopRepeat > 0 {
		w := r.Watch
		w.Run, w.Name, w.Log, w.Flag = r.Run, name, log, flagPath
		w.StallMin, w.MaxItemTokens, w.LoopRepeat, w.ItemTokens = r.Set.StallMin, r.Set.MaxItemTokens, r.Set.LoopRepeat, r.Item.Tokens
		go func() { w.Loop(done); close(finished) }()
	} else {
		close(finished)
	}

	// Runtime config overrides, passed by environment so the project's own files stay untouched.
	r.Docker.Cfg.OCConfig, r.Docker.Cfg.ClaudeSmall = engine.Overrides(r.Set.Engine, r.Set.SmallModel, r.Set.Headroom)
	if r.Set.Engine == engine.OpenCode && r.Set.Headroom {
		r.printf("  headroom: compressing context via local proxy (profile: coding)\n")
	}
	cmd := engine.Command(engine.Options{Engine: r.Set.Engine, Model: r.Set.Model, Headroom: r.Set.Headroom}, prompt)
	var text strings.Builder
	rc := r.Stream.Stream(func() execx.Cmd { c := r.Docker.Cfg.Cmd(cmd...); c.Stderr = os.Stderr; return c }(), func(line string) {
		fmt.Fprintln(logFile, line)
		text.WriteString(line + "\n")
		if e, ok := engine.ParseLine(line); ok {
			for _, l := range engine.ViewLines(e) {
				r.printf("%s\n", l)
			}
		}
		// the line is passed on first; then the gate records the request and holds if the next one would break a limit
		if r.Limiter != nil && r.Limiter.Limits.Any() {
			r.Limiter.Gate(line)
		}
	}).Code
	r.Docker.Cfg.OCConfig, r.Docker.Cfg.ClaudeSmall, r.Docker.Cfg.Name = "", "", ""
	stop()
	<-finished
	if b, _ := os.ReadFile(flagPath); len(strings.TrimSpace(string(b))) > 0 {
		msg := strings.TrimSpace(string(b))
		r.printf("\n  ✖ agent stopped by watchdog: %s\n", msg)
		r.LastWDMsg = msg
		if strings.HasPrefix(msg, "item token cap") {
			r.TokenCapHit = true
		}
		rc = 124
	}

	r.printf("\n")
	logText := text.String()
	var sTokens, sGraph int
	var sCost float64
	if logText != "" {
		r.printf("  tools used:\n")
		for _, l := range engine.ToolsUsed(logText) {
			r.printf("%s\n", l)
		}
		var step, turn float64
		var resultCost any
		for _, e := range engine.Events(logText) {
			switch engine.ToString(engine.Get(e, "type")) {
			case "step_finish":
				step += engine.Num(engine.Get(e, "part", "tokens", "total"))
			case "turn.completed":
				turn += engine.Num(engine.Get(e, "usage", "input_tokens")) + engine.Num(engine.Get(e, "usage", "output_tokens"))
			case "result":
				if c := engine.Get(e, "total_cost_usd"); c != nil {
					resultCost = c
				}
			}
		}
		if step > 0 {
			r.printf("  session tokens: %s\n", strconv.FormatFloat(step, 'f', -1, 64))
		}
		if turn > 0 {
			r.printf("  session tokens: %s\n", strconv.FormatFloat(turn, 'f', -1, 64))
		}
		if resultCost != nil {
			r.printf("  session cost: $%s\n", engine.ToString(resultCost))
		}
		m := engine.SessionMetrics(logText)
		sTokens, sGraph, sCost = m.Tokens, m.Graph, m.Cost
		if r.Set.Engine == engine.OpenCode && sCost > 0 {
			r.printf("  session cost: $%.4f\n", sCost)
		}
		plural := "ies"
		if sGraph == 1 {
			plural = "y"
		}
		r.printf("  graph: %d knowledge-graph quer%s\n", sGraph, plural)
	}
	r.SessionsRun++
	r.Item.Sessions++
	r.Item.Tokens += sTokens
	r.Item.Graph += sGraph
	r.Item.Cost = round4(r.Item.Cost + sCost)
	r.RunCost = round4(r.RunCost + sCost)
	return rc
}

func round4(x float64) float64 { return math.Round(x*10000) / 10000 }

// LastTranscript returns the text of the most recent session's log.
func (r *Runner) LastTranscript() string {
	b, _ := os.ReadFile(r.LastLog)
	return string(b)
}
