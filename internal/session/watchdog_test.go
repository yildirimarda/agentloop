package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yildirimarda/agentloop/internal/execx"
)

// runnerFunc lets a test answer docker calls.
type runnerFunc func(execx.Cmd) execx.Result

func (f runnerFunc) Run(c execx.Cmd) execx.Result { return f(c) }

// The flag file is the proof of a watchdog stop: it must not outlive a kill that did not happen.
func TestWatchdogKillFlagOnlyWhenTheKillWorked(t *testing.T) {
	flag := filepath.Join(t.TempDir(), "flag")
	w := &Watchdog{Name: "c", Flag: flag, Run: runnerFunc(func(c execx.Cmd) execx.Result {
		return execx.Result{Code: 1} // the container is already gone: docker kill fails
	})}
	w.kill("stalled")
	if _, err := os.Stat(flag); err == nil {
		t.Fatal("a failed kill left the flag, so a finished session would be read as a watchdog stop")
	}
	w.Run = runnerFunc(func(c execx.Cmd) execx.Result { return execx.Result{} })
	w.kill("stalled")
	if b, _ := os.ReadFile(flag); string(b) != "stalled\n" {
		t.Fatalf("flag %q", b)
	}
}
