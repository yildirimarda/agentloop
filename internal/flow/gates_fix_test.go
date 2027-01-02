package flow

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
)

// origin/<base> is a ref the session can rewrite to its own head: the host gate fetches it again first.
func TestHostVerifyGateRefreshesTheBaseRef(t *testing.T) {
	e := newGates(t)
	e.g.HostCmd = "xcodebuild test"
	ran := 0
	e.host.Handler = func(execx.Cmd) execx.Result { ran++; return execx.Result{} }
	sh(t, e.dir, "git", "switch", "-q", "-c", "agent/x")
	os.WriteFile(filepath.Join(e.dir, "run.sh"), []byte("echo planted\n"), 0o755)
	sh(t, e.dir, "git", "add", "-A")
	sh(t, e.dir, "git", "commit", "-q", "-m", "evil")
	sh(t, e.dir, "git", "update-ref", "refs/remotes/origin/main", "HEAD") // the session's rewrite
	e.g.HostVerifyGate()
	if ran != 0 {
		t.Fatalf("the host command ran against a forged origin/main: %v", e.infos)
	}
	if !strings.Contains(strings.Join(e.infos, "\n"), "run.sh") {
		t.Fatalf("%v", e.infos)
	}
}

func TestHostVerifyGateSkipsWhenTheBaseCannotBeRefreshed(t *testing.T) {
	e := newGates(t)
	e.g.HostCmd = "xcodebuild test"
	ran := 0
	e.host.Handler = func(execx.Cmd) execx.Result { ran++; return execx.Result{} }
	sh(t, e.dir, "git", "remote", "set-url", "origin", filepath.Join(t.TempDir(), "missing.git"))
	e.g.HostVerifyGate()
	if ran != 0 || !strings.Contains(strings.Join(e.infos, "\n"), "could not be refreshed") {
		t.Fatalf("ran=%d %v", ran, e.infos)
	}
}

// A fix or conflict session must not run while the PR is armed, and the PR is armed again afterwards only
// when it is not held.
func TestCIFixSessionRunsDisarmedAndRearmsAfterwards(t *testing.T) {
	e := newGates(t)
	prSetup(t, e)
	var order []string
	e.g.Disarm = func(pr string) { order = append(order, "disarm") }
	e.g.Rearm = func(pr string) bool { order = append(order, "rearm"); return true }
	e.g.Recheck = func(pr string) bool { order = append(order, "recheck"); return false }
	codes := []int{ghx.CIFailed, ghx.Merged}
	e.g.Wait = func(pr string) (int, string) {
		order = append(order, "wait")
		c := codes[0]
		codes = codes[1:]
		return c, ""
	}
	e.g.FailLog = func(string) string { return "log" }
	e.onAgent = func() {
		order = append(order, "session")
		os.WriteFile(filepath.Join(e.dir, "fix.txt"), []byte("fix\n"), 0o644)
		sh(t, e.dir, "git", "add", "-A")
		sh(t, e.dir, "git", "commit", "-q", "-m", "fix: ci")
	}
	e.g.AwaitMergeAndAutofix("7", "x")
	if got := strings.Join(order, ","); got != "wait,disarm,session,recheck,rearm,wait" || e.g.AwaitRC != ghx.Merged {
		t.Fatalf("%s rc=%d", got, e.g.AwaitRC)
	}
}

func TestCIFixStaysDisarmedWhenRearmRefuses(t *testing.T) {
	e := newGates(t)
	prSetup(t, e)
	waits := 0
	e.g.Disarm = func(string) {}
	e.g.Rearm = func(string) bool { return false } // held or blocked
	e.g.Wait = func(string) (int, string) { waits++; return ghx.CIFailed, "" }
	e.g.FailLog = func(string) string { return "log" }
	e.g.CIRetries = 3
	e.onAgent = func() {
		os.WriteFile(filepath.Join(e.dir, "fix.txt"), []byte("fix\n"), 0o644)
		sh(t, e.dir, "git", "add", "-A")
		sh(t, e.dir, "git", "commit", "-q", "-m", "fix: ci")
	}
	e.g.AwaitMergeAndAutofix("7", "x")
	if waits != 1 || e.g.AwaitRC != ghx.TimedOut {
		t.Fatalf("waits=%d rc=%d", waits, e.g.AwaitRC)
	}
}
