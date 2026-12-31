package main

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func call(args ...string) (int, string, string) {
	var out, errw bytes.Buffer
	rc := run(args, &out, &errw)
	return rc, out.String(), errw.String()
}

func TestVersion(t *testing.T) {
	rc, out, _ := call("--version")
	if rc != 0 || out != "agentloop dev\n" {
		t.Fatalf("got rc=%d out=%q", rc, out)
	}
}

func TestCapabilitiesAreListedOnePerLine(t *testing.T) {
	old := modes
	defer func() { modes = old }()
	modes = []string{"--report", "--stats"}
	rc, out, _ := call("--capabilities")
	if rc != 0 || out != "--report\n--stats\n" {
		t.Fatalf("got rc=%d out=%q", rc, out)
	}
}

func TestNoModesYet(t *testing.T) {
	if _, out, _ := call("--capabilities"); out != "" {
		t.Fatalf("an empty binary must hand nothing over, got %q", out)
	}
}

func TestUnknownModeFails(t *testing.T) {
	rc, _, errw := call("--task")
	if rc != 2 || !strings.Contains(errw, "not implemented") {
		t.Fatalf("got rc=%d err=%q", rc, errw)
	}
}

// The help text is a golden file: change it on purpose, with -update-golden semantics by hand.
func TestHelpGolden(t *testing.T) {
	want, err := os.ReadFile("testdata/help.golden")
	if err != nil {
		t.Fatal(err)
	}
	_, out, _ := call("--help")
	if out != string(want) {
		t.Fatalf("help text differs from testdata/help.golden:\n%s", out)
	}
}
