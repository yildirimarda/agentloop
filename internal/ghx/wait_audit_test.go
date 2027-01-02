package ghx

import (
	"strings"
	"testing"
	"time"
)

// Conclusions that will never turn green by waiting (a human must approve the run, it never started, it
// went stale) are failures: the wait must report CIFailed at once, not run into the timeout.
func TestWaitTreatsStartupFailureStaleAndActionRequiredAsFailures(t *testing.T) {
	for _, concl := range []string{"startup_failure", "stale", "action_required"} {
		t.Run(concl, func(t *testing.T) {
			c, _ := newClient(func(call string) (string, int) {
				switch {
				case strings.HasPrefix(call, "pr view"):
					return "OPEN BLOCKED MERGEABLE sha1\n", 0
				case strings.HasPrefix(call, "api repos/{owner}/{repo}/actions/runs"):
					return "1\tci\tcompleted\t" + concl + "\n", 0
				}
				return "", 0
			})
			cl := &clock{time.Unix(1000, 0)}
			var info []string
			code, _ := waiter(c, cl, &info).Wait("7")
			if code != CIFailed {
				t.Fatalf("code %d info %v", code, info)
			}
			if cl.t.Sub(time.Unix(1000, 0)) >= 5*time.Minute {
				t.Fatalf("ran into the timeout: %v", info)
			}
		})
	}
}
