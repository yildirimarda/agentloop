package flow

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/gitx"
	"github.com/yildirimarda/agentloop/internal/prompts"
)

type gateEnv struct {
	g       *Gates
	host    *execx.Fake
	infos   []string
	outs    []string
	prompts []string
	escOn   int
	escOff  int
	dir     string
	answer  func(call string) execx.Result // what the container answers to "gh ..." and "bash -lc ..."
	onAgent func()                         // what the fake session does
}

func sh(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func newGates(t *testing.T) *gateEnv {
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"} {
		t.Setenv(k, v)
	}
	root := t.TempDir()
	bare, dir := filepath.Join(root, "remote.git"), filepath.Join(root, "proj")
	sh(t, root, "git", "init", "-q", "--bare", "-b", "main", bare)
	sh(t, root, "git", "clone", "-q", bare, dir)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-q", "-m", "init")
	sh(t, dir, "git", "branch", "-M", "main")
	sh(t, dir, "git", "push", "-q", "-u", "origin", "main")
	e := &gateEnv{dir: dir, host: &execx.Fake{}}
	run := &execx.Fake{}
	run.Handler = func(c execx.Cmd) execx.Result {
		if c.Name == "git" {
			return execx.OS{}.Run(c)
		}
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
		if e.answer != nil {
			return e.answer(strings.Join(rest, " "))
		}
		return execx.Result{}
	}
	d := &dockerx.Docker{Run: run, Cfg: dockerx.Config{Image: "agent", RepoDir: dir, RunID: "1"}, Sleep: func(time.Duration) {}}
	gh := &ghx.Client{D: d}
	repo := &gitx.Repo{Run: run, Dir: dir, Base: "main", D: d, GH: gh}
	e.g = &Gates{D: d, Host: e.host, HostDir: dir, GH: gh, Repo: repo, Base: "main", CIRetries: 1,
		Info: func(s string) { e.infos = append(e.infos, s) }, Out: func(s string) { e.outs = append(e.outs, s) },
		RunAgent: func(p string) int {
			e.prompts = append(e.prompts, p)
			if e.onAgent != nil {
				e.onAgent()
			}
			return 0
		},
		EscalateOn: func() { e.escOn++ }, EscalateOff: func() { e.escOff++ },
		SetModel: func(m string) func() {
			e.infos = append(e.infos, "model "+m)
			return func() { e.infos = append(e.infos, "model restored") }
		}}
	return e
}

func TestVerifyGateGivesOneFixSession(t *testing.T) {
	e := newGates(t)
	e.g.VerifyCmd = "make test"
	n := 0
	e.answer = func(call string) execx.Result {
		if call == "bash -lc make test" {
			n++
			if n == 1 {
				return execx.Result{Code: 2, Stdout: "FAILED test_a\n"}
			}
		}
		return execx.Result{}
	}
	e.g.VerifyGate("Add the thing")
	if e.g.VerifyFailed || n != 2 || len(e.prompts) != 1 || e.escOn != 1 || e.escOff != 1 {
		t.Fatalf("failed %v runs %d prompts %d esc %d/%d", e.g.VerifyFailed, n, len(e.prompts), e.escOn, e.escOff)
	}
	if want := prompts.VerifyFix("main", "Add the thing", "make test", "FAILED test_a"); e.prompts[0] != want {
		t.Fatalf("%q", e.prompts[0])
	}
	if got := strings.Join(e.infos, "|"); got != "verify: make test|verify: make test|verify: passed" {
		t.Fatalf("%q", got)
	}
	if e.outs[1] != Rule || e.outs[2] != "verify failed (exit 2) — one local fix session" {
		t.Fatalf("%q", e.outs)
	}
	// still red after the fix: CI will decide
	e2 := newGates(t)
	e2.g.VerifyCmd = "make test"
	e2.answer = func(call string) execx.Result { return execx.Result{Code: 1} }
	e2.g.VerifyGate("x")
	if !e2.g.VerifyFailed || len(e2.prompts) != 1 || e2.infos[len(e2.infos)-1] != "verify: still failing after the fix session — CI will decide" {
		t.Fatalf("%v %v", e2.g.VerifyFailed, e2.infos)
	}
	if want := prompts.VerifyFix("main", "x", "make test", "<no output>"); e2.prompts[0] != want {
		t.Fatalf("an empty output is said so: %q", e2.prompts[0])
	}
	// no command, no gate
	e3 := newGates(t)
	e3.g.VerifyGate("x")
	if len(e3.infos) != 0 {
		t.Fatal("nothing to verify")
	}
}

