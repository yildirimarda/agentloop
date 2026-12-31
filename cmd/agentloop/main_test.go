package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/yildirimarda/agentloop/internal/cli"
)

func call(args ...string) (int, string, string) {
	var out, errw bytes.Buffer
	rc := run(args, &out, &errw)
	return rc, out.String(), errw.String()
}

func inTempDir(t *testing.T) {
	t.Helper()
	old, _ := os.Getwd()
	os.Chdir(t.TempDir())
	t.Cleanup(func() { os.Chdir(old) })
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

func TestHandlesOnlyWhatItServes(t *testing.T) {
	for _, a := range [][]string{{"--save", "MODEL=x"}, {"--save", "NOPE=1"}, {"--help"}, {"--model", "m", "-h"}, {"--save", "A=1", "--next"}, {"--next"}, {}, {"--lint-plan"}, {"-n", "3"}, {"-n", "x", "--save", "RPM=1"}} { // --save acts before any value is checked, as in bash

		if rc, _, _ := call(append([]string{"--handles"}, a...)...); rc != 0 {
			t.Errorf("%v must be handled, rc=%d", a, rc)
		}
	}
	// malformed input and modes not ported yet stay on bash
	for _, a := range [][]string{{"--doctor"}, {"--task"}, {"--save", "MODEL"}, {"--bogus"}, {"--set", "NOPE=1"}} {
		if rc, _, _ := call(append([]string{"--handles"}, a...)...); rc != 1 {
			t.Errorf("%v must stay on bash, rc=%d", a, rc)
		}
	}
}

func TestHelpIsTheRunShUsage(t *testing.T) {
	inTempDir(t)
	rc, out, _ := call("--help")
	if rc != 0 || out != cli.Usage {
		t.Fatalf("rc=%d, help differs from the embedded usage", rc)
	}
}

func TestSaveWritesTheLocalFile(t *testing.T) {
	inTempDir(t)
	rc, out, _ := call("--save", "MODEL=m1")
	b, _ := os.ReadFile(".agentloop.local")
	if rc != 0 || string(b) != "MODEL=m1\n" || out != "saved MODEL=m1 to .agentloop.local\n" {
		t.Fatalf("rc=%d file=%q out=%q", rc, b, out)
	}
}

func TestSaveUnknownKeyFails(t *testing.T) {
	inTempDir(t)
	rc, _, errw := call("--save", "NOPE=1")
	if rc != 1 || !strings.HasPrefix(errw, "error: unknown setting 'NOPE' (known: ENGINE MODEL") {
		t.Fatalf("rc=%d err=%q", rc, errw)
	}
}

func TestSaveWarnsAboutUnknownLocalKeysLikeBash(t *testing.T) {
	inTempDir(t)
	os.WriteFile(".agentloop.local", []byte("BOGUS=1\n"), 0o644)
	_, _, errw := call("--save", "RPM=2")
	if errw != "warning: ignoring unknown setting 'BOGUS' in .agentloop.local\n" {
		t.Fatalf("err=%q", errw)
	}
}

func TestNextShowsThePlan(t *testing.T) {
	inTempDir(t)
	os.WriteFile("PLAN.md", []byte("- [x] a\n- [ ] b\n  - detail\n- [ ] c\n"), 0o644)
	rc, out, _ := call("--next")
	want := "done:      1\nremaining: 2\nnext:      b\n           - detail\n"
	if rc != 0 || out != want {
		t.Fatalf("rc=%d out=%q", rc, out)
	}
	os.WriteFile("PLAN.md", []byte("prose only\n"), 0o644)
	_, out, _ = call("--next")
	if !strings.Contains(out, "next:      <nothing left>") || !strings.Contains(out, "note: no '- [ ]' items found.") {
		t.Fatalf("out=%q", out)
	}
	os.Remove("PLAN.md")
	rc, _, errw := call("--next")
	if rc != 1 || errw != "error: PLAN.md not found. Bootstrap it:  ./run.sh --init \"<description>\"\n" {
		t.Fatalf("rc=%d err=%q", rc, errw)
	}
	if rc, _, errw = call("--next", "--rpm", "x"); rc != 1 || errw != "error: RPM must be a whole number (got 'x')\n" {
		t.Fatalf("a bad value must be refused before anything runs: rc=%d err=%q", rc, errw)
	}
}

func TestOtherModesAreNotImplementedYet(t *testing.T) {
	inTempDir(t)
	rc, _, errw := call("--doctor")
	if rc != 2 || !strings.Contains(errw, "not implemented") {
		t.Fatalf("rc=%d err=%q", rc, errw)
	}
}

func TestUnknownEngineIsRefusedBeforeAnything(t *testing.T) {
	inTempDir(t)
	os.WriteFile("PLAN.md", []byte("- [ ] a\n"), 0o644)
	rc, _, errw := call("--next", "--engine", "gemini")
	if rc != 1 || errw != "error: unknown engine: 'gemini' (use opencode, claude or codex)\n" {
		t.Fatalf("rc=%d err=%q", rc, errw)
	}
}
