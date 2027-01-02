package safefs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteFileDoesNotFollowASymlink(t *testing.T) {
	dir := t.TempDir()
	victim := filepath.Join(dir, "victim")
	os.WriteFile(victim, []byte("keep"), 0o644)
	link := filepath.Join(dir, "logs-file")
	os.Symlink(victim, link)
	if err := WriteFile(link, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(victim); string(b) != "keep" {
		t.Fatalf("the symlink target was overwritten: %q", b)
	}
	if b, _ := os.ReadFile(link); string(b) != "new" {
		t.Fatalf("%q", b)
	}
	os.Remove(link)
	os.Symlink(victim, link)
	if f, err := OpenAppend(link, 0o644); err == nil {
		f.Close()
		t.Fatal("OpenAppend followed a symlink")
	}
}

func TestHardLinkedFileIsRefused(t *testing.T) {
	dir := t.TempDir()
	tracked := filepath.Join(dir, "tracked")
	if err := os.WriteFile(tracked, []byte("keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "history.tsv")
	if err := os.Link(tracked, link); err != nil {
		t.Skip("no hard links here")
	}
	if err := WriteFile(link, []byte("x"), 0o644); err == nil {
		t.Fatal("WriteFile wrote through a hard link")
	}
	if f, err := OpenAppend(link, 0o644); err == nil {
		f.Close()
		t.Fatal("OpenAppend opened a hard link")
	}
	if f, err := Create(link); err == nil {
		f.Close()
		t.Fatal("Create opened a hard link")
	}
	if b, _ := os.ReadFile(tracked); string(b) != "keep\n" {
		t.Fatalf("tracked file changed: %q", b)
	}
}
