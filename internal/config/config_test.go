package config

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// The key list must equal SETTING_KEYS of template/run.sh while that file exists.
func TestKeysMatchRunSh(t *testing.T) {
	b, err := os.ReadFile("../../template/run.sh")
	if err != nil {
		t.Skip("template/run.sh not found")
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

func TestParseSaveArgs(t *testing.T) {
	cases := []struct {
		args []string
		ok   bool
	}{
		{[]string{"--save", "MODEL=x"}, true},
		{[]string{"--save", "MODEL=x", "--save", "RPM=3"}, true},
		{[]string{"--save", "MODEL="}, true},
		{[]string{"--save", "NOPE=x"}, false},
		{[]string{"--save", "MODEL"}, false},
		{[]string{"--save"}, false},
		{[]string{"--save", "MODEL=x", "--next"}, false},
		{[]string{"--next"}, false},
		{nil, false},
	}
	for _, c := range cases {
		if _, ok := ParseSaveArgs(c.args); ok != c.ok {
			t.Errorf("%v: got %v want %v", c.args, ok, c.ok)
		}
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
