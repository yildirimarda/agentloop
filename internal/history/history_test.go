package history

import (
	"bytes"
	"github.com/yildirimarda/agentloop/internal/oracle"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const header = "ts\tmode\tengine\tmodel\toutcome\tpr\tfixes\tsessions\ttokens\tcost\tsecs\tgraph\titem\n"

var fixtures = map[string]string{
	"basic": header +
		"2026-12-01T10:00:00Z\titem\topencode\tnvidia-nim/nemotron\tmerged\t1\t0\t1\t250000\t0.0000\t240\t1\tAdd the thing\n" +
		"2026-12-01T10:10:00Z\titem\topencode\tnvidia-nim/nemotron\tmerged\t2\t1\t2\t480000\t0.0000\t400\t1\tAdd the other thing\n" +
		"2026-12-01T10:20:00Z\titem\tclaude\tclaude-sonnet\tblocked\t3\t0\t1\t90000\t0.4123\t120\t0\tSomething hard that needs a human\n" +
		"2026-12-01T10:30:00Z\tinit\topencode\tnvidia-nim/nemotron\tplan-pr\t4\t0\t1\t1000\t0.0000\t30\t0\tdraft the plan\n" +
		"2026-12-01T10:40:00Z\titem\topencode\tnvidia-nim/nemotron\tno-pr\t-\t0\t1\t5000\t0.0000\t60\t0\tNothing came out\n" +
		"2026-12-02T09:00:00Z\titem\topencode\tnvidia-nim/nemotron\tci-failed\t5\t2\t3\t700000\t0.0000\t900\t1\tRed CI that stays red\n" +
		"2026-12-02T09:30:00Z\titem\topencode\tnvidia-nim/nemotron\ttoken-cap\t6\t0\t1\t3100000\t0.0000\t1500\t1\tToo big: a very long item text that is cut at sixty characters for the table\n" +
		"2026-12-02T10:00:00Z\titem\topencode\tnvidia-nim/nemotron\tmerged\t7\t0\t1\t100\t0.0000\t5\t0\tAdd the thing\n",
	"ties":       header + strings.Repeat("2026-12-03T10:00:00Z\titem\tcodex\tgpt\tmerged\t9\t1\t1\t1000\t0.5000\t60\t0\tsame\n", 3) + "2026-12-03T11:00:00Z\titem\tcodex\tgpt\tmerged\t10\t0\t1\t2000\t0.5000\t60\t0\tmore tokens\n",
	"noncost":    header + "2026-12-03T10:00:00Z\titem\topencode\tm\tmerged\t-\t0\t1\t0\t0\t10\t0\tfree\n",
	"short":      header + "2026-12-03T10:00:00Z\titem\topencode\tm\tmerged\n",
	"empty":      "",
	"headeronly": header,
	"unicode":    header + "2026-12-03T10:00:00Z\titem\topencode\tvendör/m\tmerged\t1\t0\t1\t10\t0.001\t7\t0\tÜber item <b>&\n",
}

// The Go output must equal what the awk code of run.sh prints for the same history.
func TestStatsAndReportAgainstBash(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		oracle.Skip(t, "no bash")
	}
	src, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	// the Go output copies the byte-counting awk of macOS; an awk that counts characters pads and cuts differently
	if out, err := exec.Command("awk", "BEGIN { print length(\"·\") }").Output(); err != nil || strings.TrimSpace(string(out)) != "2" {
		t.Skip("this awk counts characters, not bytes: the output is not comparable")
	}
	for name, content := range fixtures {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "run.sh"), src, 0o755)
		os.MkdirAll(filepath.Join(dir, "logs"), 0o755)
		os.WriteFile(filepath.Join(dir, File), []byte(content), 0o644)
		exec.Command("git", "-C", dir, "init", "-q").Run()
		for _, mode := range [][]string{{"--stats"}, {"--report"}, {"--report", "html"}} {
			cmd := exec.Command("bash", append([]string{"./run.sh"}, mode...)...)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "AGENTLOOP_IMPL=")
			want, _ := cmd.CombinedOutput()
			if len(want) == 0 {
				t.Fatalf("%s %v: run.sh printed nothing", name, mode)
			}
			wantHTML, _ := os.ReadFile(filepath.Join(dir, "logs/report.html"))
			os.Remove(filepath.Join(dir, "logs/report.html"))

			var got bytes.Buffer
			old, _ := os.Getwd()
			os.Chdir(dir)
			if mode[0] == "--stats" {
				Stats(&got, File)
			} else {
				Report(&got, File, len(mode) > 1)
			}
			gotHTML, _ := os.ReadFile(filepath.Join(dir, "logs/report.html"))
			os.Remove(filepath.Join(dir, "logs/report.html"))
			os.Chdir(old)
			// awk pads %-Ns by bytes (macOS) or by characters (some Linux awks): compare the text, not the padding
			squash := func(x string) string { return strings.Join(strings.Fields(x), " ") }
			if squash(got.String()) != squash(string(want)) {
				t.Errorf("%s %v:\n--- go\n%s\n--- bash\n%s", name, mode, got.String(), want)
			}
			if string(gotHTML) != string(wantHTML) {
				t.Errorf("%s %v html differs:\n--- go\n%s\n--- bash\n%s", name, mode, gotHTML, wantHTML)
			}
		}
	}
}

func TestNumAndIsZero(t *testing.T) {
	for in, want := range map[string]float64{"12": 12, "0.5": 0.5, " 7 ": 7, "-": 0, "abc": 0, "3x": 3, "1e3": 1000, "": 0} {
		if got := Num(in); got != want {
			t.Errorf("Num(%q) = %v, want %v", in, got, want)
		}
	}
	if !IsZero("0") || !IsZero("0.0") || IsZero("") || IsZero("-") || IsZero("1") {
		t.Error("IsZero")
	}
}

func TestAppendWritesTheHeaderOnceAndCleansTheText(t *testing.T) {
	p := filepath.Join(t.TempDir(), "logs", "history.tsv")
	now := time.Date(2026, 12, 31, 9, 5, 7, 0, time.UTC)
	long := strings.Repeat("x", 200)
	Append(p, Entry{Mode: "item", Engine: "opencode", Model: "default", Outcome: "merged", PR: "12", Fixes: 1, Sessions: 2, Tokens: 3000, Cost: "0.0020", Secs: 61, Graph: 1, Text: "a\tb\nc"}, now)
	Append(p, Entry{Mode: "task", Engine: "claude", Model: "m -> big", Outcome: "no-pr", Text: long}, now)
	b, _ := os.ReadFile(p)
	lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if len(lines) != 3 || lines[0]+"\n" != HeaderLine {
		t.Fatalf("file: %q", b)
	}
	if lines[1] != "2026-12-31T09:05:07Z\titem\topencode\tdefault\tmerged\t12\t1\t2\t3000\t0.0020\t61\t1\ta b c" {
		t.Fatalf("row 1: %q", lines[1])
	}
	if !strings.Contains(lines[2], "\t-\t") || !strings.HasSuffix(lines[2], "\t"+strings.Repeat("x", 140)) {
		t.Fatalf("row 2: %q", lines[2])
	}
	rows, n, ok := Load(p)
	if !ok || n != 3 || len(rows) != 2 || rows[0].F(13) != "a b c" {
		t.Fatalf("load: %v %d %v", rows, n, ok)
	}
}
