package gitx

import (
	"fmt"
	"strings"
)

// DetectBaseBranch is detect_base_branch: origin/HEAD, else origin/main or origin/master,
// else the branch checked out now; "main" when nothing says.
func (r *Repo) DetectBaseBranch() string {
	b := r.gitOut("symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD")
	b = strings.TrimPrefix(b, "origin/")
	if b == "" {
		switch {
		case r.Git("show-ref", "--verify", "--quiet", "refs/remotes/origin/main").OK():
			b = "main"
		case r.Git("show-ref", "--verify", "--quiet", "refs/remotes/origin/master").OK():
			b = "master"
		default:
			b = r.CurrentBranch()
		}
	}
	if b == "" || b == "HEAD" {
		b = "main"
	}
	return b
}

// RebaseIfPRMerged moves work done after a PR merged onto a fresh branch from the default branch.
// A branch's PR can merge while the session that opened it is still working (the "automated"
// label makes GitHub merge as soon as CI is green); commits made after that point sit on the old
// branch, whose history now differs from the squash commit. Returns true when it moved something.
func (r *Repo) RebaseIfPRMerged() bool {
	orig := r.CurrentBranch()
	if orig == "" || orig == r.Base || orig == "HEAD" {
		return false
	}
	res := r.D.GH("pr", "view", "--json", "state,headRefOid,number", "-q", `[.state, .headRefOid, (.number|tostring)] | join(" ")`)
	f := strings.Fields(res.Stdout)
	if len(f) < 2 || f[0] != "MERGED" {
		return false
	}
	oid, num := f[1], ""
	if len(f) > 2 {
		num = f[2]
	}
	if !r.Git("cat-file", "-e", oid+"^{commit}").OK() {
		return false
	}
	extra := strings.Fields(r.gitOut("rev-list", "--reverse", oid+"..HEAD"))
	if len(extra) == 0 && !r.Dirty() {
		return false // nothing beyond the merged PR
	}
	if !r.D.InContainer("git", "fetch", "-q", "origin", r.Base).OK() {
		return false
	}
	if !r.Git("rev-parse", "-q", "--verify", "origin/"+r.Base).OK() {
		return false
	}
	r.info(fmt.Sprintf("PR #%s of %s already merged, but the branch has work it did not contain — moving that onto a fresh branch from %s", num, orig, r.Base))
	stashed := false
	if r.Dirty() {
		stashed = r.stashPush("agentloop: carry across merged PR #" + num)
	}
	pop := func() {
		if stashed {
			r.Git("stash", "pop", "-q")
		}
	}
	nw, n := orig+"-next", 1
	for r.Git("rev-parse", "-q", "--verify", "refs/heads/"+nw).OK() {
		n++
		nw = fmt.Sprintf("%s-next%d", orig, n)
	}
	if !r.Git("switch", "-q", "-c", nw, "origin/"+r.Base).OK() {
		pop()
		return false
	}
	for _, c := range extra {
		if r.Git("cherry-pick", c).OK() {
			continue
		}
		if r.gitOut("diff", "--name-only", "--diff-filter=U") == "" {
			if r.Git("cherry-pick", "--skip").OK() { // became empty: already on the default branch
				continue
			}
			// anything else (a merge commit, say) is not dropped silently: fall through to "could not move cleanly"
		}
		r.Git("cherry-pick", "--abort")
		r.Git("switch", "-q", orig)
		r.Git("branch", "-D", nw)
		pop()
		r.info(fmt.Sprintf("could not move %s cleanly — left everything on %s for you", r.gitOut("log", "--oneline", "-1", c), orig))
		return false
	}
	if stashed && !r.Git("stash", "pop", "-q").OK() {
		r.info("could not reapply the uncommitted changes — they are in: git stash list")
	}
	r.WorkBranch = nw
	r.BranchBase = r.gitOut("rev-parse", "origin/"+r.Base)
	r.LeftoverPR = true
	r.info(fmt.Sprintf("continuing on %s (the old branch %s is kept)", nw, orig))
	return true
}

