package secrets

import (
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"

	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/oracle"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestKeychainBeatsEnvironmentAndTheFallbackWorks(t *testing.T) {
	f := &execx.Fake{Handler: func(c execx.Cmd) execx.Result {
		if c.Args[2] == "openrouter" {
			return execx.Result{Stdout: "from-keychain\n"}
		}
		return execx.Result{Code: 44}
	}}
	s := &Store{Run: f, Getenv: env(map[string]string{"OPENROUTER_API_KEY": "from-env", "NVIDIA_API_KEY": "nv-env"}), HasSecurity: func() bool { return true }}
	if got := s.Optional("openrouter"); got != "from-keychain" {
		t.Fatalf("%q", got)
	}
	if got := s.Optional("nvidia"); got != "nv-env" {
		t.Fatalf("a missing keychain entry falls back to the environment: %q", got)
	}
	if got := s.Optional("anthropic"); got != "" {
		t.Fatalf("%q", got)
	}
	noSec := &Store{Run: f, Getenv: env(map[string]string{"OPENROUTER_API_KEY": "from-env"}), HasSecurity: func() bool { return false }}
	n := len(f.Calls)
	if got := noSec.Optional("openrouter"); got != "from-env" || len(f.Calls) != n {
		t.Fatalf("without a keychain only the environment is read: %q", got)
	}
}

func TestRequireMessage(t *testing.T) {
	s := &Store{Run: &execx.Fake{}, Getenv: env(nil), HasSecurity: func() bool { return false }}
	_, err := s.Require("gh-agent")
	want := "secret 'gh-agent' not found. Add it to the macOS keychain:\n  security add-generic-password -s gh-agent -a \"$USER\" -w '<secret>'\nor, on Linux / CI, export AGENTLOOP_GH_AGENT_TOKEN"
	if err == nil || err.Error() != want {
		t.Fatalf("%v", err)
	}
	if _, err := s.Require("unknown-thing"); err == nil || strings.Contains(err.Error(), "export") {
		t.Fatalf("a secret without an environment name has no export hint: %v", err)
	}
}

// The environment names and the message must be the ones run.sh uses.
func TestAgainstBash(t *testing.T) {
	src, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	var prelude strings.Builder
	prelude.WriteString("die() { echo \"error: $*\" >&2; exit 1; }\n")
	for _, f := range []string{"secret_env_name", "secret_optional", "require_secret"} {
		prelude.WriteString(regexp.MustCompile(`(?ms)^`+f+`\(\) \{.*?^\}`).FindString(string(src)) + "\n")
	}
	for _, n := range []string{"openrouter", "anthropic", "codex", "nvidia", "gh-agent", "gh-admin", "agentloop-notify", "other"} {
		out, _ := exec.Command("bash", "-c", prelude.String()+`secret_env_name "$1"`, "x", n).Output()
		if got := strings.TrimSpace(string(out)); got != EnvName(n) {
			t.Errorf("EnvName(%s): go %q bash %q", n, EnvName(n), got)
		}
		cmd := exec.Command("bash", "-c", prelude.String()+`require_secret V "$1"`, "x", n)
		cmd.Env = []string{"PATH=/usr/bin:/bin"} // no security command, no variables
		bout, _ := cmd.CombinedOutput()
		s := &Store{Run: &execx.Fake{}, Getenv: env(nil), HasSecurity: func() bool { return false }}
		_, gerr := s.Require(n)
		if want := strings.TrimSuffix(string(bout), "\n"); gerr == nil || "error: "+gerr.Error() != want {
			t.Errorf("Require(%s):\n go: %v\nbash: %q", n, gerr, want)
		}
	}
}