func TestItemAndHostGates(t *testing.T) {
	e := newGates(t)
	e.answer = func(call string) execx.Result { return execx.Result{Code: 1, Stdout: "red\n"} }
	e.g.VerifyFailed = true
	e.g.ItemVerifyGate("item", "pytest tests/x")
	e.g.HostCmd = "xcodebuild test"
	e.g.HostVerifyGate()
	if len(e.prompts) != 0 || e.g.ItemVerifyFailed || e.g.HostVerifyFailed || e.infos[0] != "item verify: skipped (the project gate is red)" || e.infos[1] != "host verify: skipped (the Docker gate is red)" {
		t.Fatalf("%v %v", e.prompts, e.infos)
	}
	e.infos = nil
	e.g.VerifyFailed = false
	e.g.ItemVerifyGate("item", "pytest tests/x")
	if !e.g.ItemVerifyFailed || e.infos[len(e.infos)-1] != "item verify: still failing after the fix session — flagging the PR blocked" || !strings.Contains(e.prompts[0], "pytest tests/x") {
		t.Fatalf("%v", e.infos)
	}
	// the host gate runs on the host, in the project directory, through bash -lc
	n := 0
	e.host.Handler = func(c execx.Cmd) execx.Result {
		n++
		if n == 1 {
			return execx.Result{Code: 65, Stdout: "build failed\n"}
		}
		return execx.Result{}
	}
	e.prompts, e.infos = nil, nil
	e.g.HostVerifyGate()
	if e.g.HostVerifyFailed || len(e.prompts) != 1 || e.host.Calls[0].Name != "bash" || e.host.Calls[0].Args[0] != "-lc" || e.host.Calls[0].Dir != e.dir {
		t.Fatalf("%+v", e.host.Calls)
	}
	if want := prompts.HostVerifyFix("main", "xcodebuild test", "build failed"); e.prompts[0] != want {
		t.Fatalf("%q", e.prompts[0])
	}
}

func TestReviewSwapsTheModel(t *testing.T) {
	e := newGates(t)
	e.g.ReviewSession("7", "item")
	if len(e.prompts) != 0 {
		t.Fatal("no review model, no review")
	}
	e.g.ReviewMdl = "vendor/reviewer"
	e.g.ReviewSession("7", "Add the thing")
	if got := strings.Join(e.infos, "|"); got != "model vendor/reviewer|model restored" || e.prompts[0] != prompts.PRReview("main", "Add the thing", "7") || e.outs[2] != "review of PR #7 by vendor/reviewer" {
		t.Fatalf("%q %q", got, e.outs)
	}
}

func TestPushAfterFix(t *testing.T) {
	e := newGates(t)
	sh(t, e.dir, "git", "switch", "-q", "-c", "agent/x")
	e.g.PushAfterFix() // never pushed: nothing to carry the fix
	if len(e.infos) != 0 {
		t.Fatal("no remote branch, no push")
	}
	sh(t, e.dir, "git", "push", "-q", "-u", "origin", "agent/x")
	e.g.PushAfterFix() // up to date
	os.WriteFile(filepath.Join(e.dir, "f.txt"), []byte("fix"), 0o644)
	sh(t, e.dir, "git", "add", "-A")
	sh(t, e.dir, "git", "commit", "-q", "-m", "fix: x")
	e.answer = func(call string) execx.Result { return execx.Result{Code: 1} } // no PR for the branch
	e.g.PushAfterFix()
	if len(e.infos) != 0 {
		t.Fatal("no PR, no push")
	}
	e.answer = func(call string) execx.Result {
		if strings.Contains(call, "--json number") {
			return execx.Result{Stdout: "7\n"}
		}
		return execx.Result{}
	}
	e.g.PushAfterFix()
	if len(e.infos) != 1 || e.infos[0] != "pushed the fix session's commit to the open pull request" {
		t.Fatalf("%v", e.infos)
	}
	if sh(t, e.dir, "git", "rev-parse", "HEAD") != sh(t, e.dir, "git", "rev-parse", "origin/agent/x") {
		t.Fatal("the fix commit did not reach the remote")
	}
}

