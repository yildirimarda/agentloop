package gitx

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
)

// LockfilesRE matches the lockfiles that tools regenerate behind a manifest's back.
var LockfilesRE = regexp.MustCompile(`(^|/)(uv\.lock|poetry\.lock|Pipfile\.lock|package-lock\.json|pnpm-lock\.yaml|yarn\.lock|Cargo\.lock|Gemfile\.lock|composer\.lock|go\.sum)$`)

// Repo is the checkout the loop works in. The fields after Base are the state run.sh keeps in
// globals (WORK_BRANCH, BRANCH_BASE, KEPT_BRANCH, LEFTOVER_PR, RESUME_ACTIVE).
type Repo struct {
	Run  execx.Runner
	Dir  string
	Base string // the default branch
	Mode string // "plan" for the plan loop: it changes the resume hints
	Plan string // PLAN.md path relative to Dir
	Info func(string)
	Out  func(string) // a line of the closing hints (stdout in bash)
	Now  func() time.Time
	D    *dockerx.Docker
	GH   *ghx.Client

	WorkBranch, BranchBase, KeptBranch string
	LeftoverPR, ResumeActive           bool
	ResumeBranch                       string
	baseline                           map[string][]string // .git/config settings before any session
	hadWorktreeConfig                  bool
}

func (r *Repo) info(s string) {
	if r.Info != nil {
		r.Info(s)
	}
}
func (r *Repo) out(s string) {
	if r.Out != nil {
		r.Out(s)
	}
}
func (r *Repo) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

// Git runs git in the checkout.
func (r *Repo) Git(args ...string) execx.Result {
	return r.Run.Run(execx.Cmd{Name: "git", Args: args, Dir: r.Dir, Env: TrustedGitEnv(r.Dir)})
}

// TrustedGitEnv: see execx.TrustedGitEnv.
func TrustedGitEnv(dir string) []string { return execx.TrustedGitEnv(dir) }

func (r *Repo) gitOut(args ...string) string { return strings.TrimRight(r.Git(args...).Stdout, "\n") }

// Dirty reports uncommitted changes (git status --porcelain is not empty).
func (r *Repo) Dirty() bool { return r.gitOut("status", "--porcelain") != "" }

// CurrentBranch is `git rev-parse --abbrev-ref HEAD`.
func (r *Repo) CurrentBranch() string { return r.gitOut("rev-parse", "--abbrev-ref", "HEAD") }

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// Slug turns an item text into the part of a branch name that describes it: lower case,
// runs of other characters as single hyphens, no hyphen at either end, 40 characters at most.
func Slug(text string) string {
	s := strings.Trim(nonAlnum.ReplaceAllString(strings.ToLower(text), "-"), "-")
	if len(s) > 40 {
		s = s[:40]
	}
	return s
}

// NewWorkBranch creates and switches to a branch named prefix[/slug]-MMDDhhmmss; a retry within
// the same second (model fallback) may meet a kept branch and gets -2, -3, ...
func (r *Repo) NewWorkBranch(prefix, text string) error {
	branch := prefix
	if s := Slug(text); s != "" {
		branch += "/" + s
	}
	branch += "-" + r.now().Format("0102150405")
	base, n := branch, 1
	for r.Git("rev-parse", "-q", "--verify", "refs/heads/"+branch).OK() {
		n++
		branch = fmt.Sprintf("%s-%d", base, n)
	}
	if !r.Git("switch", "-c", branch).OK() {
		return fmt.Errorf("could not create work branch %s", branch)
	}
	r.WorkBranch = branch
	r.BranchBase = r.gitOut("rev-parse", "HEAD")
	r.info("work branch: " + branch)
	return nil
}

