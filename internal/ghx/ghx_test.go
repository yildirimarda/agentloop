package ghx

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
)

// fakeGH answers gh calls by the text after the image name ("pr view 7 --json ...").
type fakeGH struct {
	execx.Fake
	answers func(call string) (string, int)
	calls   []string
}

func newClient(answers func(string) (string, int)) (*Client, *fakeGH) {
	f := &fakeGH{answers: answers}
	f.Handler = func(c execx.Cmd) execx.Result {
		a := strings.Join(c.Args, "\x00")
		i := strings.Index(a, "\x00agent\x00")
		call := strings.TrimPrefix(strings.ReplaceAll(a[i+len("\x00agent\x00"):], "\x00", " "), "gh ")
		f.calls = append(f.calls, call)
		out, code := answers(call)
		return execx.Result{Stdout: out, Code: code}
	}
	d := &dockerx.Docker{Run: f, Cfg: dockerx.Config{Image: "agent", RepoDir: "/p", RunID: "1"}}
	return &Client{D: d}, f
}

type clock struct{ t time.Time }

func (c *clock) now() time.Time        { return c.t }
func (c *clock) sleep(d time.Duration) { c.t = c.t.Add(d) }

func waiter(c *Client, cl *clock, info *[]string) *Waiter {
	return &Waiter{C: c, TimeoutMin: 5, Env: Env{Now: cl.now, Sleep: cl.sleep, Base: "main", Info: func(s string) { *info = append(*info, s) }}}
}

func TestWaitMerged(t *testing.T) {
	calls := 0
	c, _ := newClient(func(call string) (string, int) {
		calls++
		if calls < 3 {
			return "OPEN CLEAN MERGEABLE abc\n", 0
		}
		return "MERGED CLEAN MERGEABLE abc\n", 0
	})
	cl := &clock{time.Unix(1000, 0)}
	var info []string
	code, why := waiter(c, cl, &info).Wait("7")
	if code != Merged || why != "" || strings.Join(info, "|") != "merged" {
		t.Fatalf("%d %q %v", code, why, info)
	}
}

func TestWaitClosedConflictBehind(t *testing.T) {
	for state, want := range map[string]struct {
		code int
		why  string
	}{
		"CLOSED CLEAN MERGEABLE h": {Closed, "the PR was closed without merging"},
		"OPEN DIRTY CONFLICTING h": {NeedsUpdate, "it conflicts with main"},
		"OPEN CLEAN CONFLICTING h": {NeedsUpdate, "it conflicts with main"},
		"OPEN BEHIND MERGEABLE h":  {NeedsUpdate, "it is behind main"},
	} {
		c, _ := newClient(func(call string) (string, int) {
			if strings.HasPrefix(call, "pr view") {
				return state + "\n", 0
			}
			return "", 0
		})
		cl := &clock{time.Unix(1000, 0)}
		var info []string
		if code, why := waiter(c, cl, &info).Wait("7"); code != want.code || why != want.why {
			t.Errorf("%s: %d %q", state, code, why)
		}
	}
}

func TestWaitCIFailsAfterTheOthersFinish(t *testing.T) {
	round := 0
	c, f := newClient(func(call string) (string, int) {
		switch {
		case strings.HasPrefix(call, "pr view"):
			return "OPEN BLOCKED MERGEABLE sha1\n", 0
		case strings.HasPrefix(call, "api repos/{owner}/{repo}/actions/runs"):
			round++
			if round == 1 {
				return "1\tlint\tcompleted\tfailure\n2\ttest\tin_progress\t\n", 0
			}
			return "1\tlint\tcompleted\tfailure\n2\ttest\tcompleted\tsuccess\n", 0
		}
		return "", 0
	})
	cl := &clock{time.Unix(1000, 0)}
	var info []string
	code, _ := waiter(c, cl, &info).Wait("7")
	if code != CIFailed {
		t.Fatalf("code %d info %v", code, info)
	}
	if info[0] != "a check failed — waiting for the remaining checks to finish" || info[1] != "CI failed on PR #7 (failed runs: 1, still running: 0)" {
		t.Fatalf("%v", info)
	}
	if !strings.Contains(strings.Join(f.calls, "\n"), "head_sha=sha1&per_page=30") {
		t.Fatal("the runs of the head commit were not asked for")
	}
}

