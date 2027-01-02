package flow

import (
	"strings"
	"testing"

	"github.com/yildirimarda/agentloop/internal/execx"
)

// failCalls makes every gh call containing one of the parts exit 1 (the rest is answered as before).
func failCalls(p *PR, parts ...string) {
	f := p.Run.(*execx.Fake)
	inner := f.Handler
	f.Handler = func(c execx.Cmd) execx.Result {
		if c.Name != "git" {
			call := strings.Join(c.Args, " ")
			for _, s := range parts {
				if strings.Contains(call, s) {
					return execx.Result{Code: 1}
				}
			}
		}
		return inner(c)
	}
}

// When the automated label cannot be taken off, the PR is labelled blocked (automerge skips it), and the
// auto-merge is disabled all the same.
func TestDisarmLabelsBlockedWhenTheLabelWillNotComeOff(t *testing.T) {
	st := &ghState{labels: []string{"automated"}}
	p, infos := newPR(t, st)
	failCalls(p, "--remove-label")
	p.Disarm("7")
	joined := strings.Join(p.Run.(*execx.Fake).Lines(), "\n") // the failing calls never reach st.calls
	if n := strings.Count(joined, "--remove-label automated"); n != 3 {
		t.Fatalf("the removal is tried 3 times, got %d:\n%s", n, joined)
	}
	if !strings.Contains(joined, "pr edit 7 --add-label blocked") || !strings.Contains(joined, "pr merge 7 --disable-auto") {
		t.Fatalf("%s", joined)
	}
	if len(*infos) != 1 || !strings.Contains((*infos)[0], "labelled 'blocked'") {
		t.Fatalf("%v", *infos)
	}
}

func TestDisarmDoesNotBlockWhenTheRemovalWorks(t *testing.T) {
	st := &ghState{labels: []string{"automated"}}
	p, _ := newPR(t, st)
	p.Disarm("7")
	if strings.Contains(strings.Join(st.calls, "\n"), "--add-label blocked") {
		t.Fatal("blocked is only the fallback")
	}
}

// A plan PR is merged by a human: a session may have armed auto-merge, so it is switched off.
func TestEnsureAutomergeLabelDisablesAutoMergeOnAPlanPR(t *testing.T) {
	st := &ghState{labels: []string{"plan", "automated"}, title: "feat: ok", body: "b"}
	p, _ := newPR(t, st)
	if p.EnsureAutomergeLabel("7") || p.Flag != "plan" {
		t.Fatalf("flag %q", p.Flag)
	}
	if !strings.Contains(strings.Join(st.calls, "\n"), "pr merge 7 --disable-auto") {
		t.Fatalf("%v", st.calls)
	}
}

// HUMAN_PATHS is matched like a case-insensitive checkout sees the files.
func TestHumanPathsMatchCaseInsensitively(t *testing.T) {
	st := &ghState{files: "1\t0\tmakefile\n"}
	p, _ := newPR(t, st)
	p.HumanPaths = "Makefile"
	if !p.RiskHold("7") || !strings.Contains(p.HoldWhy, "makefile") || !strings.Contains(p.HoldWhy, "HUMAN_PATHS") {
		t.Fatalf("held %q", p.HoldWhy)
	}
}
