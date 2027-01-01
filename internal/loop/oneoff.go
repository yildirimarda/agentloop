package loop

import (
	"fmt"
	"strings"

	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/prompts"
)

// OneOff is run_oneoff: --task, --issue and --address-review share one flow. kind is task, issue or
// review; short is the one-line description; prompt the full text for the session. It returns the exit code.
func (l *Loop) OneOff(kind, short, prompt string) int {
	l.Repo.PruneMergedBranches()
	prompt = strings.TrimRight(prompt, "\n") // bash hands it over as $(prompt_...)
	var headBefore string
	commentsBefore := 0
	cur := l.Repo.CurrentBranch()
	if cur == "" {
		cur = "main"
	}
	if cur == "HEAD" {
		l.println("error: detached HEAD — switch to a branch first (git switch " + l.C.Base + ")")
		return 1
	}
	onMain := cur == l.C.Base || cur == "main" || cur == "master"
	if onMain {
		l.D.PullQuiet() // branch from the current default branch, like the plan loop does
	}
	// Already on a feature branch: tell the agent to stay on it. Otherwise AGENTS.md's workflow would
	// make a weak model open a SECOND branch/PR instead of updating the existing one.
	if !onMain {
		prompt += fmt.Sprintf("\n\nNOTE: you are already on branch '%s', which has an open pull request.\nStay on THIS branch — do not create a new one. Commit and push here so the\nexisting PR updates. The 'create a branch' step in AGENTS.md does not apply.", cur)
		l.info(fmt.Sprintf("on branch '%s' — agent will update the existing PR", cur))
	}
	l.GraphSync(false)
	if gctx := l.GraphContext(short); gctx != "" {
		prompt += "\n\n" + strings.TrimRight(prompts.GraphSection(gctx), "\n")
	}
	l.ItemBegin(kind, short)
	// On an existing PR's branch the PR itself proves nothing about this session; the branch head on
	// GitHub, before vs after, does. A review session may also answer with a PR comment — count those.
	if !onMain {
		headBefore = l.GH.RemoteHead(cur)
		if kind == "review" {
			commentsBefore = l.GH.CommentCount(l.C.ReviewPR)
		}
	}
	var pr string
	rc := 0
	for {
		if onMain {
			if err := l.Repo.NewWorkBranch(kind, short); err != nil {
				l.println("error: " + err.Error())
				return 1
			}
		}
		l.Repo.BranchBase = strings.TrimSpace(l.Repo.Git("rev-parse", "HEAD").Stdout)
		rc = l.RunAgent(prompt)
		l.NudgeUncommitted(short)
		pr, _ = l.GH.CurrentPR()
		if pr != "" || l.Repo.MadeCommits() {
			break
		}
		// Fallback models only on a branch the loop created — never abandon a branch you were on.
		if !onMain || l.Sess.TokenCapHit {
			break
		}
		if !l.UseFallbackModel() {
			break
		}
		l.Repo.AbandonWorkBranch()
	}
	if headBefore != "" && pr != "" {
		headAfter := l.GH.RemoteHead(cur)
		if headAfter == headBefore {
			if kind == "review" && !l.Repo.MadeCommits() && l.GH.CommentCount(l.C.ReviewPR) > commentsBefore {
				l.println()
				l.printf("The agent answered on PR #%s instead of changing code — read its reply.\n", pr)
				l.Repo.KeepBranchAndReturn("the agent replied on the PR", pr)
				l.ItemEnd("replied")
				l.DoneNote = fmt.Sprintf("the agent replied on PR #%s (no code changes)", pr)
				return 0
			}
			if l.Repo.MadeCommits() {
				l.printf("  the agent committed but pushed nothing to PR #%s\n", pr)
				l.ItemOutcome, l.StopReason = "no-pr-commits", fmt.Sprintf("the %s session did not push to PR #%s", kind, pr)
			} else {
				l.printf("  no new commits on PR #%s — the agent changed nothing\n", pr)
				l.ItemOutcome, l.StopReason = "no-pr", fmt.Sprintf("the %s session changed nothing on PR #%s", kind, pr)
			}
			l.Repo.KeepBranchAndReturn("nothing new on the PR", pr)
			return 1
		}
	}
	if pr == "" && !l.Repo.MadeCommits() {
		l.println("  no PR opened, no commits visible — the agent wrote nothing")
		l.Repo.AbandonWorkBranch()
		l.ItemOutcome, l.StopReason = "no-pr", fmt.Sprintf("the %s session produced no commits and no PR", kind)
		// engines exit 0 after doing nothing; a session that wrote nothing failed
		if rc == 0 {
			return 1
		}
		return rc
	}
	base := l.Repo.BranchBase
	if base == "" {
		base = "origin/" + l.C.Base
	}
	for _, line := range strings.Split(strings.TrimRight(l.Repo.Git("log", "--oneline", base+"..HEAD").Stdout, "\n"), "\n") {
		if line != "" {
			l.printf("  %s\n", line)
		}
	}
	if pr == "" {
		l.ItemOutcome, l.StopReason = "no-pr-commits", fmt.Sprintf("the %s session committed but opened no PR", kind)
		l.Repo.KeepBranchAndReturn("no PR was opened", "")
		return 1
	}
	l.info(fmt.Sprintf("PR #%s opened", pr))
	l.itemPR = pr
	if onMain {
		l.PR.Disarm(pr)
	}
	if kind == "issue" && l.C.IssueNum != "" {
		l.GH.EnsureClosesIssue(pr, l.C.IssueNum, l.info)
	}
	flagged := false
	l.syncPRState()
	if onMain {
		if !l.PR.EnsureAutomergeLabel(pr) {
			flagged = true
		}
	} else {
		// An existing PR (yours, a plan PR, a blocked one) is never relabelled: the merge wait only
		// continues if it is already set to auto-merge.
		labels := l.GH.Labels(pr)
		has := func(s string) bool {
			for _, x := range labels {
				if x == s {
					return true
				}
			}
			return false
		}
		switch {
		case has("blocked"):
			l.PR.Flag, flagged = "labelled 'blocked'", true
		case has("plan"):
			l.PR.Flag, flagged = "labelled 'plan'", true
		case !has("automated"):
			l.PR.Flag, flagged = "not labelled 'automated'", true
		}
		if !flagged && l.G.Recheck != nil && l.G.Recheck(pr) { // the push may have touched a human path or grown the PR
			l.PR.Flag, flagged = "held by the risk policy ("+l.PR.HoldWhy+")", true
		}
		if flagged {
			l.println()
			l.printf("Changes pushed to PR #%s — it is %s, so it waits for your review.\n", pr, l.PR.Flag)
			if strings.Contains(l.PR.Flag, "blocked") {
				l.println("Remove the 'blocked' label to let it auto-merge once CI is green.")
			}
			l.Repo.KeepBranchAndReturn("PR waits for your review", pr)
			l.ItemEnd("opened")
			l.DoneNote = fmt.Sprintf("changes pushed to PR #%s (%s) — waiting for your review", pr, l.PR.Flag)
			return 0
		}
	}
	if flagged {
		l.ItemOutcome, l.StopReason = "blocked", fmt.Sprintf("PR #%s is %s — it needs you", pr, l.PR.FlagPhrase())
		if l.C.Wait {
			l.PR.StopForFlagged(pr)
			return 1
		}
		l.info(fmt.Sprintf("PR #%s is %s — it needs a human", pr, l.PR.FlagPhrase()))
		l.ItemEnd("blocked")
		return 0
	}
	if !l.C.Wait {
		l.info("--no-wait: not waiting for the merge (automerge lands it when CI is green)")
		l.ItemEnd("opened")
		return 0
	}
	l.G.AwaitMergeAndAutofix(pr, short)
	switch l.G.AwaitRC {
	case ghx.Merged:
		head := l.GH.HeadRef(pr)
		l.Repo.Git("switch", l.C.Base, "--quiet")
		l.D.PullQuiet()
		if head != "" {
			l.Repo.Git("branch", "-D", head)
		}
		l.info("merged — back on " + l.C.Base)
		l.ItemEnd("merged")
		l.DoneNote = fmt.Sprintf("%s merged (PR #%s)", kind, pr)
		return 0
	case ghx.CIFailed:
		l.println()
		l.printf("CI is still failing on PR #%s after %d automatic fix attempt(s).\n", pr, l.G.AwaitFixes)
		fb := l.GH.HeadRef(pr)
		l.Repo.KeepBranchAndReturn("CI failing", pr)
		if fb == "" {
			fb = "<branch>"
		}
		l.printf("  Take over:  git switch %s  &&  ./run.sh --task \"<what to fix>\"\n", fb)
		l.ItemOutcome, l.StopReason = "ci-failed", fmt.Sprintf("CI is still failing on PR #%s", pr)
		return 1
	case ghx.NeedsUpdate:
		fb := l.GH.HeadRef(pr)
		l.printf("PR #%s is out of date with %s and automatic sync did not fix it (%s).\n", pr, l.C.Base, l.waitWhy)
		l.Repo.KeepBranchAndReturn("PR conflicts with "+l.C.Base, pr)
		if fb == "" {
			fb = "<branch>"
		}
		l.printf("  Take over:  git switch %s  &&  git merge origin/%s\n", fb, l.C.Base)
		l.ItemOutcome, l.StopReason = "not-merged", fmt.Sprintf("PR #%s conflicts with %s", pr, l.C.Base)
		return 1
	}
	pu := l.GH.URL(pr)
	why := l.waitWhy
	if why == "" {
		why = "no reason recorded"
	}
	if pu == "" {
		pu = "open it on GitHub"
	}
	l.printf("PR #%s did not merge yet — %s: %s\n", pr, why, pu)
	l.Repo.KeepBranchAndReturn("PR did not merge", pr)
	l.ItemOutcome = "not-merged"
	l.StopReason = fmt.Sprintf("PR #%s did not merge (%s)", pr, func() string {
		if l.waitWhy == "" {
			return "unknown"
		}
		return l.waitWhy
	}())
	return 1
}
