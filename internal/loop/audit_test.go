package loop

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/flow"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/session"
)

func auditLoop(t *testing.T, failAddLabel bool) (*Loop, *execx.Fake, *bytes.Buffer) {
	dir := t.TempDir()
	exec.Command("git", "-C", dir, "init", "-q").Run()
	f := &execx.Fake{}
	f.Handler = func(c execx.Cmd) execx.Result {
		call := strings.Join(c.Args, " ")
		switch {
		case strings.Contains(call, "--json labels"):
			return execx.Result{Stdout: "automated\n"}
		case failAddLabel && strings.Contains(call, "--add-label plan"):
			return execx.Result{Code: 1}
		}
		return execx.Result{}
	}
	d := &dockerx.Docker{Run: f, Cfg: dockerx.Config{Image: "agent", RepoDir: dir, RunID: "1"}}
	var out bytes.Buffer
	gh := &ghx.Client{D: d}
	l := &Loop{D: d, GH: gh, Out: &out, Sess: &session.Runner{},
		PR: &flow.PR{GH: gh, D: d, Run: f, Dir: dir, Info: func(string) {}, Base: "main"}}
	return l, f, &out
}

func TestHoldPlanPRDisarmsThenLabelsPlan(t *testing.T) {
	l, f, out := auditLoop(t, false)
	l.holdPlanPR("7")
	joined := strings.Join(f.Lines(), "\n")
	a, b, c := strings.Index(joined, "--remove-label automated"), strings.Index(joined, "--disable-auto"), strings.Index(joined, "--add-label plan")
	if a < 0 || b < a || c < b {
		t.Fatalf("order: disarm (label, auto-merge) then plan:\n%s", joined)
	}
	if out.Len() != 0 {
		t.Fatalf("no warning expected: %q", out.String())
	}
}

func TestHoldPlanPRWarnsWhenThePlanLabelIsMissing(t *testing.T) {
	l, _, out := auditLoop(t, true)
	l.holdPlanPR("7")
	if !strings.Contains(out.String(), "could not label plan PR #7 'plan'") {
		t.Fatalf("%q", out.String())
	}
}

// Keys the run started with survive the routing of an item; (the case of a key read for the routed engine
// needs a secrets.Store and is not covered here).
func TestRouteRestoreKeepsTheKeysTheRunStartedWith(t *testing.T) {
	l, _, _ := auditLoop(t, false)
	l.D.Cfg.AnthropicKey = "a-key"
	l.C.Engine = "opencode"
	l.Sess.Set.Engine = "opencode"
	if err := l.RouteApply([]string{"engine: claude"}); err != nil {
		t.Fatal(err)
	}
	if l.C.Engine != "claude" {
		t.Fatalf("engine %q", l.C.Engine)
	}
	l.RouteRestore()
	if l.C.Engine != "opencode" || l.D.Cfg.AnthropicKey != "a-key" {
		t.Fatalf("engine %q key %q", l.C.Engine, l.D.Cfg.AnthropicKey)
	}
}
