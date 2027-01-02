package ghx

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/safefs"
)

// Exit codes of WaitForMerge, as in run.sh.
const (
	Merged      = 0
	TimedOut    = 1
	Closed      = 2
	CIFailed    = 3
	NeedsUpdate = 4 // conflicts with, or is stuck behind, the base branch
)

// MergeStateHint says in words what a mergeStateStatus means (mergestate_hint).
func MergeStateHint(mss, base string) string {
	switch mss {
	case "BLOCKED":
		return "blocked by branch protection — a required check never reported, or a review is required"
	case "BEHIND":
		return "behind " + base + " (branch protection wants it up to date)"
	case "DIRTY":
		return "conflicts with " + base
	case "UNSTABLE":
		return "a non-required check is failing"
	case "DRAFT":
		return "the PR is a draft"
	case "HAS_HOOKS", "CLEAN":
		return "mergeable — GitHub simply had not merged it yet (is auto-merge on? did the automated label stay?)"
	}
	if mss == "" {
		mss = "no answer"
	}
	return "GitHub could not say (" + mss + ")"
}

// Env is what waiting needs from the outside: a clock, a way to sleep, a place to print.
type Env struct {
	Now   func() time.Time
	Sleep func(time.Duration)
	Info  func(string) // one line of progress, already without the two-space indent
	Base  string       // the default branch, for the messages
}

func (e *Env) defaults() {
	if e.Now == nil {
		e.Now = time.Now
	}
	if e.Sleep == nil {
		e.Sleep = time.Sleep
	}
	if e.Info == nil {
		e.Info = func(string) {}
	}
}

// Waiter polls a PR until it merges, CI fails, or the time is up. No agent turns, no tokens:
// containerized gh calls only. The CI verdict comes from the Actions API (workflow runs of the
// head commit), not from check runs, which a fine-grained token cannot read.
type Waiter struct {
	C          *Client
	Env        Env
	TimeoutMin int
	RerunDone  map[string]bool // runs already re-run once; kept across calls like RERUN_DONE
	Out        func(string)    // the "> waiting" line (stdout in bash)
}

// Wait returns the exit code and, for everything but a merge, why it ended.
func (w *Waiter) Wait(pr string) (code int, why string) {
	w.Env.defaults()
	if w.RerunDone == nil {
		w.RerunDone = map[string]bool{}
	}
	deadline := w.Env.Now().Add(time.Duration(w.TimeoutMin) * time.Minute)
	var firstFail time.Time
	told, behind := false, 0
	lastMss, pendNames, failNames := "", "", ""
	if w.Out != nil {
		w.Out(fmt.Sprintf("> waiting for PR #%s to merge (timeout %dm)", pr, w.TimeoutMin))
	}
	for first := true; first || w.Env.Now().Before(deadline); first = false { // at least one look, even with a zero timeout
		v := w.C.View(pr)
		state := v.State
		if state == "" {
			state = "UNKNOWN"
		}
		switch state {
		case "MERGED":
			w.Env.Info("merged")
			return Merged, ""
		case "CLOSED":
			w.Env.Info("PR was closed without merging")
			return Closed, "the PR was closed without merging"
		}
		lastMss = v.MergeState
		if v.MergeState == "DIRTY" || v.Mergeable == "CONFLICTING" {
			w.Env.Info(fmt.Sprintf("PR #%s conflicts with %s", pr, w.Env.Base))
			return NeedsUpdate, "it conflicts with " + w.Env.Base
		}
		if v.MergeState == "BEHIND" {
			behind++
			if behind >= 3 {
				w.Env.Info(fmt.Sprintf("PR #%s is behind %s and cannot merge until it is up to date", pr, w.Env.Base))
				return NeedsUpdate, "it is behind " + w.Env.Base
			}
		} else {
			behind = 0
		}
		pendNames, failNames = "", ""
		if v.Head != "" {
			fails, pending := 0, 0
			for _, r := range w.C.Runs(v.Head) {
				if r.Status != "completed" {
					pending++
					pendNames += " " + r.Name
					continue
				}
				switch r.Conclusion {
				case "failure", "timed_out", "startup_failure", "stale", "action_required": // the last needs a human to approve the run: waiting would only burn the timeout
					fails++
					failNames += " " + r.Name
				case "cancelled":
					// GitHub sometimes cancels runs on its own. Re-run each once.
					if !w.RerunDone[r.ID] {
						w.RerunDone[r.ID] = true
						if w.C.Rerun(r.ID) {
							w.Env.Info(fmt.Sprintf("run %s (%s) was cancelled — re-running it", r.ID, r.Name))
							pending++
						} else {
							fails++
						}
					} else {
						fails++
					}
				}
			}
			// A failure is only reported once every other check has finished (or 15 minutes
			// passed), so the agent gets the logs of ALL failed jobs.
			if fails == 0 && !firstFail.IsZero() { // a re-run turned it green: the 15 minutes start over with the next failure
				firstFail, told = time.Time{}, false
			}
			if fails > 0 {
				if firstFail.IsZero() {
					firstFail = w.Env.Now()
				}
				if pending == 0 || w.Env.Now().Sub(firstFail) > 900*time.Second {
					w.Env.Info(fmt.Sprintf("CI failed on PR #%s (failed runs: %d, still running: %d)", pr, fails, pending))
					return CIFailed, ""
				}
				if !told {
					w.Env.Info("a check failed — waiting for the remaining checks to finish")
					told = true
				}
			}
		}
		w.Env.Sleep(20 * time.Second)
	}
	mss := lastMss
	if mss == "" {
		mss = "unknown"
	}
	why = fmt.Sprintf("timed out after %dm — merge state: %s (%s)", w.TimeoutMin, mss, MergeStateHint(lastMss, w.Env.Base))
	if pendNames != "" {
		why += "; still running:" + pendNames
	}
	if failNames != "" {
		why += "; failed:" + failNames
	}
	w.Env.Info(fmt.Sprintf("timed out waiting for PR #%s — %s", pr, why))
	return TimedOut, why
}

