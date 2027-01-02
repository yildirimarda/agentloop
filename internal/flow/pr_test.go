package flow

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
)

type ghState struct {
	labels    []string
	title     string
	body      string
	heads     []string
	files     string // "added\tdeleted\tpath" lines
	calls     []string
	failEdit  bool
	createOK  bool
	current   string
	failFetch bool
}

func newPR(t *testing.T, st *ghState) (*PR, *[]string) {
	dir := t.TempDir()
	exec.Command("git", "-C", dir, "init", "-q").Run()
	// a base for the host's reads of origin/main (plan edit check), as a real clone has
	exec.Command("git", "-C", dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "init").Run()
	exec.Command("git", "-C", dir, "update-ref", "refs/remotes/origin/main", "HEAD").Run()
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
		call := strings.Join(rest, " ")
		st.calls = append(st.calls, call)
		switch {
		case rest[0] == "git":
			if st.failFetch && len(rest) > 1 && rest[1] == "fetch" {
				return execx.Result{Code: 1}
			}
			return execx.Result{}
		case strings.Contains(call, "--json labels"):
			return execx.Result{Stdout: strings.Join(st.labels, "\n") + "\n"}
		case strings.Contains(call, "--json title"):
			return execx.Result{Stdout: st.title + "\n"}
		case strings.Contains(call, "--json commits"):
			return execx.Result{Stdout: strings.Join(st.heads, "\n") + "\n"}
		case strings.Contains(call, "--json body"):
			return execx.Result{Stdout: st.body + "\n"}
		case strings.Contains(call, "additions"):
			return execx.Result{Stdout: st.files}
		case strings.Contains(call, "pulls/") && strings.Contains(call, "/files") && strings.Contains(call, "previous_filename"):
			var ps []string
			for _, l := range strings.Split(strings.TrimSpace(st.files), "\n") {
				if p := strings.SplitN(l, "\t", 3); len(p) == 3 {
					ps = append(ps, p[2])
				}
			}
			return execx.Result{Stdout: strings.Join(ps, "\n") + "\n"}
		case strings.Contains(call, "pulls/") && strings.Contains(call, "/files"):
			return execx.Result{Stdout: st.files}
		case strings.Contains(call, "files[].path"):
			var ps []string
			for _, l := range strings.Split(strings.TrimSpace(st.files), "\n") {
				if p := strings.SplitN(l, "\t", 3); len(p) == 3 {
					ps = append(ps, p[2])
				}
			}
			return execx.Result{Stdout: strings.Join(ps, "\n") + "\n"}
		case strings.Contains(call, "--json url"):
			return execx.Result{Stdout: "https://github.com/o/r/pull/7\n"}
		case strings.Contains(call, "--json number"):
			if st.current == "" {
				return execx.Result{Code: 1}
			}
			return execx.Result{Stdout: st.current + "\n"}
		case strings.HasPrefix(call, "gh pr edit"), strings.HasPrefix(call, "gh pr comment"):
			if st.failEdit {
				return execx.Result{Code: 1}
			}
			return execx.Result{}
		case strings.HasPrefix(call, "gh pr create"):
			if strings.Contains(call, "--label blocked") && !st.createOK {
				return execx.Result{Code: 1}
			}
			return execx.Result{}
		}
		return execx.Result{}
	}
	d := &dockerx.Docker{Run: run, Cfg: dockerx.Config{Image: "agent", RepoDir: dir, RunID: "1"}}
	var infos []string
	return &PR{GH: &ghx.Client{D: d}, D: d, Run: run, Dir: dir, Info: func(s string) { infos = append(infos, s) }, Base: "main", Item: "Add the thing"}, &infos
}

