package loop

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/prompts"
	"github.com/yildirimarda/agentloop/internal/safefs"
)

// DoLintPlan is --lint-plan: a read-only session with SMALL_MODEL scores every open plan item for being
// self-contained enough to hand to a fresh agent. It changes nothing; if the session touched files
// anyway, they are put back.
func (l *Loop) DoLintPlan() int {
	l.rule()
	l.println("MODE: lint-plan — reviewing the open plan items (read-only)")
	l.rule()
	remaining := loadPlan(l.C.PlanFile).Remaining()
	if remaining == 0 {
		l.println("PLAN.md has no open items — nothing to lint.")
		return 0
	}
	if l.Repo.Dirty() {
		return l.die("working tree is not clean — commit or stash first (the lint session must not mix with your changes). See:  git status")
	}
	keep := l.C.Model
	if l.C.SmallModel != "" {
		l.setModel(l.C.SmallModel)
	}
	model := l.C.Model
	if model == "" {
		model = "the default"
	}
	l.info(fmt.Sprintf("%d open item(s), session model: %s", remaining, model))
	l.ItemBegin("lint", "lint-plan")
	l.RunAgent(prompts.Lint())
	if l.Repo.Dirty() {
		l.println()
		l.println("  the lint session changed files although it was told not to — putting them back:")
		for _, line := range strings.Split(strings.TrimRight(l.Repo.Git("status", "--short").Stdout, "\n"), "\n") {
			l.printf("    %s\n", line)
		}
		l.Repo.Git("checkout", "-q", "--", ".")
		l.Repo.Git("clean", "-fdq")
	}
	l.ItemOutcome = "linted"
	l.ItemEnd("linted") // records the model that ran, so restore after
	l.setModel(keep)
	l.println()
	l.println("--lint-plan changes nothing: rewrite the weak items yourself, or run --replan for a plan PR.")
	return 0
}

// GHSetup is --github-setup: one-time repository administration from inside the container, with the
// admin token (deliberately separate from the agent's minimal token).
func (l *Loop) GHSetup(action, checks string) int {
	l.rule()
	l.println("MODE: github-setup — configuring the repo from inside the container")
	l.rule()
	if _, err := os.Stat("setup-github.sh"); err != nil {
		return l.die("setup-github.sh not found in " + l.Repo.Dir)
	}
	if action == "setup" {
		l.info("(change the required checks later with --list-checks / --add-check / --remove-check)")
	}
	res := l.streamContainer("env", "AGENTLOOP_YES=1", "CHECK="+os.Getenv("CHECK"), "ENFORCE_ADMINS="+os.Getenv("ENFORCE_ADMINS"), "ACTION="+action, "CHECK_ARG="+checks, "bash", "./setup-github.sh")
	return res
}

// streamContainer runs a command in the container with its output going to the terminal as it comes.
func (l *Loop) streamContainer(args ...string) int {
	st, ok := l.D.Run.(execx.Streamer)
	if !ok {
		return l.D.InContainer(args...).Code
	}
	c := l.D.Cfg.Cmd(args...)
	c.Stderr = os.Stderr
	return st.Stream(c, func(line string) { l.println(line) }).Code
}

