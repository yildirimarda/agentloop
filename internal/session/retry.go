package session

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/engine"
)

// Retrier is run_agent: it runs a session and, when the session ended on a transient provider error
// (429, 5xx, timeout, or an opencode step cut off by its output limit), waits and runs the same
// prompt again on the same branch, prefixed with "you were cut off — look at what exists". A 429
// that outlasts the engine's own retries is the endpoint's hiccup, not the model's failure.
// RetryErr is a budget PER TASK (Tries is reset when a new task starts), so a 20-task run
// survives a hiccup in every one of them.
type Retrier struct {
	RetryErr, RetryWait int                     // RETRY_ERR (0 = off), RETRY_WAIT seconds before the first retry; it doubles each time
	Tries               int                     // retries spent on the current task
	Base                string                  // the default branch, for the retry prompt
	Once                func(prompt string) int // one session: its exit code
	LastLog             func() string           // transcript of the session that just ran
	Rebase              func()                  // rebase_if_pr_merged: the PR may have merged while we waited
	Sleep               func(time.Duration)
	ClockIn             func(secs int64) string
	Out                 func(string)
}

func (r *Retrier) out(s string) {
	if r.Out != nil {
		r.Out(s)
	}
}

// ErrorRetryPrompt is prompt_error_retry: the note put in front of the unchanged task text.
func ErrorRetryPrompt(code, msg, base string) string {
	if code == "" {
		code = "error"
	}
	if msg == "" {
		msg = "no message"
	}
	extra := ""
	if code == "length" {
		extra = "\nYour last step ran out of output tokens, almost all of it spent thinking. Keep\nyour reasoning short this time and ACT: make the next tool call instead of\ndeliberating at length."
	}
	return fmt.Sprintf(`NOTE: your previous session was cut off by a temporary provider error
(%s: %s) — nothing you did. The work so far is on
this branch, uncommitted changes included. Before anything else look at what
exists:  git status ; git log --oneline origin/%s..HEAD ; git diff .
Continue from there and do not redo finished work. If nothing was done yet,
start the task from the beginning. Stay on this branch and finish the whole
task below, including the commit, the push and the pull request.%s

The task (unchanged):

`, code, msg, base, extra)
}

// WaitSeconds is how long retry number tries waits: RETRY_WAIT doubled each time, a retry-after
// header that asks for more wins, "length" is not a provider limit (5 s), 15 minutes at most.
func WaitSeconds(tries, retryWait int, retryAfter float64, code string) int {
	if tries > 20 { // the wait is capped at 15 minutes anyway; a shift that large would overflow
		tries = 20
	}
	if retryWait > 900 {
		retryWait = 900
	}
	secs := retryWait * (1 << (tries - 1))
	if retryAfter >= 0 && retryAfter < 1e6 { // NaN and Inf fail both tests
		if ra := int(math.Ceil(retryAfter)); ra > secs {
			secs = ra
		}
	}
	if code == "length" {
		secs = 5
	}
	if secs > 900 {
		secs = 900
	}
	return secs
}

func cut(s string, n int) string { return engine.Slice(s, 0, n) }

// Run runs the session and its retries and returns the exit code of the last session.
func (r *Retrier) Run(original string) int {
	prompt := original
	sleep := r.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	for {
		rc := r.Once(prompt)
		if r.RetryErr <= 0 {
			return rc
		}
		code, msg, ra, ok := engine.TransientError(r.LastLog())
		if !ok {
			return rc
		}
		if r.Tries >= r.RetryErr {
			r.out(fmt.Sprintf("  ✖ provider error again (%s: %s) — the %d retries for this task are used up", code, cut(msg, 100), r.RetryErr))
			return rc
		}
		r.Tries++
		secs := WaitSeconds(r.Tries, r.RetryWait, ra, code)
		until := ""
		if r.ClockIn != nil {
			until = r.ClockIn(int64(secs))
		}
		r.out(fmt.Sprintf("  ⏸ session cut off (%s: %s) — retry %d/%d for this task in %ds (until %s)", code, cut(msg, 100), r.Tries, r.RetryErr, secs, until))
		for left := secs; left > 0; {
			step := left
			if step > 20 {
				step = 20
			}
			sleep(time.Duration(step) * time.Second)
			left -= step
		}
		if r.Rebase != nil {
			r.Rebase()
		}
		// $(...) in bash drops the trailing newlines of the note, then one newline joins it to the task
		prompt = strings.TrimRight(ErrorRetryPrompt(code, msg, r.Base), "\n") + "\n" + original
	}
}
