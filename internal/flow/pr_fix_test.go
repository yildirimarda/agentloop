package flow

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// planRepo gives the PR's scratch repo an origin/main with the given PLAN.md and a HEAD with the edited one.
func planRepo(t *testing.T, p *PR, before, after string) {
	t.Helper()
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-C", p.Dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", args, out)
		}
	}
	os.WriteFile(filepath.Join(p.Dir, "PLAN.md"), []byte(before), 0o644)
	git("add", "-A")
	git("commit", "-q", "-m", "base")
	git("update-ref", "refs/remotes/origin/main", "HEAD")
	os.WriteFile(filepath.Join(p.Dir, "PLAN.md"), []byte(after), 0o644)
	git("commit", "-qam", "change")
}

func TestPlanEditHold(t *testing.T) {
	base := "# Plan\n- [ ] first\n  approve: human\n- [ ] second\n  verify: make test\n-- note\n"
	cases := []struct {
		name, after string
		hold        bool
	}{
		{"tick only", strings.Replace(base, "- [ ] first", "- [x] first", 1), false},
		{"tick and appended items", strings.Replace(base, "- [ ] first", "- [x] first", 1) + "- [ ] discovered\n  verify: true\n", false},
		{"deleted approve line", strings.Replace(base, "  approve: human\n", "", 1), true},
		{"reworded item", strings.Replace(base, "- [ ] second", "- [ ] second, but easier", 1), true},
		{"changed verify", strings.Replace(base, "make test", "true", 1), true},
		{"tick hides a deleted approve", strings.Replace(strings.Replace(base, "- [ ] first", "- [x] first", 1), "  approve: human\n", "", 1), true},
		{"deleted line starting with dashes", strings.Replace(base, "-- note\n", "", 1), true},
	}
	for _, c := range cases {
		st := &ghState{files: "1\t1\tPLAN.md\n"}
		p, _ := newPR(t, st)
		planRepo(t, p, base, c.after)
		if got := p.RiskHold("7"); got != c.hold {
			t.Fatalf("%s: hold=%v why=%q", c.name, got, p.HoldWhy)
		}
		if c.hold && p.HoldWhy != "it changes PLAN.md lines other than its own tick" {
			t.Fatalf("%s: %q", c.name, p.HoldWhy)
		}
	}
}

func TestPlanEditHoldIsCRLFSafe(t *testing.T) {
	base := "# Plan\r\n- [ ] first\r\n- [ ] second\r\n"
	st := &ghState{files: "1\t1\tPLAN.md\n"}
	p, _ := newPR(t, st)
	planRepo(t, p, base, strings.Replace(base, "- [ ] first", "- [x] first", 1))
	if p.RiskHold("7") {
		t.Fatalf("a CRLF tick must pass: %q", p.HoldWhy)
	}
}

func TestPlanEditHoldFailsClosedWhenTheDiffCannotBeRead(t *testing.T) {
	st := &ghState{files: "1\t1\tPLAN.md\n"}
	p, _ := newPR(t, st)
	exec.Command("git", "-C", p.Dir, "update-ref", "-d", "refs/remotes/origin/main").Run()
	if !p.RiskHold("7") || !strings.Contains(p.HoldWhy, "could not be read") {
		t.Fatalf("%q", p.HoldWhy)
	}
}

// .git/info/attributes is the session's to write: it must not exempt a file from the size cap.
func TestInfoAttributesDoNotExemptFromTheSizeCap(t *testing.T) {
	st := &ghState{files: "50\t0\tsrc/big.go\n"}
	p, _ := newPR(t, st)
	p.MaxLines = 10
	os.MkdirAll(filepath.Join(p.Dir, ".git", "info"), 0o755)
	os.WriteFile(filepath.Join(p.Dir, ".git", "info", "attributes"), []byte("* linguist-generated\n"), 0o644)
	if !p.SizeHold("7") {
		t.Fatal("info/attributes exempted the file")
	}
}

func TestSizeHoldFailsClosedWhenTheBaseCannotBeRefreshed(t *testing.T) {
	st := &ghState{files: "1\t0\tsrc/a.go\n", failFetch: true}
	p, _ := newPR(t, st)
	p.MaxLines = 10
	if !p.SizeHold("7") || !strings.Contains(p.HoldWhy, "could not be refreshed") {
		t.Fatalf("%q", p.HoldWhy)
	}
}
