package plan

import (
	"github.com/yildirimarda/agentloop/internal/oracle"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const sample = `# Plan

## Milestone 1
- [x] done one
- [ ] first open
  - detail a
    - nested b
  depends: nothing here
- [ ] second open
  depends: first open
  more
- [ ] third open

- [ ] after a blank
	tab detail
- [X] done two
`

func TestCounts(t *testing.T) {
	p := Parse(sample)
	if p.Remaining() != 4 || p.DoneCount() != 2 {
		t.Fatalf("remaining %d done %d", p.Remaining(), p.DoneCount())
	}
}

func TestPick(t *testing.T) {
	p := Parse(sample)
	if got := p.Pick("text", nil); !reflect.DeepEqual(got, []string{"first open"}) {
		t.Fatalf("text: %v", got)
	}
	if got := p.Pick("details", nil); !reflect.DeepEqual(got, []string{"- detail a", "  - nested b", "depends: nothing here"}) {
		t.Fatalf("details: %v", got)
	}
	if got := p.Pick("waiting", nil); !reflect.DeepEqual(got, []string{"second open"}) {
		t.Fatalf("waiting: %v", got)
	}
	// skipping the first item moves on; the held one stays held while "first open" is still open
	if got := p.Pick("text", []string{"first open"}); !reflect.DeepEqual(got, []string{"third open"}) {
		t.Fatalf("skip: %v", got)
	}
	n, ok := p.Next([]string{"first open", "third open", "after a blank"})
	if ok {
		t.Fatalf("nothing should be left, got %q", n)
	}
	if got := p.DetailsFor("after a blank"); !reflect.DeepEqual(got, []string{"tab detail"}) {
		t.Fatalf("details for: %v", got)
	}
	if got := p.DetailsFor("third open"); len(got) != 0 {
		t.Fatalf("a blank line ends the details: %v", got)
	}
}

func TestLint(t *testing.T) {
	p := Parse("* [ ] bullet\n-[ ] tight\n- [] empty\n- [ ]text\n- [ ] dup\n- [ ] dup\n1. [x] numbered\n")
	want := []string{
		`line 1: checkbox under "*", "+" or a number — the loop only reads "- [ ]"`,
		`line 7: checkbox under "*", "+" or a number — the loop only reads "- [ ]"`,
		`line 2: no space between "-" and "[" — invisible to the loop`,
		`line 3: "[]" needs a space inside: "[ ]"`,
		`line 4: no space after "]"`,
		`duplicate open item: dup`,
	}
	if got := p.Lint(); !reflect.DeepEqual(got, want) {
		t.Fatalf("got:\n%s", strings.Join(got, "\n"))
	}
}

// bashFunc pulls a top-level function out of run.sh, the way the shell tests do.
func bashFunc(t *testing.T, src, name string) string {
	m := regexp.MustCompile(`(?ms)^` + name + `\(\) \{.*?^\}`).FindString(src)
	if m == "" {
		t.Fatalf("function %s not found in run.sh", name)
	}
	return m
}

// The Go reader must give the same answer as the awk program on real plans and tricky ones.
func TestAgainstBash(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		oracle.Skip(t, "no bash")
	}
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	src := string(b)
	prelude := bashFunc(t, src, "plan_pick") + "\n" + bashFunc(t, src, "plan_count") + "\n" + bashFunc(t, src, "plan_lint") + "\n" + bashFunc(t, src, "plan_details_for") + "\n"
	dir := t.TempDir()
	plans := map[string]string{"sample": sample, "crlf": strings.ReplaceAll(sample, "\n", "\r\n"), "empty": "", "noeol": "- [ ] only", "deps": "- [ ] a\n  depends: b\n- [ ] b\n  depends: a\n- [ ] c\n  depends:\n  - depends: zzz\n"}
	for _, f := range []string{"../../PLAN.md", "../../tests/bench/taskbox/PLAN.md"} {
		if c, err := os.ReadFile(f); err == nil {
			plans[filepath.Base(filepath.Dir(f))+"-"+filepath.Base(f)] = string(c)
		}
	}
	skips := [][]string{nil, {"first open"}, {"first open", "third open"}}
	bashAnswered := 0 // a canary: if the extracted bash functions never load, every "empty == empty" case would pass vacuously
	t.Cleanup(func() {
		if !t.Failed() && bashAnswered == 0 {
			t.Error("the bash oracle never answered: the comparison proved nothing")
		}
	})
	for name, text := range plans {
		path := filepath.Join(dir, name+".md")
		// the Go parser drops the \r of a CRLF file on purpose (the bash original kept it in every item text)
		os.WriteFile(path, []byte(strings.ReplaceAll(text, "\r", "")), 0o644)
		p := Parse(text)
		run := func(script, skip string) string {
			cmd := exec.Command("bash", "-c", prelude+script)
			cmd.Env = append(os.Environ(), "PLAN="+path, "SKIP_ITEMS="+skip)
			out, _ := cmd.Output()
			if len(out) > 0 {
				bashAnswered++
			}
			return string(out)
		}
		for _, sk := range skips {
			skip := strings.Join(sk, "\n")
			for _, mode := range []string{"text", "details", "waiting"} {
				want := run(`plan_pick `+mode, skip)
				got := strings.Join(p.Pick(mode, sk), "\n")
				if got != "" {
					got += "\n"
				}
				if got != want {
					t.Errorf("%s pick %s skip %q:\n go: %q\nbash: %q", name, mode, sk, got, want)
				}
			}
		}
		if got, want := p.Remaining(), run(`plan_count '^[[:space:]]*- \[ \]'`, ""); want != strconv.Itoa(got)+"\n" {
			t.Errorf("%s remaining: go %d bash %q", name, got, want)
		}
		lint := strings.Join(p.Lint(), "\n")
		if lint != "" {
			lint += "\n"
		}
		if want := run(`plan_lint`, ""); lint != want {
			t.Errorf("%s lint:\n go: %q\nbash: %q", name, lint, want)
		}
	}
}

