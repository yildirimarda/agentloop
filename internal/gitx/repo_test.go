package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/oracle"
)

func sh(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// newRepo makes a bare "GitHub" and a clone with PLAN.md on main.
func newRepo(t *testing.T) (*Repo, string, *[]string) {
	t.Helper()
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	root := t.TempDir()
	bare, dir := filepath.Join(root, "remote.git"), filepath.Join(root, "proj")
	sh(t, root, "git", "init", "-q", "--bare", "-b", "main", bare)
	sh(t, root, "git", "clone", "-q", bare, dir)
	os.WriteFile(filepath.Join(dir, "PLAN.md"), []byte("# Plan\n- [ ] first item\n- [ ] second item\n"), 0o644)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-q", "-m", "init")
	sh(t, dir, "git", "branch", "-M", "main")
	sh(t, dir, "git", "push", "-q", "-u", "origin", "main")
	var ghCalls []string
	run := &execx.Fake{}
	run.Handler = func(c execx.Cmd) execx.Result {
		if c.Name == "docker" { // the container runs git against the same checkout, and gh answers from a script
			i := 0
			for k, a := range c.Args {
				if a == "agent" {
					i = k
				}
			}
			rest := c.Args[i+1:]
			if rest[0] == "git" {
				return execx.OS{}.Run(execx.Cmd{Name: "git", Args: rest[1:], Dir: dir})
			}
			ghCalls = append(ghCalls, strings.Join(rest, " "))
			return execx.Result{}
		}
		return execx.OS{}.Run(execx.Cmd{Name: c.Name, Args: c.Args, Dir: c.Dir, Env: []string{"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t"}})
	}
	d := &dockerx.Docker{Run: run, Cfg: dockerx.Config{Image: "agent", RepoDir: dir, RunID: "1"}}
	var infos []string
	r := &Repo{Run: run, Dir: dir, Base: "main", Mode: "plan", Plan: "PLAN.md", D: d, GH: &ghx.Client{D: d},
		Info: func(s string) { infos = append(infos, s) }, Now: func() time.Time { return time.Date(2026, 12, 31, 9, 5, 7, 0, time.UTC) }}
	return r, dir, &infos
}

func TestSlugAgainstTheShell(t *testing.T) {
	for _, in := range []string{"Add the First Feature!", "  --weird__ text -- ", "", "x", "a very long item text that goes on and on well past forty characters ok", "ÜBER déjà vu 42"} {
		out, _ := exec.Command("bash", "-c", `printf '%s' "$1" | tr '[:upper:]' '[:lower:]' | sed -E 's/[^a-z0-9]+/-/g; s/^-+//; s/-+$//' | cut -c1-40`, "x", in).Output()
		if got := Slug(in); got != strings.TrimSuffix(string(out), "\n") {
			t.Errorf("%q: go %q bash %q", in, got, out)
		}
	}
}

func TestNewWorkBranchAndTick(t *testing.T) {
	r, dir, infos := newRepo(t)
	if err := r.NewWorkBranch("agent", "first item"); err != nil {
		t.Fatal(err)
	}
	if r.WorkBranch != "agent/first-item-1231090507" || r.CurrentBranch() != r.WorkBranch || (*infos)[0] != "work branch: agent/first-item-1231090507" {
		t.Fatalf("%q %v", r.WorkBranch, *infos)
	}
	start := r.BranchBase
	r.TickItem("first item")
	b, _ := os.ReadFile(filepath.Join(dir, "PLAN.md"))
	if string(b) != "# Plan\n- [x] first item\n- [ ] second item\n" {
		t.Fatalf("%q", b)
	}
	if r.BranchBase == start || sh(t, dir, "git", "log", "-1", "--format=%s") != "chore: tick plan item (loop-managed; lands only when this PR merges)" {
		t.Fatal("the tick must be committed on the work branch")
	}
	if r.MadeCommits() {
		t.Fatal("the tick is the base: nothing beyond it yet")
	}
	os.WriteFile(filepath.Join(dir, "x.txt"), []byte("x"), 0o644)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-q", "-m", "feat: x")
	if !r.MadeCommits() {
		t.Fatal("a commit after the tick counts")
	}
	r.TickItem("no such item")
	// a second branch in the same second meets the first one
	sh(t, dir, "git", "switch", "-q", "main")
	r.NewWorkBranch("agent", "first item")
	if r.WorkBranch != "agent/first-item-1231090507-2" {
		t.Fatalf("%q", r.WorkBranch)
	}
}

func TestTickIsExactNotAPrefix(t *testing.T) {
	r, dir, _ := newRepo(t)
	os.WriteFile(filepath.Join(dir, "PLAN.md"), []byte("- [ ] Add tests for the parser\n- [ ] Add tests\n"), 0o644)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-q", "-m", "plan")
	r.NewWorkBranch("agent", "x")
	r.TickItem("Add tests")
	b, _ := os.ReadFile(filepath.Join(dir, "PLAN.md"))
	if string(b) != "- [ ] Add tests for the parser\n- [x] Add tests\n" {
		t.Fatalf("%q", b)
	}
}

func TestRestoreLockfileDrift(t *testing.T) {
	r, dir, _ := newRepo(t)
	os.WriteFile(filepath.Join(dir, "uv.lock"), []byte("a"), 0o644)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-q", "-m", "lock")
	os.WriteFile(filepath.Join(dir, "uv.lock"), []byte("changed"), 0o644)
	if !r.RestoreLockfileDrift() || r.Dirty() {
		t.Fatal("a regenerated lockfile alone must be restored")
	}
	os.WriteFile(filepath.Join(dir, "uv.lock"), []byte("changed"), 0o644)
	os.WriteFile(filepath.Join(dir, "PLAN.md"), []byte("edited"), 0o644)
	if r.RestoreLockfileDrift() || !r.Dirty() {
		t.Fatal("other dirty files mean real work: leave everything")
	}
	sh(t, dir, "git", "checkout", "-q", "--", ".")
	os.WriteFile(filepath.Join(dir, "new.lock"), []byte("x"), 0o644)
	if r.RestoreLockfileDrift() {
		t.Fatal("untracked files are not drift")
	}
}

func TestDetectBaseBranch(t *testing.T) {
	r, dir, _ := newRepo(t)
	if got := r.DetectBaseBranch(); got != "main" {
		t.Fatalf("%q", got)
	}
	sh(t, dir, "git", "remote", "set-head", "origin", "-d")
	sh(t, dir, "git", "switch", "-q", "-c", "weird")
	sh(t, dir, "git", "branch", "-D", "main")
	sh(t, dir, "git", "update-ref", "-d", "refs/remotes/origin/main")
	if got := r.DetectBaseBranch(); got != "weird" {
		t.Fatalf("no remote branches: the current branch is the answer, got %q", got)
	}
}

func TestRebaseIfPRMerged(t *testing.T) {
	r, dir, infos := newRepo(t)
	r.NewWorkBranch("agent", "first item")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-q", "-m", "feat: a")
	oid := sh(t, dir, "git", "rev-parse", "HEAD")
	// the PR merged (squash: main gets the same change as a new commit), then a late commit lands on the old branch
	sh(t, dir, "git", "push", "-q", "origin", "HEAD")
	os.WriteFile(filepath.Join(dir, "late.txt"), []byte("late"), 0o644)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-q", "-m", "fix: late follow-up")
	orig := r.CurrentBranch()
	r.D.Run.(*execx.Fake).Handler = func(c execx.Cmd) execx.Result {
		if c.Name != "docker" {
			return execx.OS{}.Run(c)
		}
		i := 0
		for k, a := range c.Args {
			if a == "agent" {
				i = k
			}
		}
		rest := c.Args[i+1:]
		if rest[0] == "gh" {
			return execx.Result{Stdout: "MERGED " + oid + " 12\n"}
		}
		return execx.OS{}.Run(execx.Cmd{Name: "git", Args: rest[1:], Dir: dir})
	}
	if !r.RebaseIfPRMerged() {
		t.Fatalf("it should have moved the late commit: %v", *infos)
	}
	if r.WorkBranch != orig+"-next" || r.CurrentBranch() != orig+"-next" || !r.LeftoverPR {
		t.Fatalf("%q %q %v", r.WorkBranch, r.CurrentBranch(), r.LeftoverPR)
	}
	if sh(t, dir, "git", "log", "-1", "--format=%s") != "fix: late follow-up" {
		t.Fatal("the late commit must sit on the new branch")
	}
	if _, err := os.Stat(filepath.Join(dir, "a.txt")); err == nil {
		t.Fatal("the merged PR's own commit must not be repeated on the new branch")
	}
	if !strings.Contains(strings.Join(*infos, "\n"), "PR #12 of "+orig+" already merged") {
		t.Fatalf("%v", *infos)
	}
}

// The closing hints must be the ones run.sh prints.
func TestKeepBranchAndReturnAgainstBash(t *testing.T) {
	src, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	fn := regexp.MustCompile(`(?ms)^keep_branch_and_return\(\) \{.*?^\}`).FindString(string(src))
	for _, c := range []struct {
		mode, why, pr string
		dirty         bool
	}{{"plan", "the session failed", "", false}, {"plan", "", "7", true}, {"task", "x", "9", false}} {
		r, dir, _ := newRepo(t)
		r.Mode = c.mode
		r.NewWorkBranch("agent", "first item")
		if c.dirty {
			os.WriteFile(filepath.Join(dir, "dirty.txt"), []byte("d"), 0o644)
		}
		var got []string
		r.Out = func(s string) { got = append(got, s) }
		// bash on an identical copy of the repository
		dir2 := t.TempDir()
		sh(t, ".", "cp", "-R", dir+"/.", dir2)
		script := fn + "\nBASE_BRANCH=main MODE=" + c.mode + "\nkeep_branch_and_return \"$1\" \"$2\"\n"
		cmd := exec.Command("bash", "-c", script, "x", c.why, c.pr)
		cmd.Dir = dir2
		want, _ := cmd.Output()
		r.KeepBranchAndReturn(c.why, c.pr)
		if g := strings.Join(got, "\n") + "\n"; g != string(want) {
			t.Errorf("%+v:\n--- go\n%s--- bash\n%s", c, g, want)
		}
		if r.CurrentBranch() != "main" || r.KeptBranch == "" {
			t.Errorf("%+v: not back on main", c)
		}
	}
}

func TestAbandonWorkBranch(t *testing.T) {
	r, dir, _ := newRepo(t)
	r.NewWorkBranch("agent", "first item")
	br := r.WorkBranch
	r.AbandonWorkBranch()
	if r.CurrentBranch() != "main" || exec.Command("git", "-C", dir, "rev-parse", "--verify", "-q", "refs/heads/"+br).Run() == nil {
		t.Fatal("a clean empty branch is removed")
	}
	r.NewWorkBranch("agent", "second item")
	os.WriteFile(filepath.Join(dir, "d.txt"), []byte("d"), 0o644)
	var out []string
	r.Out = func(s string) { out = append(out, s) }
	r.AbandonWorkBranch()
	if r.KeptBranch != r.WorkBranch || len(out) == 0 || sh(t, dir, "git", "stash", "list") == "" {
		t.Fatal("a dirty branch is kept and its changes stashed")
	}
	r.NewWorkBranch("agent", "third item")
	r.ResumeActive = true
	r.KeptBranch = ""
	r.AbandonWorkBranch()
	if r.KeptBranch == "" {
		t.Fatal("a resumed branch is never deleted")
	}
}

func TestPruneMergedBranches(t *testing.T) {
	r, dir, infos := newRepo(t)
	sh(t, dir, "git", "switch", "-q", "-c", "gone-branch")
	sh(t, dir, "git", "push", "-q", "-u", "origin", "gone-branch")
	sh(t, dir, "git", "switch", "-q", "main")
	sh(t, dir, "git", "push", "-q", "origin", "--delete", "gone-branch")
	r.D.Run.(*execx.Fake).Handler = func(c execx.Cmd) execx.Result {
		for k, a := range c.Args {
			if a == "agent" {
				rest := c.Args[k+1:]
				if rest[0] == "gh" {
					if strings.Contains(strings.Join(rest, " "), "headRefOid") {
						return execx.Result{Stdout: strings.TrimSpace(sh(t, dir, "git", "rev-parse", "gone-branch")) + "\n"}
					}
					return execx.Result{Stdout: "MERGED\n"}
				}
				return execx.OS{}.Run(execx.Cmd{Name: "git", Args: rest[1:], Dir: dir})
			}
		}
		return execx.OS{}.Run(execx.Cmd{Name: c.Name, Args: c.Args, Dir: c.Dir})
	}
	r.PruneMergedBranches()
	if exec.Command("git", "-C", dir, "rev-parse", "--verify", "-q", "refs/heads/gone-branch").Run() == nil {
		t.Fatal("the branch should be deleted")
	}
	if got := strings.Join(*infos, "|"); got != "housekeeping: deleted 1 local branch(es) whose pull request already merged" {
		t.Fatalf("%q", got)
	}
}

func TestPruneKeepsABranchWithUnmergedCommits(t *testing.T) {
	r, dir, _ := newRepo(t)
	sh(t, dir, "git", "switch", "-q", "-c", "gone-branch")
	sh(t, dir, "git", "push", "-q", "-u", "origin", "gone-branch")
	sh(t, dir, "git", "switch", "-q", "main")
	sh(t, dir, "git", "push", "-q", "origin", "--delete", "gone-branch")
	r.D.Run.(*execx.Fake).Handler = func(c execx.Cmd) execx.Result {
		for k, a := range c.Args {
			if a == "agent" {
				rest := c.Args[k+1:]
				if rest[0] == "gh" {
					if strings.Contains(strings.Join(rest, " "), "headRefOid") {
						return execx.Result{Stdout: "0000000000000000000000000000000000000000\n"} // GitHub merged another tip
					}
					return execx.Result{Stdout: "MERGED\n"}
				}
				return execx.OS{}.Run(execx.Cmd{Name: "git", Args: rest[1:], Dir: dir})
			}
		}
		return execx.OS{}.Run(execx.Cmd{Name: c.Name, Args: c.Args, Dir: c.Dir})
	}
	r.PruneMergedBranches()
	if exec.Command("git", "-C", dir, "rev-parse", "--verify", "-q", "refs/heads/gone-branch").Run() != nil {
		t.Fatal("a branch with commits GitHub did not merge must stay")
	}
}

// A branch name that comes from outside must never be read as an option.
func TestSwitchBranchRefusesOptionLikeNames(t *testing.T) {
	r, dir, _ := newRepo(t)
	sh(t, dir, "git", "branch", "feature")
	for _, bad := range []string{"", "-c", "--orphan", "a..b", "x y", "-q"} {
		if r.SwitchBranch(bad) {
			t.Errorf("%q was accepted", bad)
		}
	}
	if !r.SwitchBranch("feature") || sh(t, dir, "git", "rev-parse", "--abbrev-ref", "HEAD") != "feature" {
		t.Fatal("a valid branch must switch")
	}
}
