package flow

import (
	"fmt"
	"strings"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/gitx"
	"github.com/yildirimarda/agentloop/internal/prompts"
)

// Rule is the horizontal line of the terminal output.
const Rule = "────────────────────────────────────────────────────────"

// tail120 is `tail -n 120 | cut -c1-400`: the last 120 lines, each cut to 400 characters.
func tail120(s string) string {
	s = strings.TrimRight(s, "\n")
	if s == "" {
		return ""
	}
	ls := strings.Split(s, "\n")
	if len(ls) > 120 {
		ls = ls[len(ls)-120:]
	}
	for i, l := range ls {
		if r := []rune(l); len(r) > 400 {
			ls[i] = string(r[:400])
		}
	}
	return strings.Join(ls, "\n")
}

// Gates are the local checks after a session — the Docker gate (VERIFY_CMD), the item's own gate
// (its verify: line) and the host gate (HOST_VERIFY_CMD, outside Docker) — each with ONE fix session
// before CI decides, plus the second-model review and the waiting for the merge.
type Gates struct {
	D         *dockerx.Docker
	Host      execx.Runner // runs HOST_VERIFY_CMD outside Docker
	HostDir   string
	GH        *ghx.Client
	Repo      *gitx.Repo
	Info      func(string)
	Out       func(string)
	Base      string
	VerifyCmd string
	HostCmd   string
	ReviewMdl string
	CIRetries int
	// RunAgent runs a session on a prompt (with the provider-error retries) and returns its exit code.
	RunAgent func(prompt string) int
	// Recheck re-applies the risk policy to a PR a fix session pushed to; true = held (the label is gone).
	Recheck func(pr string) bool
	// Disarm takes the automated label and auto-merge off a PR before a fix or conflict session runs on it,
	// and Rearm puts them back once the session is through and the PR is not held (false = not armed: held or
	// blocked). Without the disarm GitHub would merge whatever the session pushes as soon as CI is green,
	// before the host has looked at it. Both nil in tests that do not care.
	Disarm func(pr string)
	Rearm  func(pr string) bool
	// Check unwinds the run when it was interrupted (nil in tests).
	Check func()
	// EscalateOn and EscalateOff bracket a fix session: it runs on the stronger model.
	EscalateOn, EscalateOff func()
	Skills                  prompts.Skills
	// SetModel swaps the model for a session (the review) and returns what to restore.
	SetModel func(model string) (restore func())
	// Wait is wait_for_merge; FailLog is ci_fail_log.
	Wait    func(pr string) (code int, why string)
	FailLog func(pr string) string

	VerifyFailed, ItemVerifyFailed, HostVerifyFailed bool
	HostVerifySkipped                                bool // the host command was not run again: a fix session changed a file the host runs
	AwaitRC, AwaitFixes, AwaitSyncs                  int
	disarmed                                         bool // the PR was disarmed for the running fix or conflict session
}

func (g *Gates) info(s string) {
	if g.Info != nil {
		g.Info(s)
	}
}
func (g *Gates) out(s string) {
	if g.Out != nil {
		g.Out(s)
	}
}
func (g *Gates) fix(prompt string) {
	if g.EscalateOn != nil {
		g.EscalateOn()
	}
	g.RunAgent(prompt)
	if g.EscalateOff != nil {
		g.EscalateOff()
	}
}

// PushAfterFix pushes the commit a fix session made to the open PR: a fix session commits but the
// loop, not the model, carries it to GitHub. Nothing happens when there is no PR yet.
func (g *Gates) PushAfterFix() {
	br := g.Repo.CurrentBranch()
	if br == "" || br == "HEAD" || br == g.Base {
		return
	}
	remote := g.GH.RemoteHead(br)
	if remote == "" {
		return // never pushed, so there is no PR to carry the fix
	}
	head := strings.TrimSpace(g.Repo.Git("rev-parse", "HEAD").Stdout)
	if head == "" || remote == head {
		return
	}
	if _, ok := g.GH.CurrentPR(); !ok {
		return
	}
	if g.D.InContainer("git", "push", "--quiet", "origin", "HEAD").OK() {
		g.info("pushed the fix session's commit to the open pull request")
	} else {
		g.info(fmt.Sprintf("could not push the fix session's commit on %s — push it by hand", br))
	}
}