func TestTitleAndBody(t *testing.T) {
	st := &ghState{title: "agent/add-the-thing-1231090507", heads: []string{"chore: tick plan item (loop-managed; lands only when this PR merges)", "feat: add the thing", "fix: oops"}}
	p, infos := newPR(t, st)
	p.TitleAndBody("7")
	if got := strings.Join(*infos, "|"); got != "PR #7 title set to: fix: oops|PR #7 had no description — added the item and its commits" {
		t.Fatalf("%q", got)
	}
	var edit string
	for _, c := range st.calls {
		if strings.HasPrefix(c, "gh pr edit 7 --body ") {
			edit = c
		}
	}
	if !strings.HasSuffix(edit, "Plan item: Add the thing\n\nCommits:\n- chore: tick plan item (loop-managed; lands only when this PR merges)\n- feat: add the thing\n- fix: oops") {
		t.Fatalf("%q", edit)
	}
	// a matching title and a body stay alone
	st2 := &ghState{title: "feat(x): fine", body: "has text", heads: []string{"feat: x"}}
	p2, infos2 := newPR(t, st2)
	p2.TitleAndBody("8")
	if len(*infos2) != 0 {
		t.Fatalf("%v", *infos2)
	}
	// no matching commit: chore + the item
	st3 := &ghState{title: "branch name", body: "b", heads: []string{"update stuff"}}
	p3, infos3 := newPR(t, st3)
	p3.Item = "Add the thing\twith a tab"
	p3.TitleAndBody("9")
	if (*infos3)[0] != "PR #9 title set to: chore: Add the thing with a tab" {
		t.Fatalf("%v", *infos3)
	}
}

func TestGlobsLikeShellCase(t *testing.T) {
	cases := []struct{ glob, file string }{
		{"*.lock", "uv.lock"}, {"*.lock", "sub/dir/uv.lock"}, {"*.lock", "uv.lock.bak"}, {"docs/*", "docs/a/b.md"}, {"docs/*", "doc/a.md"},
		{"src/?.go", "src/a.go"}, {"src/?.go", "src/ab.go"}, {"[ab]*.txt", "a1.txt"}, {"[!ab]*.txt", "a1.txt"}, {"[!ab]*.txt", "c1.txt"},
		{`a\*b`, "a*b"}, {`a\*b`, "axb"}, {"README.md", "README.md"}, {"README.md", "docs/README.md"}, {"*", "anything/at/all"}, {"[", "["},
	}
	for _, c := range cases {
		out, _ := exec.Command("bash", "-c", `case "$2" in $1) echo y;; *) echo n;; esac`, "x", c.glob, c.file).Output()
		want := strings.TrimSpace(string(out)) == "y"
		if got := globToRegexp(c.glob).MatchString(c.file); got != want {
			t.Errorf("%q on %q: go %v bash %v", c.glob, c.file, got, want)
		}
	}
}