// TickItem ticks the item in PLAN.md and commits it on the work branch, so the tick reaches the
// default branch only if the PR merges. It does nothing when the item is not found.
func (r *Repo) TickItem(item string) {
	if item == "" || r.Plan == "" {
		return
	}
	path := filepath.Join(r.Dir, r.Plan)
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	text := string(b)
	ls := strings.Split(text, "\n")
	ln := -1
	for i, l := range ls {
		// the whole item text, not a prefix of a longer one ("Add tests" must not tick "Add tests for X")
		if t := strings.TrimLeft(l, " \t"); strings.HasPrefix(t, "- [ ] ") && strings.TrimSpace(t[len("- [ ] "):]) == strings.TrimSpace(item) {
			ln = i
			break
		}
	}
	if ln < 0 {
		return
	}
	ls[ln] = strings.Replace(ls[ln], "- [ ]", "- [x]", 1)
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode()
	}
	if err := os.WriteFile(path, []byte(strings.Join(ls, "\n")), mode); err != nil {
		return
	}
	r.Git("add", r.Plan)
	r.Git("commit", "-q", "-m", "chore: tick plan item (loop-managed; lands only when this PR merges)")
	r.BranchBase = r.gitOut("rev-parse", "HEAD")
}

// MadeCommits reports commits beyond where the work branch started.
func (r *Repo) MadeCommits() bool {
	base := r.BranchBase
	if base == "" {
		base = "origin/" + r.Base
	}
	return r.gitOut("log", "--oneline", base+"..HEAD") != ""
}

// SwitchBranch switches to a branch whose name came from outside (a PR's head ref, a flag): a name that
// starts with "-" or is not a valid branch name is refused instead of being read as an option.
func (r *Repo) SwitchBranch(name string) bool {
	if name == "" || strings.HasPrefix(name, "-") || !r.Git("check-ref-format", "--branch", name).OK() {
		return false
	}
	return r.Git("switch", "--quiet", name).OK()
}

// RestoreLockfileDrift puts lockfiles back when they are the only dirty files and none is new:
// a tool regenerated them behind the manifest's back. It reports whether it restored anything.
func (r *Repo) RestoreLockfileDrift() bool {
	st := r.gitOut("status", "--porcelain")
	if st == "" {
		return false
	}
	var paths []string
	for _, l := range strings.Split(st, "\n") {
		if strings.HasPrefix(l, "??") {
			return false
		}
		p := l
		if len(l) >= 4 {
			p = l[3:]
		}
		if !LockfilesRE.MatchString(p) {
			return false
		}
		paths = append(paths, p)
	}
	for _, p := range paths {
		if !r.Git("checkout", "-q", "--", p).OK() {
			return false
		}
	}
	r.info(fmt.Sprintf("restored lockfile drift (%s): a tool regenerated it behind the manifest's back.", strings.Join(paths, " ")))
	r.info("  To keep such changes, commit them on a branch (git checkout -b chore/sync-lock && git commit -am 'chore: sync lockfile').")
	return true
}

// PruneMergedBranches deletes local branches whose upstream is gone and whose PR merged.
func (r *Repo) PruneMergedBranches() {
	cur := r.CurrentBranch()
	if !r.D.InContainer("git", "fetch", "-q", "--prune", "origin").OK() {
		return
	}
	n := 0
	for _, l := range strings.Split(r.gitOut("for-each-ref", "--format=%(refname:short) %(upstream:track)", "refs/heads/"), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 || f[1] != "[gone]" {
			continue
		}
		b := f[0]
		if b == cur || b == r.Base || b == r.ResumeBranch {
			continue
		}
		if r.GH.State(b) != "MERGED" {
			continue
		}
		// only a branch whose tip is what GitHub merged: commits made after the merge (left by a failed
		// rebase) exist nowhere else
		if tip := strings.TrimSpace(r.gitOut("rev-parse", b)); tip == "" || r.GH.HeadSHA(b) != tip {
			r.info("housekeeping: kept " + b + " (its pull request merged, but the branch has commits GitHub did not merge)")
			continue
		}
		if r.Git("branch", "-D", b).OK() {
			n++
		}
	}
	if n > 0 {
		r.info(fmt.Sprintf("housekeeping: deleted %d local branch(es) whose pull request already merged", n))
	}
}