// AbandonWorkBranch tries to leave the repo on a clean default branch after a failed or empty
// session. It is only safe when the tree is clean; otherwise the work is kept (never destroyed).
func (r *Repo) AbandonWorkBranch() {
	if r.WorkBranch == "" {
		return
	}
	if r.ResumeActive { // a resumed branch holds earlier work: never delete it
		r.KeepBranchAndReturn("the resumed session produced nothing", "")
		return
	}
	if !r.Dirty() {
		if !r.Git("switch", r.Base, "--quiet").OK() {
			r.info(fmt.Sprintf("could not switch back to %s — left %s in place", r.Base, r.WorkBranch))
			return
		}
		r.Git("branch", "-D", r.WorkBranch)
		r.info(fmt.Sprintf("cleaned up: back on %s, removed %s", r.Base, r.WorkBranch))
		return
	}
	r.KeepBranchAndReturn("the session left uncommitted changes", "")
}

// KeepBranchAndReturn leaves the checkout on a clean default branch but KEEPS the work branch,
// and says how to continue, look at it or throw it away. Uncommitted changes are stashed, never
// discarded. Also used by the Ctrl+C handler.
func (r *Repo) KeepBranchAndReturn(why, pr string) {
	br := r.CurrentBranch()
	if br == "" || br == r.Base || br == "main" || br == "master" || br == "HEAD" {
		return
	}
	stashed := false
	if r.Dirty() {
		stashed = r.stashPush("agentloop: leftovers from " + br)
	}
	r.out("")
	opt := func(s, v string) string {
		if v == "" {
			return ""
		}
		return fmt.Sprintf(s, v)
	}
	if !r.Git("switch", r.Base, "--quiet").OK() {
		r.out(fmt.Sprintf("  Could not switch back to %s%s; still on %s.", r.Base, opt(" (%s)", why), br))
		r.out("  Check:  git status")
		if stashed {
			r.out("  Your uncommitted changes are in:  git stash list")
		}
		return
	}
	r.KeptBranch = br
	r.out(fmt.Sprintf("  Back on %s%s — the work branch is kept:", r.Base, opt(" (%s)", why)))
	r.out(fmt.Sprintf("    branch:    %s%s", br, opt("   (PR #%s)", pr)))
	if r.Mode == "plan" {
		r.out("    CONTINUE it (the usual choice):")
		r.out("      ./run.sh --resume " + br)
		leftovers := ""
		if stashed {
			leftovers = ", re-applies the stashed leftovers,"
		}
		r.out("        switches to the branch" + leftovers + " and tells the")
		r.out(fmt.Sprintf("        session to pick the item up where it stopped. Run it from %s with a", r.Base))
		r.out("        clean tree (git status); flags such as --engine / --model still apply.")
		r.out("      ./run.sh --resume " + br + " all     afterwards keep going through the whole plan")
		r.out("      ./run.sh --resume " + br + " 5       or: the resumed item plus up to 4 more")
		r.out("      (the branch name can be left out: it picks the newest agent/ branch)")
	}
	r.out("    look at it:    git switch " + br)
	r.out("    throw it away: git branch -D " + br + opt("  &&  gh pr close %s --delete-branch", pr))
	r.out(fmt.Sprintf("    or just start again from %s:  ./run.sh   (add --task \"...\" for a one-off)", r.Base))
	if stashed {
		r.out("    uncommitted leftovers were stashed:  git stash list   (--resume applies them; by hand: git stash pop)")
	}
}

// stashPush stashes the uncommitted changes and says whether a stash was really made: git also exits 0
// when there was nothing to save, and popping then would apply an older, unrelated stash.
func (r *Repo) stashPush(msg string) bool {
	before := r.gitOut("rev-parse", "-q", "--verify", "refs/stash")
	if !r.Git("stash", "push", "-u", "-q", "-m", msg).OK() {
		return false
	}
	return r.gitOut("rev-parse", "-q", "--verify", "refs/stash") != before
}
