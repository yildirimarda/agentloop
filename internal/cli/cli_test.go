package cli

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/yildirimarda/agentloop/internal/config"
	"github.com/yildirimarda/agentloop/internal/oracle"
)

func parse(t *testing.T, args ...string) (*Options, *config.Settings, error) {
	t.Helper()
	s := config.New(nil)
	o, err := Parse(args, s, func(p string) ([]byte, error) {
		if p == "spec.txt" {
			return []byte("text from a file\n\n"), nil
		}
		return nil, os.ErrNotExist
	})
	return o, s, err
}

func TestUsageMatchesRunSh(t *testing.T) {
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	m := regexp.MustCompile(`(?s)\nusage\(\) \{\ncat <<'EOF'\n(.*?)\nEOF\n\}`).FindSubmatch(b)
	if m == nil {
		t.Fatal("usage() heredoc not found in run-legacy.sh")
	}
	// the Go usage may grow (new flags, documented defaults) but must still say everything the original said,
	// in the same order: every line of the oracle's usage appears in usage.txt, in sequence
	have := strings.Split(Usage, "\n")
	i := 0
	for _, want := range strings.Split(string(m[1]), "\n") {
		for i < len(have) && have[i] != want {
			i++
		}
		if i == len(have) {
			t.Fatalf("usage.txt lost or reordered this line of the original usage: %q", want)
		}
		i++
	}
}

// Every case arm of run.sh's parser must be known to Go: the inventory lists them.
func TestEveryFlagOfRunShIsKnown(t *testing.T) {
	b, err := os.ReadFile("../../docs/INVENTORY.md")
	if err != nil {
		t.Skip("docs/INVENTORY.md not found")
	}
	sec := strings.SplitN(strings.SplitN(string(b), "## Flags", 2)[1], "## Settings", 2)[0]
	n := 0
	for _, line := range strings.Split(sec, "\n") {
		if !strings.HasPrefix(line, "- `") {
			continue
		}
		for _, f := range strings.Split(strings.Trim(line[2:], "`"), "|") {
			f = strings.TrimSpace(f)
			if f == "-*" || f == "*" {
				continue
			}
			n++
			s := config.New(nil)
			_, err := Parse([]string{f, "x"}, s, func(string) ([]byte, error) { return []byte("x"), nil })
			if err != nil && strings.HasPrefix(err.Error(), "unknown option") {
				t.Errorf("flag %s of run.sh is unknown to Go", f)
			}
		}
	}
	if n < 60 {
		t.Fatalf("only %d flags read from the inventory", n)
	}
}

func TestModesAndPositionals(t *testing.T) {
	o, _, err := parse(t, "--task", "fix the typo", "-n", "3")
	if err != nil || o.Mode != "task" || o.ArgText != "fix the typo" || o.Count != "3" {
		t.Fatalf("%+v %v", o, err)
	}
	o, _, _ = parse(t, "--next", "some words")
	if o.Mode != "next" || o.ArgText != "some words" {
		t.Fatalf("%+v", o)
	}
	o, _, _ = parse(t, "-f", "spec.txt")
	if o.ArgText != "text from a file" {
		t.Fatalf("a file's trailing newlines are dropped: %q", o.ArgText)
	}
	if _, _, err = parse(t, "-f", "nope.txt"); err == nil || err.Error() != "file not found: nope.txt" {
		t.Fatalf("%v", err)
	}
}