var (
	logPrefix = regexp.MustCompile(`^[0-9T:.-]+Z `)
)

// CleanJobLog is _clean_job_log: it drops the "job<TAB>step<TAB>timestamp" prefix that
// `gh run view --log-failed` adds, stops at "Post job cleanup." and keeps the last 60 lines.
func CleanJobLog(raw string) string {
	var out []string
	if raw != "" {
		for _, l := range strings.Split(strings.TrimSuffix(raw, "\n"), "\n") {
			line := l
			if f := strings.Split(l, "\t"); len(f) >= 3 {
				line = strings.Join(f[2:], "\t")
			}
			line = logPrefix.ReplaceAllString(line, "")
			if strings.HasPrefix(line, "Post job cleanup.") {
				break
			}
			out = append(out, line)
		}
	}
	if len(out) > 60 {
		out = out[len(out)-60:]
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, "\n") + "\n"
}

// CILog gathers the log of the failing jobs of a PR's head commit.
type CILog struct {
	C     *Client
	Env   Env
	Dir   string // where the trace file goes; "" = logs
	Trace *os.File
}

func (l *CILog) trace(format string, a ...any) {
	if l.Trace != nil {
		fmt.Fprintf(l.Trace, format+"\n", a...)
	}
}

func (l *CILog) once(pr string) string {
	var b strings.Builder
	head := l.C.HeadSHA(pr)
	l.trace("head=%s", head)
	if head == "" {
		l.trace("no head sha for PR #%s", pr)
		return ""
	}
	runs := lines(l.C.out("api", "repos/{owner}/{repo}/actions/runs?head_sha="+head+"&per_page=30", "--jq",
		`.workflow_runs[] | select(.name != "automerge") | select(.conclusion=="failure" or .conclusion=="timed_out" or .conclusion=="cancelled") | [.id, .name] | @tsv`))
	shown := strings.Join(runs, "\n")
	if shown == "" {
		shown = "<none>"
	}
	l.trace("failed runs: %s", shown)
	n := 0
	for _, r := range runs {
		f := strings.SplitN(r, "\t", 2)
		rid, rname := f[0], ""
		if len(f) > 1 {
			rname = f[1]
		}
		if rid == "" {
			continue
		}
		jobs := lines(l.C.out("run", "view", rid, "--json", "jobs", "--jq",
			`.jobs[] | select(.conclusion=="failure" or .conclusion=="timed_out") | [.databaseId, .name] | @tsv`))
		js := strings.Join(jobs, "\n")
		if js == "" {
			js = "<none>"
		}
		l.trace("run %s jobs: %s", rid, js)
		if len(jobs) == 0 {
			fmt.Fprintf(&b, "### workflow \"%s\" (run %s) did not finish — no failed job recorded (cancelled/timed out)\n", rname, rid)
			continue
		}
		for _, j := range jobs {
			jf := strings.SplitN(j, "\t", 2)
			jid, jname := jf[0], ""
			if len(jf) > 1 {
				jname = jf[1]
			}
			if jid == "" {
				continue
			}
			n++
			if n > 4 {
				break
			}
			fmt.Fprintf(&b, "### FAILED JOB: %s / %s\n", rname, jname)
			out := ""
			for k := 1; k <= 3; k++ { // log archives lag behind the failure conclusion
				s, _ := l.C.gh("run", "view", "--job", jid, "--log-failed")
				out = CleanJobLog(s)
				if out != "" {
					break
				}
				l.trace("job %s: log empty on try %d", jid, k)
				l.Env.Sleep(10 * time.Second)
			}
			if out == "" {
				out = "<log not available yet>\n"
			}
			b.WriteString(out)
		}
	}
	return b.String()
}

// Failing is ci_fail_log: the failing-CI log of a PR, tried up to three times (GitHub's run and
// job lists can lag the failure by seconds), with a trace in logs/<ts>-cifail.txt. The status
// line goes to status; the return value is the log itself.
func (l *CILog) Failing(pr string, status func(string)) string {
	l.Env.defaults()
	dir := l.Dir
	if dir == "" {
		dir = "logs"
	}
	_ = os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, l.Env.Now().Format("20060102-150405")+"-cifail.txt")
	f, err := safefs.Create(path)
	if err == nil {
		defer f.Close()
		l.Trace = f
	}
	out := ""
	for attempt := 1; attempt <= 3; attempt++ {
		out = strings.TrimRight(l.once(pr), "\n")
		if out != "" {
			break
		}
		l.trace("attempt %d: empty result", attempt)
		l.Env.Sleep(15 * time.Second)
	}
	if status != nil {
		if out != "" {
			status(fmt.Sprintf("CI log captured: %d lines (trace: %s)", strings.Count(out, "\n")+1, path))
		} else {
			status(fmt.Sprintf("CI log EMPTY after 3 tries — see %s", path))
		}
	}
	return out
}
