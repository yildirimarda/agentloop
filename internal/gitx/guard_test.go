package gitx

import (
	"github.com/yildirimarda/agentloop/internal/oracle"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestShellQuote(t *testing.T) {
	for in, want := range map[string]string{"main": "main", "feature/x-1.2": "feature/x-1.2", "": "''", "a b": `a\ b`} {
		if got := shellQuote(in); got != want {
			t.Errorf("%q: %q want %q", in, got, want)
		}
	}
}

func TestGuardMatchesRunSh(t *testing.T) {
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	m := regexp.MustCompile(`(?s)cat >> "\$f" <<'GUARD'\n(.*?)\nGUARD\n`).FindSubmatch(b)
	if m == nil || string(m[1])+"\n" != guardBody {
		t.Fatal("internal/gitx/guard.sh differs from the heredoc of write_git_guard in run.sh")
	}
}

// The file Go writes must be the file write_git_guard writes, byte for byte.
func TestWriteGuardAgainstBash(t *testing.T) {
	src, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	fn := regexp.MustCompile(`(?ms)^write_git_guard\(\) \{.*?^\}`).FindString(string(src))
	if fn == "" {
		t.Fatal("write_git_guard not found")
	}
	for _, base := range []string{"main", "release/2026-1", "master"} {
		dir := t.TempDir()
		os.MkdirAll(filepath.Join(dir, "logs"), 0o755)
		cmd := exec.Command("bash", "-c", fn+"\nwrite_git_guard; printf '%s' \"$GUARD_MOUNT\"")
		cmd.Env = append(os.Environ(), "REPO_DIR="+dir, "BASE_BRANCH="+base)
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		want, _ := os.ReadFile(filepath.Join(dir, GuardPath))
		os.Remove(filepath.Join(dir, GuardPath))
		mount, err := WriteGuard(dir, base)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := os.ReadFile(filepath.Join(dir, GuardPath))
		if string(got) != string(want) || mount != string(out) {
			t.Errorf("%s: file equal %v, mount go %q bash %q", base, string(got) == string(want), mount, out)
		}
		if st, _ := os.Stat(filepath.Join(dir, GuardPath)); st.Mode().Perm()&0o100 == 0 {
			t.Error("the guard must be executable")
		}
	}
	_ = strings.TrimSpace
}