// gate runs one check command and, when it fails, one fix session. label is "verify", "item verify" or
// "host verify"; run executes the command; promptFor builds the fix prompt from the failing output.
func (g *Gates) gate(label, cmd, failedNote string, run func(string) execx.Result, promptFor func(out string) string) (failed bool) {
	fixes := 0
	for {
		g.check()
		g.info(label + ": " + cmd)
		r := run(cmd)
		if r.OK() {
			g.info(label + ": passed")
			return false
		}
		out := tail120(r.Stdout)
		if fixes >= 1 {
			g.info(label + ": still failing after the fix session — " + failedNote)
			return true
		}
		fixes = 1
		g.out("")
		g.out(Rule)
		g.out(fmt.Sprintf("%s failed (exit %d) — one local fix session", label, r.Code))
		g.out(Rule)
		if out == "" {
			out = "<no output>"
		}
		g.fix(promptFor(out))
		g.PushAfterFix()
	}
}

// VerifyGate is verify_gate: VERIFY_CMD in the container; one fix session when it is red.
func (g *Gates) VerifyGate(item string) {
	g.VerifyFailed = false
	if g.VerifyCmd == "" {
		return
	}
	g.VerifyFailed = g.gate("verify", g.VerifyCmd, "CI will decide",
		func(c string) execx.Result { return g.D.InContainerCombined("bash", "-lc", c) },
		func(out string) string { return prompts.VerifyFix(g.Base, item, g.VerifyCmd, out) })
}

// ItemVerifyGate is item_verify_gate: the item's own verify: command; skipped while the project gate is red.
func (g *Gates) ItemVerifyGate(item, cmd string) {
	g.ItemVerifyFailed = false
	if cmd == "" {
		return
	}
	if g.VerifyFailed {
		g.info("item verify: skipped (the project gate is red)")
		return
	}
	g.ItemVerifyFailed = g.gate("item verify", cmd, "flagging the PR blocked",
		func(c string) execx.Result { return g.D.InContainerCombined("bash", "-lc", c) },
		func(out string) string { return prompts.ItemVerifyFix(g.Base, item, cmd, out) })
}

// HostVerifyGate is host_verify_gate: HOST_VERIFY_CMD on the host, after the Docker gate is green.
func (g *Gates) HostVerifyGate() {
	g.HostVerifyFailed, g.HostVerifySkipped = false, false
	if g.HostCmd == "" {
		return
	}
	if g.VerifyFailed {
		g.info("host verify: skipped (the Docker gate is red)")
		return
	}
	// The host runs this command on the session's working tree. When the session changed a file the host
	// itself runs (the wrapper script, the shim, ...), that code must not run before a human has looked: the
	// PR is held for review anyway (the trusted-path hold), so the host gate is skipped. The check is made
	// before every run, not only the first: the fix session that follows a red run can commit such a file too.
	// origin/<base> is a ref under .git that a session can rewrite: it is fetched again (in the container, as
	// elsewhere) before every comparison, and a failed fetch counts as "changed" (fail closed).
	trustedChanged := func() []string {
		if g.D != nil && !g.D.InContainer("git", "fetch", "-q", "origin", g.Base).OK() {
			return []string{"(origin/" + g.Base + " could not be refreshed)"}
		}
		args := append([]string{"diff", "--name-only", "origin/" + g.Base, "--"}, gitx.TrustedPaths...)
		return strings.Fields(strings.TrimSpace(g.Repo.Git(args...).Stdout))
	}
	if changed := trustedChanged(); len(changed) > 0 {
		g.info("host verify: skipped — this session changed " + strings.Join(changed, " ") + ", files the host runs; the PR is held for review")
		return
	}
	first := true
	g.HostVerifyFailed = g.gate("host verify", g.HostCmd, "flagging the PR blocked",
		func(c string) execx.Result {
			if !first {
				if changed := trustedChanged(); len(changed) > 0 {
					g.info("host verify: not run again — the fix session changed " + strings.Join(changed, " ") + ", files the host runs; the PR is held for review")
					g.HostVerifySkipped = true
					return execx.Result{Code: 1}
				}
			}
			first = false
			return g.Host.Run(execx.Cmd{Name: "bash", Args: []string{"-lc", c}, Dir: g.HostDir, Merge: true})
		},
		func(out string) string { return prompts.HostVerifyFix(g.Base, g.HostCmd, out) })
}