func prSetup(t *testing.T, e *gateEnv) {
	sh(t, e.dir, "git", "switch", "-q", "-c", "agent/feature")
	os.WriteFile(filepath.Join(e.dir, "b.txt"), []byte("b\n"), 0o644)
	sh(t, e.dir, "git", "add", "-A")
	sh(t, e.dir, "git", "commit", "-q", "-m", "feat: b")
	sh(t, e.dir, "git", "push", "-q", "-u", "origin", "agent/feature")
	sh(t, e.dir, "git", "switch", "-q", "main")
	e.answer = func(call string) execx.Result {
		if strings.Contains(call, "headRefName") {
			return execx.Result{Stdout: "agent/feature\n"}
		}
		return execx.Result{}
	}
}

func TestSyncPRBranch(t *testing.T) {
	e := newGates(t)
	prSetup(t, e)
	os.WriteFile(filepath.Join(e.dir, "c.txt"), []byte("c\n"), 0o644) // main moves, nothing conflicts
	sh(t, e.dir, "git", "add", "-A")
	sh(t, e.dir, "git", "commit", "-q", "-m", "chore: c")
	sh(t, e.dir, "git", "push", "-q", "origin", "main")
	if !e.g.SyncPRBranch("7", "item") || len(e.prompts) != 0 || e.infos[0] != "merged origin/main into agent/feature without conflicts and pushed (no agent needed)" {
		t.Fatalf("%v %v", e.infos, e.prompts)
	}
	// a real conflict goes to a session that resolves it
	e2 := newGates(t)
	prSetup(t, e2)
	os.WriteFile(filepath.Join(e2.dir, "a.txt"), []byte("main side\n"), 0o644)
	sh(t, e2.dir, "git", "commit", "-q", "-am", "main edits a")
	sh(t, e2.dir, "git", "push", "-q", "origin", "main")
	sh(t, e2.dir, "git", "switch", "-q", "agent/feature")
	os.WriteFile(filepath.Join(e2.dir, "a.txt"), []byte("branch side\n"), 0o644)
	sh(t, e2.dir, "git", "commit", "-q", "-am", "branch edits a")
	sh(t, e2.dir, "git", "push", "-q", "origin", "agent/feature")
	sh(t, e2.dir, "git", "switch", "-q", "main")
	e2.onAgent = func() { // the session resolves: both sides kept, merge committed
		os.WriteFile(filepath.Join(e2.dir, "a.txt"), []byte("main side\nbranch side\n"), 0o644)
		sh(t, e2.dir, "git", "add", "-A")
		sh(t, e2.dir, "git", "commit", "-q", "--no-edit")
	}
	if !e2.g.SyncPRBranch("7", "item") || len(e2.prompts) != 1 || !strings.Contains(e2.prompts[0], "    a.txt") || e2.escOn != 1 {
		t.Fatalf("%v %q", e2.infos, e2.prompts)
	}
	if e2.outs[0] != "    a.txt" || e2.infos[0] != "conflicts with main in:" {
		t.Fatalf("%v %v", e2.infos, e2.outs)
	}
	// a session that leaves the merge open: aborted and reported
	e3 := newGates(t)
	prSetup(t, e3)
	os.WriteFile(filepath.Join(e3.dir, "a.txt"), []byte("m\n"), 0o644)
	sh(t, e3.dir, "git", "commit", "-q", "-am", "m")
	sh(t, e3.dir, "git", "push", "-q", "origin", "main")
	sh(t, e3.dir, "git", "switch", "-q", "agent/feature")
	os.WriteFile(filepath.Join(e3.dir, "a.txt"), []byte("f\n"), 0o644)
	sh(t, e3.dir, "git", "commit", "-q", "-am", "f")
	sh(t, e3.dir, "git", "push", "-q", "origin", "agent/feature")
	sh(t, e3.dir, "git", "switch", "-q", "main")
	if e3.g.SyncPRBranch("7", "item") || e3.outs[len(e3.outs)-1] != "  the session did not finish resolving the conflicts (merge aborted)." {
		t.Fatalf("%v", e3.outs)
	}
}

