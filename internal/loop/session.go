package loop

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/config"
	"github.com/yildirimarda/agentloop/internal/engine"
	"github.com/yildirimarda/agentloop/internal/plan"
	"github.com/yildirimarda/agentloop/internal/prompts"
)

func (l *Loop) setModel(m string) {
	l.C.Model = m
	l.Sess.Set.Model = m
}

func (l *Loop) setEngine(e string) {
	l.C.Engine = e
	l.Sess.Set.Engine = e
}

// RunAgent is run_agent: one session with the provider-error retries around it.
func (l *Loop) RunAgent(prompt string) int {
	CheckInterrupt() // a second session must never start after Ctrl+C
	l.Retry.Once = l.Sess.Once
	l.Retry.LastLog = l.Sess.LastTranscript
	l.Retry.Rebase = func() {
		l.Repo.Guard() // the session that just ended could write .git/config: check it before host git runs on it
		l.Repo.RebaseIfPRMerged()
	}
	l.Retry.Out = func(s string) { l.println(s) }
	l.Retry.ClockIn = func(secs int64) string { return l.now().Add(time.Duration(secs) * time.Second).Format("15:04") }
	l.Retry.Base = l.C.Base
	// bash hands every prompt over as $(prompt_...), which drops its trailing newlines
	rc := l.Retry.Run(strings.TrimRight(prompt, "\n"))
	l.Repo.Guard() // the container can write .git/config; the host must not run what it planted
	CheckInterrupt()
	return rc
}

// GraphSync keeps the knowledge graph current so the agent can query it instead of reading whole
// files. Never fatal: Graphify is an optimisation, not a dependency. --code-only means pure
// tree-sitter: no LLM calls, no API key, no network.
func (l *Loop) GraphSync(force bool) {
	if !l.C.UseGraph {
		return
	}
	l.println("> syncing knowledge graph")
	_, err := os.Stat("graphify-out/graph.json")
	if err == nil && !force {
		if l.D.InContainer("graphify", "update", ".", "--no-cluster").OK() {
			l.info("graph updated")
		} else {
			l.info("graph update failed (continuing without it)")
		}
		return
	}
	if l.D.InContainer("graphify", "extract", ".", "--code-only", "--no-cluster", "--force").OK() {
		l.info("graph built")
	} else {
		l.info("graph build failed (continuing without it)")
	}
}

// GraphContext asks the graph once, up front, for the task text: a local query (no LLM, no network),
// clipped, handed to the session as "Where to start". Never fatal.
func (l *Loop) GraphContext(task string) string {
	if !l.C.UseGraph || !l.C.GraphContext {
		return ""
	}
	if _, err := os.Stat("graphify-out/graph.json"); err != nil {
		return ""
	}
	r := l.D.InContainer("graphify", "query", task, "--budget", fmt.Sprint(l.C.GraphBudget))
	if !r.OK() {
		return ""
	}
	ls := strings.Split(strings.TrimSuffix(r.Stdout, "\n"), "\n")
	if len(ls) > 60 {
		ls = ls[:60]
	}
	return strings.TrimRight(strings.Join(ls, "\n"), "\n") // like $(...): no trailing newline
}

// NudgeUncommitted asks the same engine ONCE to finish when a session stopped before the commit, push
// and PR step (typically a small model ending with "let me know if you'd like me to commit"): nobody
// answers in a non-interactive run. Only when no PR exists: with a PR, a dirty tree is deliberate.
func (l *Loop) NudgeUncommitted(item string) bool {
	if !l.Repo.Dirty() {
		return false
	}
	if _, ok := l.GH.CurrentPR(); ok {
		return false
	}
	l.println()
	l.info("the session ended with uncommitted changes and no PR — asking it once to finish")
	l.RunAgent(prompts.Nudge(item))
	return true
}

var roleNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
var roleModelRe = regexp.MustCompile(`^[Mm]odel:[[:space:]]*([^[:space:]]+)[[:space:]]*$`)

// RoleLoad is role_load: a "role: NAME" detail line loads .agents/roles/NAME.md and appends it to this
// item's prompt; a first line "model: ID" in the file also routes the item to that model (unless the
// item has its own model: line). No line, or an unknown role: nothing changes.
func (l *Loop) RoleLoad(details []string) {
	l.itemRoleText, l.roleModel = "", ""
	r := plan.DetailValue("role", details)
	if r == "" {
		return
	}
	if !roleNameRe.MatchString(r) {
		l.info(fmt.Sprintf("role: '%s' is not a plain role name — ignored", r))
		return
	}
	f := ".agents/roles/" + r + ".md"
	b, err := os.ReadFile(f)
	if err != nil {
		l.info(fmt.Sprintf("role: no %s — ignored", f))
		return
	}
	text := string(b)
	first, rest, _ := strings.Cut(text, "\n")
	first = strings.TrimRight(first, "\r")
	if m := roleModelRe.FindStringSubmatch(first); m != nil && config.ValidModel(m[1]) {
		l.roleModel = m[1]
		l.itemRoleText = strings.TrimRight(rest, "\n")
	} else {
		l.itemRoleText = strings.TrimRight(text, "\n")
	}
	suffix := ""
	if l.roleModel != "" {
		suffix = " (model " + l.roleModel + ")"
	}
	l.info("role: " + r + suffix)
}

