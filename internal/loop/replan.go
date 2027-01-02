package loop

import (
	"fmt"

	"github.com/yildirimarda/agentloop/internal/prompts"
	"github.com/yildirimarda/agentloop/internal/skills"
)

func skillFiles(dir string) []string { return skills.List(dir) }

// DoReplan is --replan: audit PLAN.md against the code and open a plan PR (plan PRs never auto-merge).
func (l *Loop) DoReplan() int {
	l.rule()
	l.println("MODE: replan — auditing PLAN.md against the code")
	l.rule()
	text := "replan"
	if l.Ambitious {
		text = "replan --ambitious"
	}
	l.ItemBegin("replan", text)
	l.GraphSync(false)
	l.D.PullQuiet()
	if err := l.Repo.NewWorkBranch("chore/replan", ""); err != nil {
		return l.die(err.Error())
	}
	l.RunAgent(prompts.Replan(l.Skills, l.Ambitious))
	if rp, ok := l.GH.CurrentPR(); ok {
		url := l.GH.URL(rp)
		if url == "" {
			url = "see it on GitHub"
		}
		l.println()
		l.holdPlanPR(rp)
		l.printf("Plan PR #%s opened: %s\n", rp, url)
		l.println("Review and merge it yourself — plan PRs never auto-merge.")
		l.itemPR = rp
		l.ItemEnd("plan-pr")
		l.DoneNote = fmt.Sprintf("plan PR #%s is waiting for your review", rp)
		return 0
	}
	l.println()
	if l.Repo.MadeCommits() {
		l.println("The replan session committed but opened no pull request.")
		l.Repo.KeepBranchAndReturn("no plan PR", "")
		l.ItemEnd("no-pr-commits")
		l.StopReason = "the replan session opened no plan PR"
	} else {
		l.println("The replan session made no commits. Check the log above.")
		l.Repo.AbandonWorkBranch()
		l.ItemEnd("no-pr")
		l.StopReason = "the replan session produced nothing"
	}
	return 1
}

// holdPlanPR makes sure a plan PR cannot merge on its own, whatever the session did: the automated label and
// any armed auto-merge come off, and the plan label (which automerge skips) goes on.
func (l *Loop) holdPlanPR(pr string) {
	l.PR.Disarm(pr)
	if !l.GH.AddLabel(pr, "plan") {
		l.info("could not label plan PR #" + pr + " 'plan' (missing label? run ./run.sh --github-setup) — it is disarmed, merge it yourself")
	}
}