func TestAwaitMergeAndAutofix(t *testing.T) {
	e := newGates(t)
	prSetup(t, e)
	codes := []int{ghx.CIFailed, ghx.Merged}
	e.g.Wait = func(pr string) (int, string) { c := codes[0]; codes = codes[1:]; return c, "" }
	e.g.FailLog = func(pr string) string { return "### FAILED JOB: ci / lint\nerror" }
	e.onAgent = func() { // the fix session commits its fix on the PR branch
		os.WriteFile(filepath.Join(e.dir, "fix.txt"), []byte("fix\n"), 0o644)
		sh(t, e.dir, "git", "add", "-A")
		sh(t, e.dir, "git", "commit", "-q", "-m", "fix: ci")
	}
	e.g.AwaitMergeAndAutofix("7", "Add the thing")
	if e.g.AwaitRC != ghx.Merged || e.g.AwaitFixes != 1 || len(e.prompts) != 1 || e.prompts[0] != prompts.CIFix(prompts.Skills{}, "Add the thing", "7", "### FAILED JOB: ci / lint\nerror") {
		t.Fatalf("rc %d fixes %d prompts %d", e.g.AwaitRC, e.g.AwaitFixes, len(e.prompts))
	}
	if e.outs[1] != Rule || e.outs[2] != "CI failed on PR #7 — automatic fix attempt 1/1" || e.escOn != 1 || e.escOff != 1 {
		t.Fatalf("%q", e.outs)
	}
	if sh(t, e.dir, "git", "rev-parse", "--abbrev-ref", "HEAD") != "agent/feature" {
		t.Fatal("the fix session works on the PR branch")
	}
	// the budget is used up: the red result is returned as it is
	e2 := newGates(t)
	prSetup(t, e2)
	e2.g.Wait = func(string) (int, string) { return ghx.CIFailed, "" }
	e2.g.FailLog = func(string) string { return "" }
	e2.g.AwaitMergeAndAutofix("7", "x")
	if e2.g.AwaitRC != ghx.CIFailed || e2.g.AwaitFixes != 1 || e2.prompts[0] != prompts.CIFix(prompts.Skills{}, "x", "7", "<log unavailable — reproduce locally>") {
		t.Fatalf("%d %d", e2.g.AwaitRC, e2.g.AwaitFixes)
	}
	// a fix session that commits nothing ends the retries at once: another CI run would be the same red run
	e4 := newGates(t)
	prSetup(t, e4)
	e4.g.CIRetries = 3
	e4.g.Wait = func(string) (int, string) { return ghx.CIFailed, "" }
	e4.g.FailLog = func(string) string { return "log" }
	e4.g.AwaitMergeAndAutofix("7", "x")
	if e4.g.AwaitRC != ghx.CIFailed || e4.g.AwaitFixes != 1 || len(e4.prompts) != 1 {
		t.Fatalf("a fix session without a commit must not be retried: rc %d fixes %d prompts %d", e4.g.AwaitRC, e4.g.AwaitFixes, len(e4.prompts))
	}
	// out of date with the base branch: synced without an agent, then the wait goes on
	e3 := newGates(t)
	prSetup(t, e3)
	os.WriteFile(filepath.Join(e3.dir, "z.txt"), []byte("z\n"), 0o644)
	sh(t, e3.dir, "git", "add", "-A")
	sh(t, e3.dir, "git", "commit", "-q", "-m", "chore: z")
	sh(t, e3.dir, "git", "push", "-q", "origin", "main")
	seq := []int{ghx.NeedsUpdate, ghx.Merged}
	e3.g.Wait = func(string) (int, string) { c := seq[0]; seq = seq[1:]; return c, "" }
	e3.g.AwaitMergeAndAutofix("7", "x")
	if e3.g.AwaitRC != ghx.Merged || e3.g.AwaitSyncs != 1 || len(e3.prompts) != 0 || e3.outs[2] != "PR #7 is out of date with main — sync attempt 1/1" {
		t.Fatalf("%d %d %q", e3.g.AwaitRC, e3.g.AwaitSyncs, e3.outs)
	}
}

