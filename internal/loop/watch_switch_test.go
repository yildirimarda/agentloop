package loop

import (
	"strings"
	"testing"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/gitx"
)

// A failed switch back to the base branch must stop --watch-issues: the next run.sh would be the one of
// whatever branch the session left checked out.
func TestWatchIssuesStopsWhenTheSwitchBackFails(t *testing.T) {
	t.Chdir(t.TempDir())
	l, f, _ := auditLoop(t, false)
	runs := 0
	f.Handler = func(c execx.Cmd) execx.Result {
		call := c.Name + " " + strings.Join(c.Args, " ")
		switch {
		case strings.Contains(call, "issues?state=open"):
			return execx.Result{Stdout: "5\tOWNER\tme\n"}
		case c.Name == "bash":
			runs++
		case c.Name == "git" && strings.Contains(call, "switch"):
			return execx.Result{Code: 1}
		}
		return execx.Result{}
	}
	d := &dockerx.Docker{Run: f, Cfg: dockerx.Config{Image: "agent", RepoDir: t.TempDir(), RunID: "1"}}
	l.D = d
	l.GH = &ghx.Client{D: d}
	l.Repo = &gitx.Repo{Run: f, Dir: t.TempDir(), Base: "main"}
	l.C.Base, l.C.StopFile, l.C.WatchMin = "main", "logs/.stop", 1
	if code := l.WatchIssues("bot", nil); code == 0 {
		t.Fatal("the watch went on after a failed switch")
	}
	if runs != 1 {
		t.Fatalf("runs = %d", runs)
	}
}
