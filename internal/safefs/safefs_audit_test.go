package safefs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateIs0600(t *testing.T) {
	p := filepath.Join(t.TempDir(), "log")
	f, err := Create(p)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", st.Mode().Perm())
	}
}

func TestCreateDoesNotFollowASymlink(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim")
	os.WriteFile(victim, []byte("keep"), 0o644)
	p := filepath.Join(dir, "log")
	if err := os.Symlink(victim, p); err != nil {
		t.Fatal(err)
	}
	f, err := Create(p)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("transcript")
	f.Close()
	if b, _ := os.ReadFile(victim); string(b) != "keep" {
		t.Fatalf("the symlink target was written: %q", b)
	}
	if st, _ := os.Lstat(p); st.Mode()&os.ModeSymlink != 0 {
		t.Fatal("the symlink must be replaced by a regular file")
	}
	// a symlink appearing between the check and the open is refused by O_NOFOLLOW (OpenAppend shows it)
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	os.Symlink(victim, p)
	if f, err := OpenAppend(p, 0o600); err == nil {
		f.Close()
		t.Fatal("OpenAppend followed a symlink")
	}
}