// ReviewSession is review_session: a second model reviews the PR before it can auto-merge.
func (g *Gates) ReviewSession(pr, desc string) {
	if g.ReviewMdl == "" {
		return
	}
	g.out("")
	g.out(Rule)
	g.out(fmt.Sprintf("review of PR #%s by %s", pr, g.ReviewMdl))
	g.out(Rule)
	restore := g.SetModel(g.ReviewMdl)
	g.RunAgent(prompts.PRReview(g.Base, desc, pr))
	restore()
}

// SyncPRBranch brings a PR's branch up to date with the base branch. It tries the merge itself first —
// most of the time the base merely moved and nothing conflicts, so no model is needed. Only a real
// conflict goes to a session, which finds the merge in progress and just has to resolve it. It returns
// true when the branch contains the base branch and is pushed.
func (g *Gates) SyncPRBranch(pr, desc string) bool {
	fb := g.GH.HeadRef(pr)
	if !g.Repo.SwitchBranch(fb) {
		g.out("  could not switch to the PR branch — leaving it to you.")
		return false
	}
	if !g.D.InContainer("git", "fetch", "-q", "origin", g.Base).OK() {
		g.out(fmt.Sprintf("  could not fetch origin/%s — leaving it to you.", g.Base))
		return false
	}
	if g.Repo.Git("merge", "--no-edit", "-q", "origin/"+g.Base).OK() {
		if g.D.InContainer("git", "push", "-q", "origin", "HEAD").OK() {
			g.info(fmt.Sprintf("merged origin/%s into %s without conflicts and pushed (no agent needed)", g.Base, fb))
			return true
		}
		g.out("  merged cleanly but the push failed — leaving it to you.")
		return false
	}
	unmerged := strings.TrimRight(g.Repo.Git("diff", "--name-only", "--diff-filter=U").Stdout, "\n")
	if unmerged == "" {
		g.Repo.Git("merge", "--abort")
		g.out("  the merge failed without conflicts to resolve — leaving it to you.")
		return false
	}
	var indented []string
	for _, l := range strings.Split(unmerged, "\n") {
		indented = append(indented, "    "+l)
	}
	conflicts := strings.Join(indented, "\n")
	g.info("conflicts with " + g.Base + " in:")
	g.out(conflicts)
	g.disarm(pr)
	g.fix(prompts.Conflict(g.Skills, g.Base, desc, pr, conflicts))
	if g.Repo.Git("rev-parse", "-q", "--verify", "MERGE_HEAD").OK() || strings.TrimSpace(g.Repo.Git("diff", "--name-only", "--diff-filter=U").Stdout) != "" {
		g.Repo.Git("merge", "--abort")
		g.out("  the session did not finish resolving the conflicts (merge aborted).")
		return false
	}
	g.D.InContainer("git", "push", "-q", "origin", "HEAD") // the session usually pushed already
	if !g.Repo.Git("merge-base", "--is-ancestor", "origin/"+g.Base, "HEAD").OK() {
		g.out(fmt.Sprintf("  the branch still does not contain origin/%s.", g.Base))
		return false
	}
	return true
}

