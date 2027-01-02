package session

import (
	"testing"

	"github.com/yildirimarda/agentloop/internal/execx"
)

type panicStreamer struct{}

func (panicStreamer) Stream(execx.Cmd, func(string)) execx.Result { panic("ctrl+c unwinding") }

// A panic inside the engine run (Ctrl+C unwinding) must not leave the per-session container settings behind.
func TestOnceClearsTheContainerSettingsOnAPanic(t *testing.T) {
	r, _, _ := newRunner(t, "", 0)
	r.Set.Engine, r.Set.SmallModel = "claude", "haiku"
	r.Stream = panicStreamer{}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("the panic must propagate")
			}
		}()
		r.Once("x")
	}()
	c := r.Docker.Cfg
	if c.OCConfig != "" || c.ClaudeSmall != "" || c.Name != "" {
		t.Fatalf("left behind: %q %q %q", c.OCConfig, c.ClaudeSmall, c.Name)
	}
}