func TestDetailValueAndStrip(t *testing.T) {
	d := []string{"- Engine : claude  ", "model:vendor/x\r", "  - ROLE: reviewer", "verify: make test", "depends: other", "approve: human", "plain criterion"}
	for k, want := range map[string]string{"engine": "claude", "model": "vendor/x", "role": "reviewer", "verify": "make test", "approve": "human", "nothing": ""} {
		if got := DetailValue(k, d); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if got := StripRouteLines(d); !reflect.DeepEqual(got, []string{"verify: make test", "plain criterion"}) {
		t.Fatalf("strip: %v", got)
	}
}

func TestDetailHelpersAgainstBash(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		oracle.Skip(t, "no bash")
	}
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	src := string(b)
	prelude := bashFunc(t, src, "detail_value") + "\n" + regexp.MustCompile(`(?m)^strip_route_lines\(\) \{.*$`).FindString(src) + "\n"
	cases := [][]string{
		{"engine: claude", "model: a/b"},
		{"  - Model:   spaced value \t", "- engine:opencode"},
		{"engines: nope", "xmodel: x", "model", "model :"},
		{"ROLE: Reviewer", "role: second"},
		{"approve:human", "depends:", "verify: a: b"},
		{"\tmodel: tabbed", "- - model: deeper"},
	}
	for _, c := range cases {
		text := strings.Join(c, "\n")
		for _, k := range []string{"engine", "model", "role", "approve", "verify", "depends"} {
			cmd := exec.Command("bash", "-c", prelude+`detail_value "$1" "$2"`, "x", k, text)
			want, _ := cmd.Output()
			// bash prints nothing for a missing key and an empty line for an empty value: callers only test -n
			if got := DetailValue(k, c); got != strings.TrimSuffix(string(want), "\n") {
				t.Errorf("detail_value %s on %q: go %q bash %q", k, c, got, want)
			}
		}
		cmd := exec.Command("bash", "-c", prelude+`strip_route_lines "$1"`, "x", text)
		want, _ := cmd.Output()
		got := strings.Join(StripRouteLines(c), "\n")
		if got != "" {
			got += "\n"
		}
		if got != string(want) {
			t.Errorf("strip on %q: go %q bash %q", c, got, want)
		}
	}
}