// AwaitMergeAndAutofix waits for a PR to merge; on CI failure it feeds the failing log back to the agent
// on the same branch and retries, bounded by CI_RETRIES; a PR that is out of date with the base branch
// is synced the same way. The loop fetches the log and switches branches (deterministic work); the
// model only fixes code. The result is in AwaitRC (the wait_for_merge codes), the attempts in
// AwaitFixes and AwaitSyncs.
func (g *Gates) AwaitMergeAndAutofix(pr, desc string) {
	g.AwaitFixes, g.AwaitSyncs = 0, 0
	for {
		g.check()
		g.AwaitRC, _ = g.Wait(pr)
		if g.AwaitRC == ghx.NeedsUpdate { // conflicts / behind the base branch
			if g.AwaitSyncs >= g.CIRetries {
				return
			}
			g.AwaitSyncs++
			g.out("")
			g.out(Rule)
			g.out(fmt.Sprintf("PR #%s is out of date with %s — sync attempt %d/%d", pr, g.Base, g.AwaitSyncs, g.CIRetries))
			g.out(Rule)
			g.disarmed = false
			if !g.SyncPRBranch(pr, desc) {
				g.AwaitRC, g.AwaitSyncs = ghx.NeedsUpdate, g.CIRetries
				return
			}
			if g.held(pr) || !g.rearm(pr) {
				return
			}
			continue
		}
		if g.AwaitRC != ghx.CIFailed {
			return
		}
		if g.AwaitFixes >= g.CIRetries {
			return
		}
		g.AwaitFixes++
		g.out("")
		g.out(Rule)
		g.out(fmt.Sprintf("CI failed on PR #%s — automatic fix attempt %d/%d", pr, g.AwaitFixes, g.CIRetries))
		g.out(Rule)
		fb := g.GH.HeadRef(pr)
		if !g.Repo.SwitchBranch(fb) {
			g.out("  could not switch to the PR branch — leaving it to you.")
			return
		}
		headBefore := strings.TrimSpace(g.Repo.Git("rev-parse", "HEAD").Stdout)
		log := g.FailLog(pr)
		if log == "" {
			log = "<log unavailable — reproduce locally>"
		}
		g.disarmed = false
		g.disarm(pr)
		g.fix(prompts.CIFix(g.Skills, desc, pr, log))
		if headAfter := strings.TrimSpace(g.Repo.Git("rev-parse", "HEAD").Stdout); headBefore != "" && headAfter == headBefore {
			if g.held(pr) {
				return
			}
			g.out("  the fix session made no commit — not waiting for another CI run; the PR is left as it is.")
			if g.disarmed {
				g.out("  (the 'automated' label was taken off while the session ran — add it back to let the PR merge.)")
			}
			return
		}
		g.PushAfterFix() // pushed before the policy is checked: the check must see what GitHub will merge
		if g.held(pr) || !g.rearm(pr) {
			return
		}
	}
}

func (g *Gates) disarm(pr string) {
	if g.Disarm != nil {
		g.Disarm(pr)
		g.disarmed = true
	}
}

// rearm puts the automerge label back after a session; false = the PR is held or blocked and the wait ends.
func (g *Gates) rearm(pr string) bool {
	if !g.disarmed || g.Rearm == nil {
		return true
	}
	g.disarmed = false
	if g.Rearm(pr) {
		return true
	}
	g.AwaitRC = ghx.TimedOut
	return false
}

// held re-checks the risk policy after a session changed the PR; a held PR ends the wait.
func (g *Gates) held(pr string) bool {
	if g.Recheck != nil && g.Recheck(pr) {
		g.AwaitRC = ghx.TimedOut
		return true
	}
	return false
}

func (g *Gates) check() {
	if g.Check != nil {
		g.Check()
	}
}
