package loop

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/flow"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/plan"
	"github.com/yildirimarda/agentloop/internal/prompts"
)

func loadPlan(path string) *plan.Plan {
	p, err := plan.Load(path)
	if err != nil {
		if !os.IsNotExist(err) { // an unreadable plan is not an empty plan
			fmt.Fprintf(os.Stderr, "warning: could not read %s: %v\n", path, err)
		}
		return &plan.Plan{}
	}
	return p
}

func (l *Loop) die(msg string) int {
	fmt.Fprintf(os.Stderr, "error: %s\n", msg)
	return 1
}

// WatchForItems is --watch: with the plan empty, poll the default branch until items land. It returns
// true when there is work again, false on --stop.
func (l *Loop) WatchForItems(unit time.Duration) bool {
	l.info(fmt.Sprintf("--watch: polling %s every %dm for new items (./run.sh --stop to end)", l.C.Base, l.C.WatchMin))
	for {
		if _, err := os.Stat(l.C.StopFile); err == nil {
			os.Remove(l.C.StopFile)
			l.println("stop requested (./run.sh --stop) — ending the watch.")
			return false
		}
		l.sleep(time.Duration(l.C.WatchMin) * unit)
		l.Repo.Git("switch", l.C.Base, "--quiet")
		l.D.PullQuiet()
		if loadPlan(l.C.PlanFile).Remaining() > 0 {
			l.info("--watch: new items landed")
			return true
		}
	}
}

func (l *Loop) sleep(d time.Duration) {
	if l.Clock.Sleep != nil {
		l.Clock.Sleep(d)
		return
	}
	time.Sleep(d)
}

// resumePrepare finds the work branch, switches to it, takes back what the failed run stashed, and
// works out which plan item it was doing (the one the branch ticked that the default branch still
// shows open). It returns the item and the snapshot of the default branch's plan.
func (l *Loop) resumePrepare(snap string) (item string, rc int) {
	br := l.C.ResumeBranch
	cur := l.Repo.CurrentBranch()
	if br == "" {
		if cur != "" && cur != l.C.Base && cur != "HEAD" {
			br = cur
		} else {
			refs := strings.Split(strings.TrimSpace(l.Repo.Git("for-each-ref", "--sort=-committerdate", "--format=%(refname:short)", "refs/heads/agent/").Stdout), "\n")
			br = refs[0]
		}
	}
	if br == "" {
		return "", l.die("--resume: no work branch to continue. Kept branches are listed by:  git branch --list 'agent/*'\nName one:  ./run.sh --resume <branch>")
	}
	if !l.Repo.Git("rev-parse", "-q", "--verify", "refs/heads/"+br).OK() {
		return "", l.die("--resume: there is no local branch '" + br + "'")
	}
	if br == l.C.Base {
		return "", l.die("--resume needs a work branch, not " + l.C.Base)
	}
	if cur != br {
		// the dirty-tree guard is off for --resume (leftovers on the work branch are expected), but
		// changes elsewhere must not travel onto it
		if l.Repo.Dirty() {
			return "", l.die("working tree is not clean — commit or stash before --resume switches to " + br + ".\n(Already on " + br + "? Then just run ./run.sh --resume.)  See:  git status")
		}
		if !l.Repo.SwitchBranch(br) {
			return "", l.die("--resume: could not switch to " + br + " — commit or stash your changes first")
		}
	}
	want := "agentloop: leftovers from " + br
	stash := ""
	for _, line := range strings.Split(l.Repo.Git("stash", "list", "--format=%gd %s").Stdout, "\n") {
		if len(line) >= len(want) && strings.HasSuffix(line, want) {
			stash = strings.Fields(line)[0]
			break
		}
	}
	if stash != "" {
		if l.Repo.Git("stash", "pop", "--quiet", stash).OK() {
			l.info("restored the uncommitted leftovers the failed run had stashed")
		} else {
			return "", l.die("--resume: could not re-apply the stashed leftovers (" + stash + ") — resolve with:  git stash pop")
		}
	}
	l.Repo.Git("fetch", "origin", l.C.Base, "--quiet")
	show := l.Repo.Git("show", "origin/"+l.C.Base+":"+l.C.PlanFile)
	if !show.OK() {
		show = l.Repo.Git("show", l.C.Base+":"+l.C.PlanFile)
	}
	_ = os.WriteFile(snap, []byte(show.Stdout), 0o644)
	openAtBase := map[string]bool{}
	for _, line := range strings.Split(show.Stdout, "\n") {
		if openLine(line) {
			openAtBase[openText(line)] = true
		}
	}
	b, _ := os.ReadFile(l.C.PlanFile)
	for _, line := range strings.Split(string(b), "\n") {
		if doneLine(line) && openAtBase[doneText(line)] {
			item = doneText(line)
			break
		}
	}
	if item == "" {
		return "", l.die("--resume: " + br + " has no plan item ticked that " + l.C.Base + " still shows open, so there is nothing to continue.\n(A branch from --task / --issue: stay on it and run  ./run.sh --task \"continue ...\")")
	}
	l.Repo.WorkBranch = br
	mb := l.Repo.Git("merge-base", "HEAD", "origin/"+l.C.Base)
	if !mb.OK() {
		mb = l.Repo.Git("merge-base", "HEAD", l.C.Base)
	}
	l.Repo.BranchBase = strings.TrimSpace(mb.Stdout)
	l.Repo.ResumeActive = true
	l.info("resuming on " + br + ": " + item)
	return item, 0
}