func TestRiskAndSizeHolds(t *testing.T) {
	st := &ghState{files: "10\t2\tsrc/a.go\n500\t500\tpackage-lock.json\n3\t0\tdocs/guide.md\n40\t0\tgen/api.pb.go\n"}
	p, _ := newPR(t, st)
	// the attributes come from the base branch: the same file only in the working tree exempts nothing
	os.WriteFile(filepath.Join(p.Dir, ".gitattributes"), []byte("gen/*.pb.go linguist-generated\n"), 0o644)
	p.Base = "main"
	p.MaxLines = 10
	if !p.SizeHold("7") || !strings.Contains(p.HoldWhy, "55 lines") {
		t.Fatalf("the PR's own .gitattributes must not exempt files: %q", p.HoldWhy)
	}
	for _, args := range [][]string{{"add", ".gitattributes"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "attrs"}, {"update-ref", "refs/remotes/origin/main", "HEAD"}} {
		if out, err := exec.Command("git", append([]string{"-C", p.Dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", args, out)
		}
	}
	if !p.SizeHold("7") || p.HoldWhy != "it changes 15 lines, over MAX_PR_LINES=10 — please split it" { // 12 + 3: the lockfile and the generated file do not count
		t.Fatalf("%q", p.HoldWhy)
	}
	p.MaxLines = 15
	if p.SizeHold("7") {
		t.Fatal("exactly at the limit is fine")
	}
	p.MaxLines = 0
	p.HumanPaths = "docs/* *.lock"
	if !p.RiskHold("7") || p.HoldWhy != "it changes docs/guide.md (HUMAN_PATHS)" {
		t.Fatalf("%q", p.HoldWhy)
	}
	p.HumanPaths = ""
	if p.RiskHold("7") {
		t.Fatal("no policy, no hold")
	}
	p.Approve = "human"
	if !p.RiskHold("7") || p.HoldWhy != "the plan item says approve: human" {
		t.Fatalf("%q", p.HoldWhy)
	}
}

func TestEnsureAutomergeLabel(t *testing.T) {
	// the agent left the label off: it is added and the title fixed
	st := &ghState{title: "feat: ok", body: "b"}
	p, infos := newPR(t, st)
	if !p.EnsureAutomergeLabel("7") || (*infos)[0] != "labelled PR #7 'automated' (it is only set once the checks and the risk policy passed)" {
		t.Fatalf("%v", *infos)
	}
	// blocked and plan stop the wait
	for _, l := range []string{"blocked", "plan"} {
		st := &ghState{labels: []string{l, "automated"}, title: "feat: ok", body: "b"}
		p, _ := newPR(t, st)
		if p.EnsureAutomergeLabel("7") || p.Flag != l {
			t.Fatalf("%s: flag %q", l, p.Flag)
		}
	}
	// a held PR loses the automated label and gets an explanation
	st = &ghState{labels: []string{"automated"}, title: "feat: ok", body: "b", files: "1\t1\tsecret.tf\n"}
	p, _ = newPR(t, st)
	p.HumanPaths = "*.tf"
	if p.EnsureAutomergeLabel("7") || p.Flag != "human" || p.FlagPhrase() != "held for a human (it changes secret.tf (HUMAN_PATHS))" {
		t.Fatalf("%q %q", p.Flag, p.FlagPhrase())
	}
	joined := strings.Join(st.calls, "\n")
	if !strings.Contains(joined, "gh pr edit 7 --remove-label automated") || !strings.Contains(joined, "gh pr comment 7 --body agentloop did not label this PR 'automated', so it will not auto-merge: it changes secret.tf (HUMAN_PATHS). Review it") {
		t.Fatalf("%s", joined)
	}
	// labelling fails: the run goes on with a warning
	st = &ghState{title: "feat: ok", body: "b", failEdit: true}
	p, infos = newPR(t, st)
	if !p.EnsureAutomergeLabel("7") || (*infos)[0] != "could not label PR #7 'automated' — automerge will ignore it" {
		t.Fatalf("%v", *infos)
	}
}

func TestStopForFlagged(t *testing.T) {
	for flag, want := range map[string]string{
		"blocked": "STOPPING: the agent labelled PR #7 'blocked' — it got stuck and needs you.",
		"human":   "STOPPING: PR #7 is held for a human (why) — it was not labelled 'automated' and will not merge on its own.",
		"plan":    "STOPPING: the agent labelled PR #7 'plan' — it asked for a human review.",
	} {
		st := &ghState{}
		p, _ := newPR(t, st)
		var out []string
		p.Out = func(s string) { out = append(out, s) }
		p.Flag, p.HoldWhy = flag, "why"
		var kept string
		p.KeepBranchAndReturn = func(why, pr string) { kept = why + "/" + pr }
		p.StopForFlagged("7")
		if len(out) != 3 || out[1] != want || out[2] != "Read its description: https://github.com/o/r/pull/7" || kept != "PR needs a human/7" {
			t.Errorf("%s: %q %q", flag, out, kept)
		}
	}
}

func TestOpenFromBash(t *testing.T) {
	st := &ghState{createOK: true, current: "9"}
	p, _ := newPR(t, st)
	if !p.OpenFromBash("A very long item "+strings.Repeat("x", 100), "agent/x-1") {
		t.Fatal("a PR should exist")
	}
	var create string
	for _, c := range st.calls {
		if strings.HasPrefix(c, "gh pr create") {
			create = c
		}
	}
	if !strings.Contains(create, "--title feat: A very long item "+strings.Repeat("x", 70-len("A very long item "))+" --label blocked --body Opened by run.sh") {
		t.Fatalf("%q", create)
	}
	// leftover work after a merged PR: no blocked label
	st = &ghState{createOK: true, current: "9"}
	p, _ = newPR(t, st)
	p.Leftover = true
	p.OpenFromBash("item", "agent/x-1")
	if strings.Contains(strings.Join(st.calls, "\n"), "--label blocked") || !strings.Contains(strings.Join(st.calls, "\n"), "item (follow-up)") {
		t.Fatalf("%v", st.calls)
	}
	// the label is refused: create plain, then label by edit
	st = &ghState{createOK: false, current: "9"}
	p, _ = newPR(t, st)
	if !p.OpenFromBash("item", "agent/x-1") || !strings.Contains(strings.Join(st.calls, "\n"), "gh pr edit 9 --add-label blocked") {
		t.Fatalf("%v", st.calls)
	}
	// on the base branch there is nothing to open
	if p.OpenFromBash("item", "main") {
		t.Fatal("never open a PR from the base branch")
	}
}

func TestAGhFailureHoldsThePRInsteadOfMergingIt(t *testing.T) {
	st := &ghState{title: "feat: ok", body: "b"}
	p, _ := newPR(t, st)
	p.GH.D.Run.(*execx.Fake).Handler = func(c execx.Cmd) execx.Result { return execx.Result{Code: 1} }
	if p.EnsureAutomergeLabel("7") || p.Flag != "human" || p.HoldWhy != "GitHub did not return the labels of the PR" {
		t.Fatalf("%q %q", p.Flag, p.HoldWhy)
	}
	p.MaxLines = 10
	if !p.SizeHold("7") {
		t.Fatal("an unknown size must hold the PR")
	}
}

func TestTrustedPathsAreAlwaysHeld(t *testing.T) {
	st := &ghState{files: "1\t0\tsrc/a.go\n2\t0\tDockerfile.agent\n"}
	p, _ := newPR(t, st)
	p.MaxLines = 0
	p.HumanPaths = ""
	if !p.RiskHold("7") || !strings.Contains(p.HoldWhy, "Dockerfile.agent") || !strings.Contains(p.HoldWhy, "host trusts") {
		t.Fatalf("a change to Dockerfile.agent must be held even with HUMAN_PATHS empty: %q", p.HoldWhy)
	}
	st2 := &ghState{files: "1\t0\tsrc/a.go\n2\t0\ttemplate/Dockerfile.agent\n"}
	p2, _ := newPR(t, st2)
	if p2.RiskHold("7") {
		t.Fatalf("a nested template file is not a root file of the project: %q", p2.HoldWhy)
	}
}

func TestDisarmTakesTheLabelAndTheAutoMergeOff(t *testing.T) {
	st := &ghState{labels: []string{"automated"}, files: "1\t0\ta.go\n"}
	p, _ := newPR(t, st)
	p.Disarm("7")
	joined := strings.Join(st.calls, "\n")
	if !strings.Contains(joined, "pr edit 7 --remove-label automated") || !strings.Contains(joined, "pr merge 7 --disable-auto") {
		t.Fatalf("a freshly opened PR must lose its label and any armed auto-merge:\n%s", joined)
	}
	st2 := &ghState{labels: []string{"plan"}}
	p2, _ := newPR(t, st2)
	p2.Disarm("8")
	if strings.Contains(strings.Join(st2.calls, "\n"), "--remove-label") {
		t.Fatal("no automated label, nothing to remove")
	}
}

// Only real lockfiles are exempt from the size cap: a file that merely ends in ".lock" counts.
func TestSizeHoldLockSuffixCounts(t *testing.T) {
	st := &ghState{files: "600\t0\tdata.lock\n600\t0\tsub/uv.lock\n"}
	p, _ := newPR(t, st)
	p.Base = "main"
	p.MaxLines = 10
	if !p.SizeHold("7") || !strings.Contains(p.HoldWhy, "600 lines") {
		t.Fatalf("data.lock must count, uv.lock must not: %q", p.HoldWhy)
	}
}