func TestSettingFlags(t *testing.T) {
	_, s, err := parse(t, "--model", "a/b", "--rpm", "30", "--no-keep-awake", "--notify", "--set", "VERIFY_CMD=make test", "--engine", "claude")
	if err != nil {
		t.Fatal(err)
	}
	for k, want := range map[string]string{"MODEL": "a/b", "RPM": "30", "KEEP_AWAKE": "0", "NOTIFY": "1", "VERIFY_CMD": "make test", "ENGINE": "claude"} {
		if got := s.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if !s.Explicit("MODEL") || !s.Explicit("VERIFY_CMD") {
		t.Error("a dedicated flag and --set both mark the key explicit")
	}
}

func TestResumeForms(t *testing.T) {
	cases := []struct {
		args          []string
		branch, count string
	}{
		{[]string{"--resume"}, "", "1"},
		{[]string{"--resume", "agent/x"}, "agent/x", "1"},
		{[]string{"--resume", "5"}, "", "5"},
		{[]string{"--resume", "all"}, "", "all"},
		{[]string{"--resume", "agent/x", "all", "--notify"}, "agent/x", "all"},
		{[]string{"--resume", "--notify"}, "", "1"},
	}
	for _, c := range cases {
		o, _, err := parse(t, c.args...)
		if err != nil || !o.Resume || o.ResumeBranch != c.branch || o.Count != c.count {
			t.Errorf("%v: %+v %v", c.args, o, err)
		}
	}
}

func TestReportCoverageAndChecks(t *testing.T) {
	o, _, _ := parse(t, "--report", "html")
	if o.Mode != "report" || !o.ReportHTML {
		t.Fatalf("%+v", o)
	}
	o, _, _ = parse(t, "--coverage", "SPEC.md", "--against", "../o/PLAN.md", "--tests", "a", "--tests", "b")
	if o.Mode != "coverage" || o.CoverageAgainst != "../o/PLAN.md" || !reflect.DeepEqual(o.CoverageTests, []string{"a", "b"}) {
		t.Fatalf("%+v", o)
	}
	o, _, _ = parse(t, "--add-check", "ci", "--add-check", "lint")
	if o.Mode != "ghsetup" || o.GHAction != "add" || o.GHChecks != "ci,lint" {
		t.Fatalf("%+v", o)
	}
	if _, _, err := parse(t, "--list-checks", "--add-check", "ci"); err == nil || !strings.Contains(err.Error(), "cannot be combined") {
		t.Fatalf("%v", err)
	}
}

func TestWatchIssuesKeepsTheOtherArguments(t *testing.T) {
	o, _, _ := parse(t, "--model", "m", "--watch-issues", "agentloop", "--trust-input")
	if !reflect.DeepEqual(o.WatchIssuesPass, []string{"--model", "m", "--trust-input"}) || o.WatchIssuesLabel != "agentloop" {
		t.Fatalf("%+v", o)
	}
}

func TestErrors(t *testing.T) {
	for args, want := range map[string]string{
		"--task":       "--task needs text",
		"--model":      "-m needs a model id",
		"--bogus":      "unknown option: --bogus  (try --help)",
		"--set NOPE":   "--set needs KEY=VALUE (got 'NOPE')",
		"--save NOPE":  "--save needs KEY=VALUE (got 'NOPE')",
		"--set NOPE=1": "unknown setting 'NOPE' (known: ENGINE",
		"--rpm \"\"":   "--rpm needs a number",
	} {
		a := strings.Fields(args)
		for i, x := range a {
			if x == `""` {
				a[i] = ""
			}
		}
		if _, _, err := parse(t, a...); err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%v: got %v, want %q", a, err, want)
		}
	}
}

func TestHelpStopsParsing(t *testing.T) {
	o, _, err := parse(t, "--model", "m", "-h", "--bogus")
	if err != nil || !o.Help {
		t.Fatalf("%+v %v", o, err)
	}
	if _, _, err := parse(t, "--bogus", "-h"); err == nil {
		t.Fatal("an error before -h comes first")
	}
}

func TestFinishAndValidate(t *testing.T) {
	o, s, _ := parse(t, "-n", "all")
	if err := o.Finish(); err != nil || o.Count != "9999" {
		t.Fatalf("%q %v", o.Count, err)
	}
	o, _, _ = parse(t, "--resume", "--next")
	if err := o.Finish(); err == nil || err.Error() != "--resume continues a plan item; it cannot be combined with --next" {
		t.Fatalf("%v", err)
	}
	o, s, _ = parse(t, "-n", "x")
	if err := o.Validate(s); err == nil || err.Error() != "COUNT must be a whole number (got 'x')" {
		t.Fatalf("%v", err)
	}
}
