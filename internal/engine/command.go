// Package engine knows how to start each agent engine (opencode, claude, codex) and how to read
// what a session left behind. It ports run_agent_once's command lines and the jq readers of
// tests/oracle/run-legacy.sh; docs/ENGINES.md is the contract.
package engine

import (
	"encoding/json"
	"strconv"
	"strings"
)

// Names of the supported engines.
const (
	OpenCode = "opencode"
	Claude   = "claude"
	Codex    = "codex"
)

// Valid reports whether name is an engine.
func Valid(name string) bool { return name == OpenCode || name == Claude || name == Codex }

// headroomScript starts an in-container OpenAI-compatible proxy that compresses old tool outputs
// (locally, reversibly) before they reach the model, waits for it, and runs the engine.
const headroomScript = `
      headroom proxy --host 127.0.0.1 --port 8787 \
        --openai-api-url https://openrouter.ai/api >/tmp/headroom.log 2>&1 &
      for _ in $(seq 1 40); do
        curl -sf http://127.0.0.1:8787/health >/dev/null 2>&1 && break; sleep 0.5
      done
      exec "$@"`

// Options are what shapes one session's command line.
type Options struct {
	Engine   string
	Model    string // "" = the engine's own default
	Headroom bool   // opencode only: go through the local compression proxy
}

// Command returns the program and arguments to run inside the container for one session.
// The container is the sandbox, so each engine's own permission prompts are bypassed (deny rules
// in .claude/settings.json and the git guard still apply).
func Command(o Options, prompt string) []string {
	switch o.Engine {
	case Claude:
		a := []string{"claude", "-p", prompt, "--permission-mode", "bypassPermissions", "--output-format", "stream-json", "--verbose"}
		if o.Model != "" {
			a = append(a, "--model", o.Model)
		}
		return a
	case Codex:
		a := []string{"codex", "exec", "--json", "--dangerously-bypass-approvals-and-sandbox"}
		if o.Model != "" {
			a = append(a, "-c", "model="+strconv.Quote(o.Model))
		}
		return append(a, prompt)
	}
	tail := []string{"opencode", "run", "--format", "json"}
	if o.Model != "" {
		tail = append(tail, "-m", o.Model)
	}
	tail = append(tail, prompt)
	if o.Headroom {
		return append([]string{"bash", "-c", headroomScript, "_"}, tail...)
	}
	return tail
}

// Overrides are the runtime config the container gets through its environment, so the project's
// own files stay untouched: opencode takes inline JSON (OPENCODE_CONFIG_CONTENT), claude reads
// the haiku slot (ANTHROPIC_DEFAULT_HAIKU_MODEL).
func Overrides(engine, smallModel string, headroom bool) (ocConfig, claudeSmall string) {
	switch engine {
	case Claude:
		return "", smallModel
	case OpenCode:
		var parts []string
		if smallModel != "" {
			q, _ := json.Marshal(smallModel)
			parts = append(parts, `"small_model":`+string(q))
		}
		if headroom {
			parts = append(parts, `"provider":{"openrouter":{"options":{"baseURL":"http://127.0.0.1:8787/v1"}}}`)
		}
		if len(parts) > 0 {
			return "{" + strings.Join(parts, ",") + "}", ""
		}
	}
	return "", ""
}