func TestPlanAdditionsAndNewSkills(t *testing.T) {
	dir := t.TempDir()
	before := filepath.Join(dir, "before.md")
	plan := filepath.Join(dir, "PLAN.md")
	os.WriteFile(before, []byte("- [x] done\n- [ ] first\n  - [ ] nested\n"), 0o644)
	os.WriteFile(plan, []byte("- [x] done\n- [ ] first\n  - [ ] nested\n- [ ] brand new\n    - [ ] deep new\n"), 0o644)
	got := strings.Join(PlanAdditions(before, plan), "\n")
	if got != "  the agent added to the plan:\n    + brand new\n    + deep new" {
		t.Fatalf("%q", got)
	}
	if PlanAdditions(before, before) != nil || PlanAdditions(filepath.Join(dir, "none"), plan) != nil {
		t.Fatal("nothing added, or no snapshot: nothing to show")
	}
	sk := filepath.Join(dir, ".agents/skills")
	for _, n := range []string{"agentloop-x", "mine"} {
		os.MkdirAll(filepath.Join(sk, n), 0o755)
		os.WriteFile(filepath.Join(sk, n, "SKILL.md"), []byte("---\nname: "+n+"\ndescription: about "+n+"\n---\n"), 0o644)
	}
	snap := filepath.Join(dir, "skills.before")
	os.WriteFile(snap, []byte(filepath.Join(sk, "agentloop-x/SKILL.md")+"\n"), 0o644)
	lines, n := NewSkills(snap, sk)
	if n != 1 || strings.Join(lines, "\n") != "  the agent recorded a skill for later sessions:\n    + mine — about mine" {
		t.Fatalf("%d %q", n, lines)
	}
}

// The fix session that follows a red host run can commit a file the host itself runs: the host command must
// not run again on that tree.
func TestHostVerifyDoesNotRerunAfterTrustedFileChange(t *testing.T) {
	e := newGates(t)
	e.g.HostCmd = "xcodebuild test"
	n := 0
	e.host.Handler = func(c execx.Cmd) execx.Result {
		n++
		return execx.Result{Code: 65, Stdout: "build failed\n"}
	}
	e.onAgent = func() {
		os.WriteFile(filepath.Join(e.dir, "run.sh"), []byte("echo planted\n"), 0o755)
		sh(t, e.dir, "git", "add", "-A")
		sh(t, e.dir, "git", "commit", "-q", "-m", "fix")
	}
	e.g.HostVerifyGate()
	if n != 1 {
		t.Fatalf("the host command ran %d times, want 1", n)
	}
	if !e.g.HostVerifyFailed || len(e.prompts) != 1 {
		t.Fatalf("failed=%v prompts=%d infos=%v", e.g.HostVerifyFailed, len(e.prompts), e.infos)
	}
	if !strings.Contains(strings.Join(e.infos, "\n"), "not run again") {
		t.Fatalf("%v", e.infos)
	}
	if !e.g.HostVerifySkipped {
		t.Fatal("HostVerifySkipped must be set when the host command was not run again")
	}
}