func TestWaitRerunsACancelledRunOnce(t *testing.T) {
	c, f := newClient(func(call string) (string, int) {
		switch {
		case strings.HasPrefix(call, "pr view"):
			return "OPEN CLEAN MERGEABLE sha\n", 0
		case strings.HasPrefix(call, "api repos"):
			return "9\tbuild\tcompleted\tcancelled\n", 0
		}
		return "", 0
	})
	cl := &clock{time.Unix(1000, 0)}
	var info []string
	w := waiter(c, cl, &info)
	w.TimeoutMin = 1
	code, why := w.Wait("7")
	reruns := 0
	for _, x := range f.calls {
		if x == "run rerun 9" {
			reruns++
		}
	}
	if reruns != 1 || code != CIFailed {
		t.Fatalf("reruns %d code %d why %q info %v", reruns, code, why, info)
	}
}

func TestWaitTimeoutMessage(t *testing.T) {
	c, _ := newClient(func(call string) (string, int) {
		switch {
		case strings.HasPrefix(call, "pr view"):
			return "OPEN BLOCKED MERGEABLE sha\n", 0
		case strings.HasPrefix(call, "api repos"):
			return "3\tci\tin_progress\t\n", 0
		}
		return "", 0
	})
	cl := &clock{time.Unix(1000, 0)}
	var info []string
	w := waiter(c, cl, &info)
	w.TimeoutMin = 1
	code, why := w.Wait("7")
	want := "timed out after 1m — merge state: BLOCKED (blocked by branch protection — a required check never reported, or a review is required); still running: ci"
	if code != TimedOut || why != want {
		t.Fatalf("%d\n%q", code, why)
	}
	if info[len(info)-1] != "timed out waiting for PR #7 — "+want {
		t.Fatalf("%v", info)
	}
}

func TestMergeStateHint(t *testing.T) {
	if got := MergeStateHint("", "main"); got != "GitHub could not say (no answer)" {
		t.Fatal(got)
	}
	if got := MergeStateHint("WEIRD", "main"); got != "GitHub could not say (WEIRD)" {
		t.Fatal(got)
	}
	if got := MergeStateHint("BEHIND", "dev"); got != "behind dev (branch protection wants it up to date)" {
		t.Fatal(got)
	}
}

func TestCleanJobLog(t *testing.T) {
	raw := "job\tstep\t2026-12-01T10:00:00.123Z error: boom\njob\tstep\t2026-12-01T10:00:01Z second\tline\nplain line\njob\tstep\tPost job cleanup.\njob\tstep\tnever shown\n"
	want := "error: boom\nsecond\tline\nplain line\n"
	if got := CleanJobLog(raw); got != want {
		t.Fatalf("%q", got)
	}
	var b strings.Builder
	for i := 0; i < 100; i++ {
		b.WriteString("l" + string(rune('a'+i%26)) + "\n")
	}
	if n := strings.Count(CleanJobLog(b.String()), "\n"); n != 60 {
		t.Fatalf("tail of %d lines", n)
	}
	if CleanJobLog("") != "" {
		t.Fatal("empty in, empty out")
	}
}

func TestCIFailLog(t *testing.T) {
	c, _ := newClient(func(call string) (string, int) {
		switch {
		case strings.HasPrefix(call, "pr view"):
			return "sha9\n", 0
		case strings.HasPrefix(call, "api repos"):
			return "11\ttests\n12\tbuild\n", 0
		case call == "run view 11 --json jobs --jq .jobs[] | select(.conclusion==\"failure\" or .conclusion==\"timed_out\") | [.databaseId, .name] | @tsv":
			return "101\tunit\n", 0
		case strings.HasPrefix(call, "run view 12 --json jobs"):
			return "", 0
		case call == "run view --job 101 --log-failed":
			return "j\ts\t2026-12-01T10:00:00Z FAILED test_x\n", 0
		}
		return "", 0
	})
	cl := &clock{time.Unix(1000, 0)}
	l := &CILog{C: c, Env: Env{Now: cl.now, Sleep: cl.sleep}, Dir: t.TempDir()}
	var status string
	got := l.Failing("7", func(s string) { status = s })
	want := "### FAILED JOB: tests / unit\nFAILED test_x\n### workflow \"build\" (run 12) did not finish — no failed job recorded (cancelled/timed out)"
	if got != want {
		t.Fatalf("%q", got)
	}
	if !strings.HasPrefix(status, "CI log captured: 3 lines (trace: ") {
		t.Fatalf("%q", status)
	}
}

