package coverage

import (
	"bytes"
	"github.com/yildirimarda/agentloop/internal/oracle"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(content), 0o644)
}

func TestIdsOf(t *testing.T) {
	got := strings.Join(uniq(idsOf([]byte("F-01,F-02 (API-7) xF-03 T-primary_dark.\nT-Bad F-1F-2 -F-9 API-12"))), " ")
	if got != "API-12 API-7 F-01 F-02 F-1 T-primary_dark" {
		t.Fatalf("got %q", got)
	}
}

// --coverage must print what run.sh prints on the same project.
func TestRunAgainstBash(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		oracle.Skip(t, "no bash")
	}
	src, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "run.sh"), src, 0o755)
	exec.Command("git", "-C", dir, "init", "-q").Run()
	put(t, dir, "SPEC.md", "# spec\nF-01 login\nF-02 logout\nF-03 profile\nAPI-01 POST /login\nAPI-02 GET /me\nT-primary color\nT-spacing-lg\n")
	put(t, dir, "PLAN.md", "- [ ] build F-01 and API-01\n- [x] tokens T-primary, F-03\n")
	put(t, dir, "OTHER.md", "- [ ] F-01 there\n- [ ] API-02 there\n")
	put(t, dir, "tests/a_test.py", "# covers F-01 and F-02\n")
	put(t, dir, "tests/sub/b.txt", "API-01 T-primary")
	os.WriteFile(filepath.Join(dir, "tests/blob.bin"), []byte("F-03\x00\x01"), 0o644)
	put(t, dir, "app/src/test/X.kt", "// API-02\n")
	put(t, dir, "NOSPEC.md", "no ids here\n")
	cases := [][]string{
		{"--coverage", "SPEC.md"},
		{"--coverage", "SPEC.md", "--against", "OTHER.md"},
		{"--coverage", "SPEC.md", "--tests", "tests"},
		{"--coverage", "SPEC.md", "--tests", "tests", "--tests", "nodir", "--tests", "app/src/test"},
		{"--coverage", "NOSPEC.md"},
		{"--coverage", "MISSING.md"},
		{"--coverage", "SPEC.md", "--against", "MISSING.md"},
	}
	for _, args := range cases {
		cmd := exec.Command("bash", append([]string{"./run.sh"}, args...)...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "AGENTLOOP_IMPL=")
		var bo, be bytes.Buffer
		cmd.Stdout, cmd.Stderr = &bo, &be
		cmd.Run()
		wantRC := cmd.ProcessState.ExitCode()
		o := Options{Plan: "PLAN.md"}
		for i := 1; i < len(args); i += 2 {
			switch args[i-1] {
			case "--coverage":
				o.Spec = args[i]
			case "--against":
				o.Against = args[i]
			case "--tests":
				o.Tests = append(o.Tests, args[i])
			}
		}
		var go1, go2 bytes.Buffer
		old, _ := os.Getwd()
		os.Chdir(dir)
		rc := Run(&go1, &go2, o)
		os.Chdir(old)
		if bo.Len() == 0 && be.Len() == 0 {
			t.Fatalf("%v: run.sh printed nothing", args)
		}
		if go1.String() != bo.String() || go2.String() != be.String() || rc != wantRC {
			t.Errorf("%v: rc go %d bash %d\n--- go out\n%s--- bash out\n%s--- go err\n%s--- bash err\n%s", args, rc, wantRC, go1.String(), bo.String(), go2.String(), be.String())
		}
	}
}

func TestIdsOfMultiByteSeparator(t *testing.T) {
	got := idsOf([]byte("• F-01 and —F-02 and （API-03\n"))
	want := []string{"F-01", "F-02", "API-03"}
	if len(got) != len(want) {
		t.Fatalf("got %q want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %q want %q", got, want)
		}
	}
}
