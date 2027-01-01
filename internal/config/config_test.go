package config

import (
	"bytes"
	"github.com/yildirimarda/agentloop/internal/oracle"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The key list must equal SETTING_KEYS of tests/oracle/run-legacy.sh while that file exists.
func TestKeysMatchRunSh(t *testing.T) {
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	m := regexp.MustCompile(`(?s)\nSETTING_KEYS="(.*?)"\n`).FindSubmatch(b)
	if m == nil {
		t.Fatal("SETTING_KEYS not found in run.sh")
	}
	if got := strings.Fields(string(m[1])); !reflect.DeepEqual(got, Keys) {
		t.Fatalf("keys differ from run.sh:\n go: %v\nbash: %v", Keys, got)
	}
}

func TestParseLocal(t *testing.T) {
	in := "# comment\nMODEL=\"openrouter/a/b\"\r\nVERIFY_CMD='make test'\nBOGUS=1\nlower=2\nRPM=5\nMODEL=late\nNOTIFY=no-newline"
	l, err := ParseLocal(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"MODEL": "late", "VERIFY_CMD": "make test", "RPM": "5", "NOTIFY": "no-newline"}
	if !reflect.DeepEqual(l.Values, want) {
		t.Fatalf("values: %v", l.Values)
	}
	if !reflect.DeepEqual(l.Order, []string{"MODEL", "VERIFY_CMD", "RPM", "NOTIFY"}) {
		t.Fatalf("order: %v", l.Order)
	}
	if len(l.Warnings) != 1 || l.Warnings[0] != "warning: ignoring unknown setting 'BOGUS' in .agentloop.local" {
		t.Fatalf("warnings: %v", l.Warnings)
	}
}

func TestSaveRejectsAnUnknownKeyAfterSavingTheEarlierOnes(t *testing.T) {
	dir := t.TempDir()
	err := Save(dir, []KV{{"RPM", "4"}, {"NOPE", "1"}, {"MODEL", "x"}}, &bytes.Buffer{})
	if err == nil || !strings.HasPrefix(err.Error(), "unknown setting 'NOPE' (known: ENGINE MODEL") {
		t.Fatalf("got %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, LocalFile)); string(b) != "RPM=4\n" {
		t.Fatalf("file: %q", b)
	}
}

func TestSaveReplacesAndKeeps(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, LocalFile)
	os.WriteFile(p, []byte("# mine\nMODEL=old\nRPM=1"), 0o644) // no trailing newline
	var out bytes.Buffer
	if err := Save(dir, []KV{{"MODEL", " new "}, {"VERIFY_CMD", "make test"}}, &out); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if string(b) != "# mine\nRPM=1\nMODEL=new\nVERIFY_CMD=make test\n" {
		t.Fatalf("file: %q", b)
	}
	if out.String() != "saved MODEL=new to .agentloop.local\nsaved VERIFY_CMD=make test to .agentloop.local\n" {
		t.Fatalf("output: %q", out.String())
	}
}

func TestSaveCreatesTheFile(t *testing.T) {
	dir := t.TempDir()
	if err := Save(dir, []KV{{"RPM", "4"}}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, LocalFile)); string(b) != "RPM=4\n" {
		t.Fatalf("file: %q", b)
	}
}

func TestSaveRefusesAValueTheNextRunWouldRefuse(t *testing.T) {
	dir := t.TempDir()
	var out strings.Builder
	if err := Save(dir, []KV{{"RPM", "many"}}, &out); err == nil {
		t.Fatal("RPM=many must not be saved")
	}
	if _, err := os.Stat(filepath.Join(dir, LocalFile)); err == nil {
		t.Fatal("nothing must be written when the value is refused")
	}
	if err := Save(dir, []KV{{"RPM", "20"}}, &out); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, LocalFile)); string(b) != "RPM=20\n" {
		t.Fatalf("%q", b)
	}
}