func TestTypedReaders(t *testing.T) {
	c, _ := newClient(func(call string) (string, int) {
		switch {
		case strings.Contains(call, "--json files") && strings.Contains(call, "additions"):
			return "10\t2\tsrc/a.go\n0\t5\tpackage-lock.json\nbad line\n", 0
		case strings.Contains(call, "--json labels"):
			return "automated\nplan\n", 0
		case strings.Contains(call, "--json number"):
			return "42\n", 0
		}
		return "", 1
	})
	if fs := c.Files("3"); len(fs) != 2 || fs[0] != (File{10, 2, "src/a.go"}) {
		t.Fatalf("%v", fs)
	}
	if l := c.Labels("3"); len(l) != 2 || l[1] != "plan" {
		t.Fatalf("%v", l)
	}
	if n, ok := c.CurrentPR(); !ok || n != "42" {
		t.Fatal(n, ok)
	}
	if c.Title("3") != "" || c.AddLabel("3", "x") {
		t.Fatal("a failing gh gives empty text and false")
	}
}

func TestTrustGate(t *testing.T) {
	for a, want := range map[string]bool{"OWNER": true, "MEMBER": true, "COLLABORATOR": true, "NONE": false, "CONTRIBUTOR": false, "": false} {
		if TrustedAssociation(a) != want {
			t.Errorf("%q", a)
		}
	}
	if !strings.Contains(TrustedJQ(false), "author_association") || strings.Contains(TrustedJQ(true), "author_association") || !strings.Contains(TrustedJQ(true), `"Bot"`) {
		t.Fatal("--trust-input drops the association filter but never admits bots")
	}
}

func TestReviewFeedbackKeepsTheNewestBytes(t *testing.T) {
	big := strings.Repeat("x", 9000)
	c, f := newClient(func(call string) (string, int) {
		switch {
		case strings.Contains(call, "/reviews"):
			return "old " + big + "\n", 0
		case strings.Contains(call, "/pulls/7/comments"):
			return "new " + big + "\n", 0
		}
		return "", 0
	})
	got := c.ReviewFeedback("7", false)
	if len(got) != 12000 || !strings.HasSuffix(got, big+"\n") || strings.Contains(got, "old ") {
		t.Fatalf("len %d", len(got))
	}
	if len(f.calls) != 3 || !strings.Contains(f.calls[0], "author_association") {
		t.Fatalf("%v", f.calls)
	}
}

func TestCommentCountAndCloses(t *testing.T) {
	body := "Plan item: x"
	var edited string
	c, _ := newClient(func(call string) (string, int) {
		switch {
		case strings.HasSuffix(call, "--jq length"):
			return "4\n", 0
		case strings.Contains(call, "--json body"):
			return body + "\n", 0
		case strings.HasPrefix(call, "pr edit 5 --body "):
			edited = strings.TrimPrefix(call, "pr edit 5 --body ")
			return "", 0
		}
		return "", 0
	})
	if c.CommentCount("5") != 4 {
		t.Fatal("count")
	}
	var info []string
	c.EnsureClosesIssue("5", "12", func(s string) { info = append(info, s) })
	if !strings.HasSuffix(edited, "Closes #12") || info[0] != `linked PR #5 to issue #12 (added "Closes #12")` {
		t.Fatalf("%q %v", edited, info)
	}
	body = "Fixes #12 already"
	edited = ""
	c.EnsureClosesIssue("5", "12", func(string) {})
	if edited != "" {
		t.Fatal("an existing link must be left alone")
	}
	body = "mentions #123 only"
	c.EnsureClosesIssue("5", "12", func(string) {})
	if edited == "" {
		t.Fatal("#123 is not #12")
	}
}

func TestFilesComeFromThePaginatedPullsAPI(t *testing.T) {
	var seen string
	c, _ := newClient(func(call string) (string, int) {
		seen = call
		return "1\t0\ta.go\n", 0
	})
	fs, ok := c.FilesOK("7")
	if !ok || len(fs) != 1 || !strings.Contains(seen, "pulls/7/files") || !strings.Contains(seen, "--paginate") {
		t.Fatalf("%v %v %q", fs, ok, seen)
	}
	c.FilePathsOK("7")
	if !strings.Contains(seen, "previous_filename") {
		t.Fatalf("a renamed file's old path must be read too: %q", seen)
	}
}

func TestAPIFileLimitFailsClosed(t *testing.T) {
	var b strings.Builder
	for i := 0; i < maxPullFiles; i++ {
		b.WriteString("1\t0\tf" + strconv.Itoa(i) + ".go\n")
	}
	c, _ := newClient(func(string) (string, int) { return b.String(), 0 })
	if _, ok := c.FilesOK("7"); ok {
		t.Fatal("a PR at the API's file cap is not seen whole")
	}
	if _, ok := c.FilePathsOK("7"); ok {
		t.Fatal("same for the path list")
	}
}