// WatchIssues is --watch-issues LABEL: an issue bot on top of --issue. Each poll lists the open issues
// with the label (never pull requests); an issue is skipped when its author is not a maintainer (unless
// --trust-input), when a loop PR for it is open (branch issue/N-...) or when it was handled before (its
// number is in logs/.watch-issues-done, so a blocked or failed attempt is not retried until you delete
// the line). Each issue runs as its own "run.sh --issue N" with the caller's other options, then gets one
// comment with the PR link.
func (l *Loop) WatchIssues(label string, pass []string) int {
	interval := l.C.WatchMin
	if interval <= 0 {
		interval = 10
	}
	doneFile := "logs/.watch-issues-done"
	_ = os.MkdirAll("logs", 0o755)
	said := map[string]bool{}
	l.info(fmt.Sprintf("--watch-issues: polling issues labelled '%s' every %dm (./run.sh --stop to end)", label, interval))
	for {
		if l.stopRequested("ending --watch-issues.") {
			return 0
		}
		listing := l.D.GH("api", "repos/{owner}/{repo}/issues?state=open&labels="+url.QueryEscape(label)+"&per_page=50", "--jq",
			`.[] | select(.pull_request == null) | [.number, .author_association, .user.login] | @tsv`)
		if !listing.OK() && !said["ghfail"] { // an expired token must not look like "no issues"
			l.info("--watch-issues: listing the issues failed: " + strings.TrimSpace(listing.Stderr) + " (check the gh-agent token); still polling")
			said["ghfail"] = true
		} else if listing.OK() {
			said["ghfail"] = false
		}
		heads := strings.Split(l.D.GH("pr", "list", "--state", "open", "--limit", "200", "--json", "headRefName", "-q", ".[].headRefName").Stdout, "\n")
		done := map[string]bool{}
		if b, err := os.ReadFile(doneFile); err == nil {
			for _, x := range strings.Split(string(b), "\n") {
				done[x] = true
			}
		}
		for _, row := range strings.Split(strings.TrimRight(listing.Stdout, "\n"), "\n") {
			f := strings.Split(row, "\t")
			for len(f) < 3 {
				f = append(f, "")
			}
			n, assoc, login := f[0], f[1], f[2]
			if n == "" || strings.Trim(n, "0123456789") != "" {
				continue
			}
			if done[n] {
				continue
			}
			open := false
			for _, h := range heads {
				if strings.HasPrefix(h, "issue/"+n+"-") {
					open = true
				}
			}
			if open {
				if !said["open"+n] {
					l.info(fmt.Sprintf("skipped #%s: a loop PR for it is already open", n))
					said["open"+n] = true
				}
				continue
			}
			if !ghx.TrustedAssociation(assoc) && !l.C.TrustInput {
				if !said["trust"+n] {
					l.info(fmt.Sprintf("skipped #%s: opened by @%s (%s), not a maintainer (read it; --trust-input lifts the gate)", n, login, assoc))
					said["trust"+n] = true
				}
				continue
			}
			l.rule()
			l.printf("--watch-issues: issue #%s\n", n)
			l.rule()
			st, canStream := l.D.Run.(execx.Streamer)
			if !canStream {
				l.info("--watch-issues: this runner cannot start the --issue run; stopping")
				return 1
			}
			if f, err := safefs.OpenAppend(doneFile, 0o644); err == nil {
				fmt.Fprintln(f, n)
				f.Close()
			}
			args := append([]string{l.Repo.Dir + "/run.sh", "--issue", n}, pass...)
			code := st.Stream(execx.Cmd{Name: "bash", Args: args, Dir: l.Repo.Dir, Stderr: os.Stderr}, func(line string) { l.println(line) }).Code
			if code != 0 {
				l.info(fmt.Sprintf("the --issue %s run ended with exit code %d (the issue will not be retried)", n, code))
			}
			if !l.Repo.Git("switch", l.C.Base, "--quiet").OK() {
				// the next iteration would run the working tree's run.sh from whatever branch the session left
				l.info(fmt.Sprintf("--watch-issues: could not switch back to %s after the --issue %s run; stopping", l.C.Base, n))
				return 1
			}
			url := ""
			for _, line := range strings.Split(l.D.GH("pr", "list", "--state", "all", "--limit", "200", "--json", "url,headRefName", "-q",
				`.[] | select(.headRefName | startswith("issue/`+n+`-")) | .url`).Stdout, "\n") {
				if line != "" {
					url = line
					break
				}
			}
			if url != "" {
				if l.GH.IssueComment(n, "agentloop worked on this issue and opened "+url+" — the pull request closes the issue when it merges.") {
					l.info(fmt.Sprintf("commented on #%s with the PR link", n))
				} else {
					l.info(fmt.Sprintf("could not comment on #%s", n))
				}
			}
			if _, err := os.Stat(l.C.StopFile); err == nil {
				break
			}
		}
		if l.stopRequested("ending --watch-issues.") {
			return 0
		}
		l.sleep(time.Duration(interval) * l.watchUnit())
	}
}

// stopRequested consumes a --stop request and says so; ending is what follows "stop requested (./run.sh --stop) — ".
func (l *Loop) stopRequested(ending string) bool {
	if _, err := os.Stat(l.C.StopFile); err != nil {
		return false
	}
	os.Remove(l.C.StopFile)
	l.printf("stop requested (./run.sh --stop) — %s\n", ending)
	return true
}