func openLine(s string) bool { return plan.Parse(s).Remaining() == 1 }
func doneLine(s string) bool { return plan.Parse(s).DoneCount() == 1 }
func openText(s string) string {
	return strings.TrimLeft(strings.TrimPrefix(strings.TrimLeft(strings.TrimRight(s, "\r"), " \t"), "- [ ]"), " \t")
}
func doneText(s string) string {
	t := strings.TrimLeft(strings.TrimRight(s, "\r"), " \t")
	t = strings.TrimPrefix(strings.TrimPrefix(t, "- [x]"), "- [X]")
	return strings.TrimLeft(t, " \t")
}

func countWord(count int) string {
	if count >= 9999 {
		return "all"
	}
	return fmt.Sprint(count)
}

func tickedLines(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if doneLine(l) {
			out = append(out, l)
		}
	}
	sort.Strings(out)
	return out
}

// Plan is the plan loop: -n items, one branch and one PR each, each merged before the next starts.
// It returns the exit code of the run.
func (l *Loop) Plan() int {
	snapF, err1 := os.CreateTemp("", "agentloop-planbefore.")
	skillF, err2 := os.CreateTemp("", "agentloop-skillsbefore.")
	if err1 != nil || err2 != nil {
		return l.die("cannot create a temporary file (is the temp directory writable and not full?)")
	}
	snap, skillSnap := snapF.Name(), skillF.Name()
	snapF.Close()
	skillF.Close()
	defer os.Remove(snap)
	defer os.Remove(skillSnap)
	completed, totalAdded := 0, 0
	opened := 0    // PRs opened under --no-wait (not merged, so not counted as completed)
	stuck := false // open items exist but none can run
	l.blocked = nil
	os.Remove(l.C.StopFile) // a request left from an earlier run must not stop this one
	l.Repo.PruneMergedBranches()
	if l.C.MaxCost != "" && l.C.Engine == "codex" {
		l.info("note: codex reports tokens but no cost — --max-cost cannot be enforced")
	}
	resumeItem := ""
	if l.C.Resume {
		it, rc := l.resumePrepare(snap)
		if rc != 0 {
			return rc
		}
		resumeItem = it
	}
	skills := func() { // skills_list > $SKILLSNAP
		var b strings.Builder
		for _, f := range skillFiles(l.C.SkillsDir) {
			b.WriteString(f + "\n")
		}
		_ = os.WriteFile(skillSnap, []byte(b.String()), 0o644)
	}
	for i := 1; i <= l.C.Count; i++ {
		l.RouteRestore()
		l.Repo.KeptBranch = "" // the closing box names only this item's kept branch
		if i > 1 {
			l.Repo.ResumeActive = false
			// Between items: honour ./run.sh --stop and the --max-cost budget.
			if _, err := os.Stat(l.C.StopFile); err == nil {
				os.Remove(l.C.StopFile)
				l.println()
				l.println("stop requested (./run.sh --stop) — ending the run after the item above.")
				break
			}
			if l.budgetReached() {
				l.println()
				l.printf("budget reached: $%s of $%s spent (--max-cost) — ending the run here.\n", fmtCost(l.Sess.RunCost), l.C.MaxCost)
				break
			}
		}
		var beforeRemaining, beforeDone int
		var resumeDetails []string
		if l.Repo.ResumeActive {
			// Counts come from the default branch's plan (saved in the snapshot): this branch already
			// shows the item ticked.
			sp := loadPlan(snap)
			beforeRemaining, beforeDone = sp.Remaining(), sp.DoneCount()
			resumeDetails = sp.DetailsFor(resumeItem)
		} else {
			if r := l.Repo.Git("switch", l.C.Base, "--quiet"); !r.OK() {
				// carrying on from the previous work branch would stack the next item on it
				l.println("STOPPING: could not switch to " + l.C.Base + ": " + strings.TrimSpace(r.Stderr))
				break
			}
			l.D.PullQuiet()
			p := loadPlan(l.C.PlanFile)
			beforeRemaining, beforeDone = p.Remaining(), p.DoneCount()
			if b, err := os.ReadFile(l.C.PlanFile); err == nil {
				_ = os.WriteFile(snap, b, 0o644)
			}
		}
		skills()
		cur := loadPlan(l.C.PlanFile)
		// Open items exist but every one is held back: say so and end instead of "nothing to do".
		if !l.Repo.ResumeActive && beforeRemaining > 0 {
			if _, ok := cur.Next(l.SkipItems); !ok {
				l.println()
				l.println("No item can run: every open item is blocked or waits on one that is not merged.")
				stuck = true
				if held := cur.Pick("waiting", l.SkipItems); len(held) > 0 {
					l.println("waiting on a dependency (depends:):")
					for _, h := range held {
						l.printf("  - %s\n", h)
					}
				}
				break
			}
		}
		if beforeRemaining == 0 {
			l.println()
			if cur.DoneCount() == 0 {
				// No unchecked AND no checked items: the file isn't empty of work, it's in a format the loop cannot parse.
				l.println("PLAN.md contains no '- [ ]' checklist items at all.")
				l.println("If your plan is written in another style (status tables, prose,")
				l.println("bare [x] lines), the loop cannot see it. Convert it with:")
				l.println("  ./run.sh --replan")
				l.println("That mode rewrites the plan into the canonical format, preserving")
				l.println("every item and its status, via a 'plan'-labelled PR you review.")
			} else {
				l.println("PLAN.md is complete — nothing left to do.")
				switch {
				case l.C.WatchMin > 0:
					if l.WatchForItems(l.watchUnit()) {
						i--
						continue
					}
				case l.C.AutoReplan:
					l.println("--auto-replan: having the agent propose the next wave...")
					l.println()
					if rc := l.DoReplan(); rc != 0 { // a failed replan must not read as "done"
						return rc
					}
				default:
					l.println("Have the agent propose the next wave:  ./run.sh --replan")
					l.println("(it audits the code, adds what's clearly missing, opens a plan PR")
					l.println("for your review) — or add items yourself, or set AUTO_REPLAN=1 in")
					l.println(".agentloop.local to do this automatically.")
				}
			}
			break
		}
		var item string
		var details []string
		if l.Repo.ResumeActive {
			item, details = resumeItem, resumeDetails
		} else {
			item, _ = cur.Next(l.SkipItems)
			details = cur.Pick("details", l.SkipItems)
		}
		l.RouteRestore()
		l.RoleLoad(details)
		if err := l.RouteApply(details); err != nil {
			return l.die(err.Error())
		}
		l.ItemVerify = plan.DetailValue("verify", details)
		l.ItemApprove = plan.DetailValue("approve", details)
		details = plan.StripRouteLines(details)
		l.println()
		l.rule()
		l.printf("TASK %d/%s   ·   %d remaining\n", i, countWord(l.C.Count), beforeRemaining)
		l.println(item)
		for _, d := range details {
			l.printf("  %s\n", d)
		}
		l.rule()
		l.TaskPos = fmt.Sprintf("TASK %d/%s", i, countWord(l.C.Count))
		l.TaskItem = item
		l.ItemBegin("item", item)
		l.GraphSync(false)
		gctx := l.GraphContext(item)
		if gctx != "" {
			l.info(fmt.Sprintf("graph: prompt seeded with %d lines of context", strings.Count(gctx, "\n")+1))
		}
		var pr string
		for {
			if !l.Repo.ResumeActive {
				if err := l.Repo.NewWorkBranch("agent", item); err != nil {
					return l.die(err.Error())
				}
				l.Repo.TickItem(item)
			} else {
				l.Repo.RebaseIfPRMerged() // the kept branch's PR may have merged since
			}
			l.RunAgent(prompts.Item(l.itemPromptOptions(), item, strings.Join(details, "\n"), gctx, l.itemRoleText))
			l.Repo.RestoreLockfileDrift()
			l.Repo.RebaseIfPRMerged() // the PR merged under the session: carry the rest to a fresh branch
			l.NudgeUncommitted(item)
			// Verify against GitHub first: a PR for this branch = work definitely happened.
			pr, _ = l.GH.CurrentPR()
			if pr != "" {
				// the gates below take minutes: a PR the session opened armed must not merge meanwhile
				l.PR.Disarm(pr)
			}
			if pr != "" || l.Repo.MadeCommits() {
				l.G.VerifyGate(item)
				l.G.ItemVerifyGate(item, l.ItemVerify)
				l.G.HostVerifyGate()
				pr, _ = l.GH.CurrentPR()
				if l.G.ItemVerifyFailed && pr != "" {
					l.GH.AddLabel(pr, "blocked")
					l.GH.Comment(pr, "The item's own check (`"+l.ItemVerify+"`, from its verify: line in PLAN.md) is still red after one fix session. Labelled blocked.")
				}
				if l.G.HostVerifyFailed && pr != "" {
					l.GH.AddLabel(pr, "blocked")
					if l.G.HostVerifySkipped {
						l.GH.Comment(pr, "Host verification (`"+l.C.HostVerifyCmd+"`) was not run again: the fix session changed a file the host runs, so a human has to look at this PR. Labelled blocked: no CI covers this gate.")
					} else {
						l.GH.Comment(pr, "Host verification (`"+l.C.HostVerifyCmd+"`) is still red after one fix session. Labelled blocked: no CI covers this gate.")
					}
				}
				break
			}
			if l.Sess.TokenCapHit { // the cap is per item: another model would be cut off at once
				break
			}
			if !l.UseFallbackModel() {
				break
			}
			l.Repo.AbandonWorkBranch()
			l.Repo.ResumeActive = false // the resumed branch is gone: the retry starts from the base branch
		}
		if pr == "" {
			if !l.Repo.MadeCommits() {
				l.println()
				l.println("STOPPING: no PR was opened and no commits are visible. The model")
				l.println("may be failing at tool calls — look at the tool list above. If")
				l.println("there are no 'bash' calls, change the model in opencode.json, or")
				l.println("give the loop alternatives:  --fallback-models vendor/a,vendor/b")
				l.Repo.AbandonWorkBranch()
				l.ItemOutcome, l.StopReason = "no-pr", fmt.Sprintf("a session produced no commits and no PR ('%s')", item)
				return 1
			}
			l.syncPRState()
			if l.PR.OpenFromBash(item, l.Repo.CurrentBranch()) {
				pr, _ = l.GH.CurrentPR()
				if l.Repo.LeftoverPR {
					l.info(fmt.Sprintf("the earlier PR had already merged — pushed the remaining commits and opened follow-up #%s from bash", pr))
				} else {
					l.info(fmt.Sprintf("the session opened no PR — pushed and opened #%s from bash, labelled 'blocked'", pr))
				}
			} else {
				l.println()
				l.println("STOPPING: commits exist but no pull request was opened (and pushing from here failed).")
				l.Repo.KeepBranchAndReturn("no PR was opened", "")
				l.println("  To retry: push the branch and open the PR yourself, or delete it and re-run.")
				l.ItemOutcome, l.StopReason = "no-pr-commits", fmt.Sprintf("commits but no pull request ('%s')", item)
				return 1
			}
		}
		l.info(fmt.Sprintf("PR #%s opened", pr))
		l.itemPR = pr
		l.PR.Disarm(pr) // not mergeable until the review, the gates and the risk policy are through
		l.G.ReviewSession(pr, item)
		l.syncPRState()
		if !l.PR.EnsureAutomergeLabel(pr) {
			l.ItemOutcome, l.StopReason = "blocked", fmt.Sprintf("PR #%s is %s — it needs you", pr, l.PR.FlagPhrase())
			if l.C.Wait && !l.C.ContinueOnBlocked {
				l.PR.StopForFlagged(pr)
				return 1
			}
			l.SkipItems = append(l.SkipItems, item)
			l.blocked = append(l.blocked, fmt.Sprintf("#%s (%s): %s", pr, l.PR.Flag, item))
			if l.C.Wait {
				l.info(fmt.Sprintf("PR #%s is %s — it needs a human (continuing: --continue-on-blocked)", pr, l.PR.FlagPhrase()))
				l.Repo.KeepBranchAndReturn("PR needs a human", pr)
			} else {
				l.info(fmt.Sprintf("PR #%s is %s — it needs a human (continuing: --no-wait)", pr, l.PR.FlagPhrase()))
			}
			l.ItemEnd("blocked")
			l.taskBanner("stop", fmt.Sprintf("PR #%s needs a human (%s)", pr, l.PR.Flag))
			continue
		}
		if !l.C.Wait {
			l.info("--no-wait: continuing without waiting for the merge")
			l.info("note: PLAN.md on " + l.C.Base + " is stale; this item is skipped for the rest of the run")
			l.SkipItems = append(l.SkipItems, item)
			opened++
			l.ItemEnd("opened")
			l.taskBanner("stop", fmt.Sprintf("PR #%s opened, not waiting (--no-wait)", pr))
			continue
		}
		l.G.AwaitMergeAndAutofix(pr, item)
		switch l.G.AwaitRC {
		case ghx.Merged:
			l.ItemEnd("merged")
			l.taskBanner("ok", fmt.Sprintf("merged (PR #%s)", pr))
		case ghx.CIFailed:
			fb := l.GH.HeadRef(pr)
			if fb == "" {
				fb = "<branch>"
			}
			l.println()
			l.printf("STOPPING: CI is still failing on PR #%s after %d automatic fix attempt(s).\n", pr, l.G.AwaitFixes)
			l.Repo.KeepBranchAndReturn("CI failing", pr)
			l.println("  Take over on the same branch:")
			l.printf("    git switch %s\n", fb)
			l.println("    ./run.sh --task \"<what to fix>\"")
			l.ItemOutcome, l.StopReason = "ci-failed", fmt.Sprintf("CI is still failing on PR #%s", pr)
			return 1
		case ghx.NeedsUpdate:
			fb := l.GH.HeadRef(pr)
			if fb == "" {
				fb = "<branch>"
			}
			pu := l.GH.URL(pr)
			l.println()
			l.printf("STOPPING: PR #%s is out of date with %s and %d automatic sync attempt(s) did not fix it.\n", pr, l.C.Base, l.G.AwaitSyncs)
			l.printf("  %s   %s\n", l.waitWhy, pu)
			l.Repo.KeepBranchAndReturn("PR conflicts with "+l.C.Base, pr)
			l.println("  Take over on the same branch:")
			l.printf("    git switch %s && git merge origin/%s   # resolve, commit, push\n", fb, l.C.Base)
			l.ItemOutcome, l.StopReason = "not-merged", fmt.Sprintf("PR #%s conflicts with %s", pr, l.C.Base)
			return 1
		default:
			pu := l.GH.URL(pr)
			why := l.waitWhy
			if why == "" {
				why = "no reason recorded"
			}
			if pu == "" {
				pu = "open it on GitHub"
			}
			l.println()
			l.printf("STOPPING: PR #%s did not merge — %s.\n", pr, why)
			l.printf("  Take a look: %s\n", pu)
			l.Repo.KeepBranchAndReturn("PR did not merge", pr)
			unknown := l.waitWhy
			if unknown == "" {
				unknown = "unknown"
			}
			l.ItemOutcome, l.StopReason = "not-merged", fmt.Sprintf("PR #%s did not merge (%s)", pr, unknown)
			return 1
		}

		// ── Accounting: did it tick its box, and did the plan grow? ──
		head := l.GH.HeadRef(pr)
		l.Repo.RestoreLockfileDrift()
		l.Repo.Git("switch", l.C.Base, "--quiet")
		if !l.D.PullVerified() {
			l.println()
			l.printf("WARNING: could not pull %s after the merge (network?). Skipping the\n", l.C.Base)
			l.println("plan accounting rather than reading a stale PLAN.md — the merge itself")
			l.println("succeeded. Run 'git pull' and start the loop again.")
			l.StopReason = fmt.Sprintf("could not pull %s after PR #%s merged", l.C.Base, pr)
			return 1
		}
		// Remote branch is deleted by delete-branch-on-merge; tidy the local copy too.
		if head != "" {
			l.Repo.Git("branch", "-D", head)
		}
		// Ticks must never regress: anything done before this iteration must still be done.
		if sb, err := os.ReadFile(snap); err == nil {
			nb, _ := os.ReadFile(l.C.PlanFile)
			have := map[string]int{}
			for _, x := range tickedLines(string(nb)) {
				have[x]++
			}
			var reverted []string
			for _, x := range tickedLines(string(sb)) {
				if have[x] > 0 {
					have[x]--
				} else {
					reverted = append(reverted, x)
				}
			}
			if len(reverted) > 0 {
				l.println()
				l.println("WARNING: previously ticked item(s) were REVERTED by this merge —")
				l.println("almost certainly a PLAN.md merge conflict resolved wrongly on a")
				l.printf("stale branch. The code for these is already on %s; restore the\n", l.C.Base)
				l.println("ticks (edit PLAN.md on " + l.C.Base + ", commit, push) before continuing:")
				for _, x := range reverted {
					l.printf("    %s\n", x)
				}
				l.StopReason = fmt.Sprintf("PR #%s reverted ticks of earlier items in PLAN.md", pr)
				return 1
			}
		}
		after := loadPlan(l.C.PlanFile)
		ticked := after.DoneCount() - beforeDone
		added := after.Remaining() - beforeRemaining + ticked
		if ticked < 1 {
			l.println()
			l.println("WARNING: the item was not ticked off in PLAN.md, so the next")
			l.println("iteration would pick it up again. Tick it yourself, or stop and")
			l.println("check whether the model is following AGENTS.md.")
			l.StopReason = fmt.Sprintf("the item of PR #%s was not ticked off in PLAN.md", pr)
			return 1
		}
		completed += ticked
		if added > 0 {
			totalAdded += added
			for _, s := range flow.PlanAdditions(snap, l.C.PlanFile) {
				l.println(s)
			}
		}
		lines, n := flow.NewSkills(skillSnap, l.C.SkillsDir)
		for _, s := range lines {
			l.println(s)
		}
		l.skillsAdded += n
		if totalAdded > l.C.MaxGrowth {
			l.println()
			l.printf("STOPPING: the agent has added %d items this run, over the\n", totalAdded)
			l.printf("--max-growth limit of %d. The plan is growing faster than it\n", l.C.MaxGrowth)
			l.println("shrinks, which usually means the items are too broad or the model is")
			l.println("padding. Prune it with:")
			l.println("  ./run.sh --replan")
			l.println("or run with --no-discover to stop it adding anything.")
			l.StopReason = fmt.Sprintf("the plan grew by %d items (over --max-growth %d)", totalAdded, l.C.MaxGrowth)
			return 1
		}
	}
	l.TaskPos = ""
	l.Repo.Git("switch", l.C.Base, "--quiet")
	l.D.PullQuiet()
	final := loadPlan(l.C.PlanFile)
	l.println()
	l.rule()
	l.printf("completed:     %d item(s)\n", completed)
	l.printf("added to plan: %d item(s)\n", totalAdded)
	if l.skillsAdded > 0 {
		l.printf("skills:        %d recorded (./run.sh --skills to review)\n", l.skillsAdded)
	}
	l.printf("plan:          %d done, %d remaining\n", final.DoneCount(), final.Remaining())
	if l.Sess.RunCost > 0 {
		budget := ""
		if l.C.MaxCost != "" {
			budget = " of $" + l.C.MaxCost + " budget"
		}
		l.printf("cost:          $%s%s (as reported by the engine)\n", fmtCost(l.Sess.RunCost), budget)
	}
	if len(l.blocked) > 0 {
		l.println("blocked:       these PRs need you (the items stay open in the plan):")
		for _, b := range l.blocked {
			l.printf("                 %s\n", b)
		}
	}
	l.DoneNote = fmt.Sprintf("%d item(s) done — plan: %d done, %d remaining", completed, final.DoneCount(), final.Remaining())
	if len(l.blocked) > 0 {
		l.StopReason = "a PR needs a human (--continue-on-blocked kept the run going)"
		return 1
	}
	if stuck && completed == 0 && opened == 0 {
		// nothing ran and nothing can: say so in the exit code (a finished plan stays 0; so does a run that
		// did some work before it ran out of runnable items)
		l.StopReason = "no item can run: every open item is blocked or waits on a dependency"
		return 1
	}
	if n, ok := final.Next(nil); ok {
		l.printf("next:          %s\n", n)
	}
	return 0
}

func fmtCost(c float64) string { return fmt.Sprintf("%.4f", c) }
