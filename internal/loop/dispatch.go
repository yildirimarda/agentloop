package loop

import (
	"fmt"
	"github.com/yildirimarda/agentloop/internal/strs"
	"strings"

	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/prompts"
)

// ModeArgs are the arguments a mode takes.
type ModeArgs struct {
	ArgText, IssueNum, ReviewPR string
	GHAction, GHChecks          string
	WatchLabel                  string
	WatchPass                   []string
}

// Dispatch runs the mode and returns the exit code of the run.
func (l *Loop) Dispatch(mode string, a ModeArgs) (rc int) {
	defer func() {
		if r := recover(); r != nil {
			if r != ErrInterrupted {
				panic(r)
			}
			rc = 130
		}
	}()
	switch mode {
	case "replan":
		return l.DoReplan()
	case "lint":
		return l.DoLintPlan()
	case "ghsetup":
		return l.GHSetup(a.GHAction, a.GHChecks)
	case "watchissues":
		return l.WatchIssues(a.WatchLabel, a.WatchPass)
	case "reindex":
		l.GraphSync(true)
		return 0
	case "init":
		return l.DoInit(a.ArgText)
	case "task":
		if a.ArgText == "" {
			return l.die("--task needs text")
		}
		l.rule()
		l.println("MODE: task — one-off")
		l.rule()
		return l.OneOff("task", a.ArgText, a.ArgText)
	case "issue":
		return l.doIssue()
	case "review":
		return l.doReview()
	}
	return l.Plan()
}

// DoInit is --init: draft PLAN.md from a description in a plan PR.
func (l *Loop) DoInit(text string) int {
	if text == "" {
		return l.die("--init needs a description (text or -f file)")
	}
	l.rule()
	l.println("MODE: init — drafting PLAN.md")
	l.rule()
	l.ItemBegin("init", text)
	l.GraphSync(false)
	l.D.PullQuiet()
	if err := l.Repo.NewWorkBranch("chore/plan-draft", ""); err != nil {
		return l.die(err.Error())
	}
	l.RunAgent(prompts.Init(l.Skills, text))
	pr, ok := l.GH.CurrentPR()
	l.println()
	if ok {
		l.holdPlanPR(pr)
		l.itemPR = pr
		l.ItemEnd("plan-pr")
		l.DoneNote = fmt.Sprintf("plan PR #%s is waiting for your review", pr)
		url := l.GH.URL(pr)
		if url == "" {
			url = "open the PR on GitHub"
		}
		l.printf("PLAN.md drafted in PR #%s.\n", pr)
		l.println()
		l.printf("Review it and merge it yourself: %s\n", url)
		l.println("The plan is the one thing worth your review — a bad plan becomes")
		l.println("twenty bad pull requests, and by then it is expensive to undo.")
		return 0
	}
	if l.Repo.MadeCommits() {
		l.println("STOPPING: a plan was committed but no pull request was opened.")
		l.Repo.KeepBranchAndReturn("no plan PR", "")
		l.ItemOutcome, l.StopReason = "no-pr-commits", "--init committed a plan but opened no PR"
	} else {
		l.println("No commits were made. Check the log above.")
		l.Repo.AbandonWorkBranch()
		l.ItemOutcome, l.StopReason = "no-pr", "--init produced no plan"
	}
	return 1
}

func (l *Loop) doIssue() int {
	n := l.C.IssueNum
	if n == "" || strings.Trim(n, "0123456789") != "" {
		return l.die("--issue needs an issue number")
	}
	l.rule()
	l.printf("MODE: issue #%s\n", n)
	l.rule()
	meta := l.D.GH("api", "repos/{owner}/{repo}/issues/"+n, "--jq", `[.state, .author_association, (.pull_request != null | tostring), .user.login] | @tsv`)
	m := strings.TrimRight(meta.Stdout, "\n")
	if !meta.OK() || m == "" {
		return l.die("could not read issue #" + n + " — does it exist? On private repos the\ngh-agent token needs 'Issues: Read-only' as well.")
	}
	f := strings.Split(m, "\t")
	for len(f) < 4 {
		f = append(f, "")
	}
	state, assoc, ispr, author := f[0], f[1], f[2], f[3]
	// the title on its own: @tsv would escape tabs and backslashes in it
	t := l.D.GH("api", "repos/{owner}/{repo}/issues/"+n, "--jq", ".title")
	title, _, _ := strings.Cut(t.Stdout, "\n")
	if ispr == "true" {
		return l.die("#" + n + " is a pull request — use --address-review " + n)
	}
	if state != "open" {
		return l.die("issue #" + n + " is " + state)
	}
	if !ghx.TrustedAssociation(assoc) && !l.C.TrustInput {
		return l.die(fmt.Sprintf("issue #%s was opened by @%s (%s), not by a maintainer. Text from\noutside contributors can try to steer an agent that has push rights. Read the\nissue; if it is safe to hand to the agent, re-run with --trust-input.", n, author, assoc))
	}
	b := l.D.GH("api", "repos/{owner}/{repo}/issues/"+n, "--jq", `.body // ""`)
	body := b.Stdout
	if len(body) > 8000 {
		body = strs.CutBytes(body, 8000)
	}
	body = strings.TrimRight(body, "\n")
	c := l.D.GH("api", "repos/{owner}/{repo}/issues/"+n+"/comments?per_page=100", "--jq", ghx.TrustedJQ(l.C.TrustInput)+` | "@" + .user.login + ": " + (.body // "")`)
	comments := c.Stdout
	if len(comments) > 6000 {
		comments = strs.TailBytes(comments, 6000)
	}
	comments = strings.TrimRight(comments, "\n")
	l.info(fmt.Sprintf("issue: %s (by @%s)", title, author))
	return l.OneOff("issue", n+"-"+title, prompts.Issue(n, title, author, body, comments, l.C.TrustInput))
}

func (l *Loop) doReview() int {
	n := l.C.ReviewPR
	if n == "" || strings.Trim(n, "0123456789") != "" {
		return l.die("--address-review needs a pull request number")
	}
	l.rule()
	l.printf("MODE: address the review feedback on PR #%s\n", n)
	l.rule()
	state := l.GH.State(n)
	if state == "" {
		return l.die("could not read PR #" + n)
	}
	if state != "OPEN" {
		return l.die(fmt.Sprintf("PR #%s is %s — only an open PR can take more commits", n, state))
	}
	branch := l.GH.HeadRef(n)
	title := l.GH.Title(n)
	planPR := false
	for _, lb := range l.GH.Labels(n) {
		if lb == "plan" {
			planPR = true
		}
	}
	feedback := strings.TrimRight(l.GH.ReviewFeedback(n, l.C.TrustInput), "\n") // $(review_feedback ...)
	if feedback == "" {
		who := " from maintainers"
		if l.C.TrustInput {
			who = ""
		}
		return l.die(fmt.Sprintf("no review feedback on PR #%s%s — nothing to address", n, who))
	}
	l.D.InContainer("git", "fetch", "--quiet", "origin", branch)
	if !l.Repo.Git("switch", "--quiet", branch).OK() && !l.Repo.Git("switch", "--quiet", "-c", branch, "--track", "origin/"+branch).OK() {
		return l.die("could not check out the PR's branch '" + branch + "'")
	}
	l.D.PullQuiet()
	l.info(fmt.Sprintf("feedback: %d lines from GitHub", strings.Count(strings.TrimRight(feedback, "\n"), "\n")+1))
	return l.OneOff("review", fmt.Sprintf("PR #%s: %s", n, title), prompts.Review(n, title, branch, feedback, planPR))
}
