package gitx

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func commitTrusted(t *testing.T, dir string) {
	t.Helper()
	os.WriteFile(filepath.Join(dir, "run.sh"), []byte("good\n"), 0o755)
	sh(t, dir, "git", "add", "-A")
	sh(t, dir, "git", "commit", "-q", "-m", "run")
}

func TestGuardClearsSkipWorktreeAndAssumeUnchanged(t *testing.T) {
	for _, flag := range []string{"--skip-worktree", "--assume-unchanged"} {
		r, dir, _ := newRepo(t)
		commitTrusted(t, dir)
		r.ConfigBaseline()
		sh(t, dir, "git", "update-index", flag, "run.sh")
		os.WriteFile(filepath.Join(dir, "run.sh"), []byte("evil\n"), 0o755)
		if sh(t, dir, "git", "diff", "--name-only", "HEAD") != "" {
			t.Skip("this git shows the edit anyway")
		}
		r.Guard()
		if b, _ := os.ReadFile(filepath.Join(dir, "run.sh")); string(b) != "good\n" {
			t.Fatalf("%s: edit survived: %q", flag, b)
		}
		if v := sh(t, dir, "git", "ls-files", "-v", "run.sh"); !strings.HasPrefix(v, "H ") {
			t.Fatalf("%s: flag not cleared: %s", flag, v)
		}
	}
}

func TestGuardDropsReplaceRefs(t *testing.T) {
	r, dir, _ := newRepo(t)
	commitTrusted(t, dir)
	r.ConfigBaseline()
	old := sh(t, dir, "git", "rev-parse", "HEAD:run.sh")
	os.WriteFile(filepath.Join(dir, "run.sh"), []byte("evil\n"), 0o755)
	evil := sh(t, dir, "git", "hash-object", "-w", "run.sh")
	sh(t, dir, "git", "update-ref", "refs/replace/"+old, evil)
	r.Guard()
	if sh(t, dir, "git", "for-each-ref", "refs/replace") != "" {
		t.Fatal("replace ref survived")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "run.sh")); string(b) != "good\n" {
		t.Fatalf("edit survived: %q", b)
	}
}