// EngineKeys loads the credentials of an engine into the container configuration.
func (l *Loop) EngineKeys(eng string) error {
	cfg := &l.D.Cfg
	switch eng {
	case engine.Claude:
		if cfg.AnthropicKey == "" {
			v, err := l.Secrets.Require("anthropic")
			if err != nil {
				return err
			}
			cfg.AnthropicKey = v
		}
	case engine.Codex:
		if cfg.CodexKey == "" {
			v, err := l.Secrets.Require("codex")
			if err != nil {
				return err
			}
			cfg.CodexKey = v
		}
	default:
		if cfg.OpenRouterKey == "" && cfg.NvidiaKey == "" {
			v, err := l.Secrets.Require("openrouter")
			if err != nil {
				return err
			}
			cfg.OpenRouterKey = v
		}
	}
	return nil
}

// RouteApply is route_apply: detail lines under an item can pick the engine and/or model for that item
// alone ("engine: claude", "model: vendor/x"): hard items to a stronger model, cheap ones to a free one.
func (l *Loop) RouteApply(details []string) error {
	e, m := plan.DetailValue("engine", details), plan.DetailValue("model", details)
	if m != "" && !config.ValidModel(m) {
		l.info(fmt.Sprintf("routing: model '%s' on this item is not a model id (prose?) — ignored", m))
		m = ""
	}
	if m == "" {
		m = l.roleModel
	}
	if e == "" && m == "" {
		return nil
	}
	switch e {
	case "", "opencode", "claude", "codex":
	default:
		l.info(fmt.Sprintf("routing: unknown engine '%s' on this item — ignored", e))
		e = ""
	}
	if e == "" && m == "" {
		return nil
	}
	l.routeEngine, l.routeModel, l.routed = l.C.Engine, l.C.Model, true
	if e != "" && e != l.C.Engine {
		l.setEngine(e)
		l.setModel("") // the old model id means nothing to another engine
		cfg := &l.D.Cfg
		a, c, o := cfg.AnthropicKey, cfg.CodexKey, cfg.OpenRouterKey
		if err := l.EngineKeys(e); err != nil {
			return err
		}
		// a key the run did not start with is read for this item only: the sessions after it do not get it
		l.routeUndo = func() {
			if a == "" {
				cfg.AnthropicKey = ""
			}
			if c == "" {
				cfg.CodexKey = ""
			}
			if o == "" {
				cfg.OpenRouterKey = ""
			}
		}
	}
	if m != "" {
		l.setModel(m)
	}
	where := l.C.Engine
	if l.C.Model != "" {
		where += " · " + l.C.Model
	}
	l.info("routing: this item runs on " + where)
	return nil
}

// RouteRestore undoes the routing before the next item.
func (l *Loop) RouteRestore() {
	if !l.routed {
		return
	}
	l.setEngine(l.routeEngine)
	l.setModel(l.routeModel)
	if l.routeUndo != nil {
		l.routeUndo()
		l.routeUndo = nil
	}
	l.routed = false
}

// EscalateOn and EscalateOff bracket a fix session: it runs on the stronger model.
func (l *Loop) EscalateOn() {
	m, note, ok := l.Esc.On(l.C.Model, l.routed)
	if !ok {
		return
	}
	l.setModel(m)
	l.itemEsc = true
	l.info(note)
}
func (l *Loop) EscalateOff() { l.setModel(l.Esc.Off(l.C.Model)) }

// UseFallbackModel switches to the next model of FALLBACK_MODELS after a session that yielded nothing.
// The failed attempt's history row is closed under the model that failed, so --stats shows which
// models produce empty sessions.
func (l *Loop) UseFallbackModel() bool {
	m, msg, ok := l.Fall.Next(l.C.Model)
	if !ok {
		return false
	}
	if l.itemOpen {
		mode, text := l.itemMode, l.itemText
		l.ItemEnd("no-pr")
		l.ItemBegin(mode, text)
	}
	l.setModel(m)
	l.println()
	l.println(msg)
	return true
}
