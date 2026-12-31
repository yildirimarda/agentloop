// Package secrets finds the keys and tokens a run needs: the macOS keychain first, then
// an environment variable (Linux, WSL, CI). It ports secret_env_name, secret_optional and
// require_secret of tests/oracle/run-legacy.sh. A secret is never printed or logged here.
package secrets

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/yildirimarda/agentloop/internal/execx"
)

// EnvName is the environment variable that stands in for a keychain entry ("" when there is none).
func EnvName(name string) string {
	switch name {
	case "openrouter":
		return "OPENROUTER_API_KEY"
	case "anthropic":
		return "ANTHROPIC_API_KEY"
	case "codex":
		return "CODEX_API_KEY"
	case "nvidia":
		return "NVIDIA_API_KEY"
	case "gh-agent":
		return "AGENTLOOP_GH_AGENT_TOKEN"
	case "gh-admin":
		return "AGENTLOOP_GH_ADMIN_TOKEN"
	case "agentloop-notify":
		return "AGENTLOOP_NOTIFY_URL"
	}
	return ""
}

// Store looks secrets up.
type Store struct {
	Run    execx.Runner
	Getenv func(string) string
	// HasSecurity says whether the macOS `security` command exists; nil checks the PATH.
	HasSecurity func() bool
}

func (s *Store) hasSecurity() bool {
	if s.HasSecurity != nil {
		return s.HasSecurity()
	}
	_, err := exec.LookPath("security")
	return err == nil
}

// Optional returns the secret, or "" when neither the keychain nor the environment has it.
func (s *Store) Optional(name string) string {
	val := ""
	if s.hasSecurity() {
		r := s.Run.Run(execx.Cmd{Name: "security", Args: []string{"find-generic-password", "-s", name, "-w"}})
		if r.OK() {
			val = strings.TrimSuffix(r.Stdout, "\n")
		}
	}
	if val == "" {
		if v := EnvName(name); v != "" {
			val = s.Getenv(v)
		}
	}
	return val
}

// Require is require_secret: the secret, or an error whose text tells how to add it.
func (s *Store) Require(name string) (string, error) {
	if v := s.Optional(name); v != "" {
		return v, nil
	}
	msg := fmt.Sprintf("secret '%s' not found. Add it to the macOS keychain:\n  security add-generic-password -s %s -a \"$USER\" -w '<secret>'", name, name)
	if v := EnvName(name); v != "" {
		msg += "\nor, on Linux / CI, export " + v
	}
	return "", fmt.Errorf("%s", msg)
}
