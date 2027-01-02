package prompts

import (
	"bytes"
	"github.com/yildirimarda/agentloop/internal/oracle"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// extract returns a top-level function of run.sh: up to the first line "}" that completes it
// (a heredoc may hold a line that is only "}", so each candidate end is syntax-checked).
func extract(t *testing.T, src, name string) string {
	t.Helper()
	lines := strings.Split(src, "\n")
	start := -1
	for i, l := range lines {
		if strings.HasPrefix(l, name+"() {") {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatalf("function %s not found in run.sh", name)
	}
	for j := start; j < len(lines); j++ {
		if lines[j] != "}" {
			continue
		}
		cand := strings.Join(lines[start:j+1], "\n") + "\n"
		cmd := exec.Command("bash", "-n")
		cmd.Stdin = strings.NewReader(cand)
		if cmd.Run() == nil {
			return cand
		}
	}
	t.Fatalf("no end of %s", name)
	return ""
}

type env struct{ src, prelude string }

func newEnv(t *testing.T) env {
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	var p strings.Builder
	for _, f := range []string{"prompt_nudge", "prompt_ci_fix", "prompt_conflict", "prompt_verify_fix", "prompt_item_verify_fix", "prompt_host_verify_fix", "prompt_pr_review",
		"prompt_lint", "prompt_init", "prompt_replan", "graph_section", "prompt_issue", "prompt_review", "learn_clause", "discovery_clause", "branch_clause", "prompt_item",
		"skill_load_line", "skills_present"} {
		p.WriteString(extract(t, string(b), f))
	}
	return env{string(b), p.String()}
}

// bash runs a snippet with the real prompt functions (arguments become $1, $2, ...) and returns its stdout.
func (e env) bash(t *testing.T, vars []string, call string, args ...string) string {
	cmd := exec.Command("bash", append([]string{"-c", e.prelude + "\n" + call, "x"}, args...)...)
	cmd.Env = append(os.Environ(), vars...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s: %v", call, err)
	}
	return out.String()
}

func skillsDir(t *testing.T, names ...string) (string, Skills) {
	root := t.TempDir()
	dir := filepath.Join(root, ".agents/skills")
	for _, n := range names {
		os.MkdirAll(filepath.Join(dir, n), 0o755)
		os.WriteFile(filepath.Join(dir, n, "SKILL.md"), []byte("---\nname: "+n+"\n---\n"), 0o644)
	}
	return dir, Skills{Dir: dir, Present: names}
}

func check(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		i := 0
		for i < len(got) && i < len(want) && got[i] == want[i] {
			i++
		}
		from := i - 60
		if from < 0 {
			from = 0
		}
		cut := func(s string) string {
			end := i + 80
			if end > len(s) {
				end = len(s)
			}
			if from > len(s) {
				return ""
			}
			return s[from:end]
		}
		t.Errorf("%s differs at byte %d (go %d bytes, bash %d bytes):\n go: %q\nbash: %q", what, i, len(got), len(want), cut(got), cut(want))
	}
}

const (
	item = "Add the `thing` ($1) with \"quotes\" and a \\ backslash"
	logt = "### FAILED JOB: ci / lint\nerror: $HOME `x` \\n"
)

func TestPromptsAgainstBash(t *testing.T) {
	e := newEnv(t)
	dir, sk := skillsDir(t, "agentloop-ci-fix", "agentloop-merge-conflicts", "agentloop-plan-items", "agentloop-testing", "agentloop-pull-request")
	_, none := skillsDir(t)
	none.Dir = ".agents/skills"
	for _, c := range []struct {
		name string
		sk   Skills
		dir  string
	}{{"skills present", sk, dir}, {"no skills", none, ".agents/skills"}} {
		base := "develop"
		v := []string{"SKILLS_DIR=" + c.dir, "BASE_BRANCH=" + base, "ARG_TEXT=build a thing\nwith $VARS and `ticks`"}
		check(t, c.name+" ci_fix", CIFix(c.sk, item, "17", logt), e.bash(t, v, `prompt_ci_fix "$1" "$2" "$3"`, item, "17", logt))
		check(t, c.name+" conflict", Conflict(c.sk, base, item, "17", "a.py\nb.py"), e.bash(t, v, `prompt_conflict "$1" "$2" "$3"`, item, "17", "a.py\nb.py"))
		check(t, c.name+" verify_fix", VerifyFix(base, item, "17", logt), e.bash(t, v, `prompt_verify_fix "$1" "$2" "$3"`, item, "17", logt))
		check(t, c.name+" item_verify_fix", ItemVerifyFix(base, item, "17", logt), e.bash(t, v, `prompt_item_verify_fix "$1" "$2" "$3"`, item, "17", logt))
		check(t, c.name+" host_verify_fix", HostVerifyFix(base, item, "17"), e.bash(t, v, `prompt_host_verify_fix "$1" "$2"`, item, "17"))
		check(t, c.name+" pr_review", PRReview(base, item, "17"), e.bash(t, v, `prompt_pr_review "$1" "$2"`, item, "17"))
		check(t, c.name+" nudge", Nudge(item), e.bash(t, v, `prompt_nudge "$1"`, item))
		check(t, c.name+" nudge (no item)", Nudge(""), e.bash(t, v, `prompt_nudge`))
		check(t, c.name+" lint", Lint(), e.bash(t, v, `prompt_lint`))
		check(t, c.name+" init", Init(c.sk, "build a thing\nwith $VARS and `ticks`"), e.bash(t, v, `prompt_init`))
		check(t, c.name+" replan", Replan(c.sk, false), e.bash(t, append(v, "AMBITIOUS=0"), `prompt_replan`))
		check(t, c.name+" replan ambitious", Replan(c.sk, true), e.bash(t, append(v, "AMBITIOUS=1"), `prompt_replan`))
		check(t, c.name+" graph", GraphSection("a -> b\nc"), e.bash(t, v, `graph_section "$1"`, "a -> b\nc"))
		check(t, c.name+" graph (none)", GraphSection(""), e.bash(t, v, `graph_section ""`))
		for _, learn := range []bool{true, false} {
			for _, disc := range []bool{true, false} {
				for _, resume := range []bool{true, false} {
					flag := func(b bool) string {
						if b {
							return "1"
						}
						return "0"
					}
					vv := append(append([]string{}, v...), "LEARN="+flag(learn), "DISCOVER="+flag(disc), "RESUME_ACTIVE="+flag(resume))
					check(t, "learn", LearnClause(learn, c.dir), e.bash(t, vv, `learn_clause`))
					check(t, "discovery", DiscoveryClause(disc), e.bash(t, vv, `discovery_clause`))
					check(t, "branch", BranchClause(resume, base), e.bash(t, vv, `branch_clause`))
					o := ItemOptions{Learn: learn, Discover: disc, Resume: resume, Base: base, Skills: c.sk}
					for _, d := range []string{"", "- criterion one\n  nested\n- two"} {
						for _, role := range []string{"", "You are a reviewer.\nBe strict."} {
							for _, g := range []string{"", "node -> node"} {
								want := e.bash(t, append(append([]string{}, vv...), "ITEM_ROLE_TEXT="+role), `prompt_item "$1" "$2" "$3"`, item, d, g)
								check(t, "item", Item(o, item, d, g, role), want)
							}
						}
					}
				}
			}
		}
	}
}

func TestIssueAndReviewAgainstBash(t *testing.T) {
	e := newEnv(t)
	for _, trust := range []bool{true, false} {
		for _, comments := range []string{"", "@alice:\nplease fix `x`\n"} {
			v := []string{"ISSUE_NUM=42", "_title=Crash on $empty", "_author=alice", "_body=It crashes.\nSteps `1`.", "_comments=" + comments}
			if trust {
				v = append(v, "TRUST_INPUT=1")
			} else {
				v = append(v, "TRUST_INPUT=0")
			}
			check(t, "issue", Issue("42", "Crash on $empty", "alice", "It crashes.\nSteps `1`.", comments, trust), e.bash(t, v, `prompt_issue`))
		}
	}
	for _, plan := range []bool{true, false} {
		p := "0"
		if plan {
			p = "1"
		}
		v := []string{"REVIEW_PR=17", "_title=Add $thing", "_branch=agent/x-1", "_feedback=review by @bob (CHANGES_REQUESTED):\nuse a map\n", "_plan_pr=" + p}
		check(t, "review", Review("17", "Add $thing", "agent/x-1", "review by @bob (CHANGES_REQUESTED):\nuse a map\n", plan), e.bash(t, v, `prompt_review`))
	}
}

// Every combination of the optional parts renders, and none leaves a placeholder behind.
func TestItemRendersEveryCombination(t *testing.T) {
	for _, learn := range []bool{false, true} {
		for _, discover := range []bool{false, true} {
			for _, resume := range []bool{false, true} {
				for _, details := range []string{"", "a detail"} {
					for _, role := range []string{"", "a role"} {
						for _, graph := range []string{"", "a graph answer"} {
							got := Item(ItemOptions{Learn: learn, Discover: discover, Resume: resume, Base: "main"}, "the item", details, graph, role)
							if strings.Contains(got, "@@") || !strings.Contains(got, "the item") {
								t.Fatalf("learn=%v discover=%v resume=%v details=%q role=%q graph=%q:\n%s", learn, discover, resume, details, role, graph, got)
							}
						}
					}
				}
			}
		}
	}
}
