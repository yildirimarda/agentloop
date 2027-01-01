package engine

import (
	"github.com/yildirimarda/agentloop/internal/oracle"
	"os"
	"reflect"
	"regexp"
	"testing"
)

func TestCommandLines(t *testing.T) {
	for name, c := range map[string]struct {
		o    Options
		want []string
	}{
		"claude":         {Options{Engine: Claude}, []string{"claude", "-p", "P", "--permission-mode", "bypassPermissions", "--output-format", "stream-json", "--verbose"}},
		"claude model":   {Options{Engine: Claude, Model: "sonnet"}, []string{"claude", "-p", "P", "--permission-mode", "bypassPermissions", "--output-format", "stream-json", "--verbose", "--model", "sonnet"}},
		"codex":          {Options{Engine: Codex}, []string{"codex", "exec", "--json", "--dangerously-bypass-approvals-and-sandbox", "P"}},
		"codex model":    {Options{Engine: Codex, Model: "gpt"}, []string{"codex", "exec", "--json", "--dangerously-bypass-approvals-and-sandbox", "-c", `model="gpt"`, "P"}},
		"opencode":       {Options{Engine: OpenCode}, []string{"opencode", "run", "--format", "json", "P"}},
		"opencode model": {Options{Engine: OpenCode, Model: "v/m"}, []string{"opencode", "run", "--format", "json", "-m", "v/m", "P"}},
	} {
		if got := Command(c.o, "P"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q", name, got)
		}
	}
	got := Command(Options{Engine: OpenCode, Model: "v/m", Headroom: true}, "P")
	if got[0] != "bash" || got[1] != "-c" || got[3] != "_" || !reflect.DeepEqual(got[4:], []string{"opencode", "run", "--format", "json", "-m", "v/m", "P"}) {
		t.Fatalf("%q", got)
	}
}

// The headroom script is the one in run.sh, character for character.
func TestHeadroomScriptMatchesRunSh(t *testing.T) {
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	m := regexp.MustCompile(`(?s)profile: coding\)"\n    in_container bash -c '(.*?)' _ opencode run`).FindSubmatch(b)
	if m == nil || string(m[1]) != headroomScript {
		t.Fatal("headroomScript differs from the script in run_agent_once")
	}
}

func TestOverrides(t *testing.T) {
	for _, c := range []struct {
		engine, small string
		headroom      bool
		oc, cs        string
	}{
		{Claude, "haiku", false, "", "haiku"},
		{Claude, "", true, "", ""},
		{OpenCode, "", false, "", ""},
		{OpenCode, "v/small", false, `{"small_model":"v/small"}`, ""},
		{OpenCode, "", true, `{"provider":{"openrouter":{"options":{"baseURL":"http://127.0.0.1:8787/v1"}}}}`, ""},
		{OpenCode, "v/s", true, `{"small_model":"v/s","provider":{"openrouter":{"options":{"baseURL":"http://127.0.0.1:8787/v1"}}}}`, ""},
		{Codex, "x", true, "", ""},
	} {
		oc, cs := Overrides(c.engine, c.small, c.headroom)
		if oc != c.oc || cs != c.cs {
			t.Errorf("%+v: %q %q", c, oc, cs)
		}
	}
}
