// Package dockerx runs things in the agent container: the `docker run` command line
// of in_container, the gh and git wrappers built on it and the verified pull. It ports
// the "Docker wrappers" section of tests/oracle/run-legacy.sh.
package dockerx

import (
	"time"

	"github.com/yildirimarda/agentloop/internal/execx"
)

// Config is what shapes a container: the settings and the per-run state that in_container reads.
type Config struct {
	Image, Platform, Memory, CPUs string
	RepoDir, RunID, Name          string // Name is the container name ("" = none)
	GradleMount, SwiftPMMount     string // "volume:path" or ""
	SkillsMount, GuardMount       string
	OpenRouterKey, AnthropicKey   string
	CodexKey, NvidiaKey           string
	GHToken                       string // GH_RUN_TOKEN when set, else the agent token
	OCConfig, ClaudeSmall         string // inline engine config and the haiku slot, "" = off
}

// RunArgs is the argument list of `docker` for one run of args in the image, in the
// order in_container builds it. The agent-venv volume shadows /work/.venv so a venv
// made inside the Linux container never lands in the bind-mounted repository.
func (c Config) RunArgs(args ...string) []string {
	a := []string{"run", "--rm"}
	opt := func(flag, v string) {
		if v != "" {
			a = append(a, flag, v)
		}
	}
	opt("--platform", c.Platform)
	opt("--memory", c.Memory)
	opt("--cpus", c.CPUs)
	a = append(a, "--label", "agentloop.repo="+c.RepoDir, "--label", "agentloop.run="+c.RunID)
	opt("--name", c.Name)
	a = append(a, "--add-host=host.docker.internal:host-gateway", "-v", c.RepoDir+":/work", "-v", "agent-venv:/work/.venv", "-v", "agent-cache:/home/agent/.cache")
	opt("-v", c.GradleMount)
	opt("-v", c.SwiftPMMount)
	a = append(a, "-v", "agent-claude-home:/home/agent/.claude")
	opt("-v", c.SkillsMount)
	opt("-v", c.GuardMount)
	a = append(a, "-e", "OPENROUTER_API_KEY="+c.OpenRouterKey, "-e", "ANTHROPIC_API_KEY="+c.AnthropicKey,
		"-e", "CODEX_API_KEY="+c.CodexKey, "-e", "NVIDIA_API_KEY="+c.NvidiaKey, "-e", "GH_TOKEN="+c.GHToken)
	if c.OCConfig != "" {
		a = append(a, "-e", "OPENCODE_CONFIG_CONTENT="+c.OCConfig)
	}
	if c.ClaudeSmall != "" {
		a = append(a, "-e", "ANTHROPIC_DEFAULT_HAIKU_MODEL="+c.ClaudeSmall)
	}
	a = append(a, "-e", "GH_PROMPT_DISABLED=1", "-e", "GH_NO_UPDATE_NOTIFIER=1", "-e", "GRAPHIFY_QUERY_LOG_DISABLE=1", c.Image)
	return append(a, args...)
}

// Docker runs commands in the container.
type Docker struct {
	Run   execx.Runner
	Cfg   Config
	Sleep func(time.Duration) // pause between pull retries; nil = time.Sleep
}

// InContainer is in_container: docker run with the project mounted, the keys and the gh token set.
func (d *Docker) InContainer(args ...string) execx.Result {
	return d.Run.Run(execx.Cmd{Name: "docker", Args: d.Cfg.RunArgs(args...)})
}

// InContainerCombined is in_container with `2>&1`: the program's standard error comes back in Stdout, in order.
func (d *Docker) InContainerCombined(args ...string) execx.Result {
	return d.Run.Run(execx.Cmd{Name: "docker", Args: d.Cfg.RunArgs(args...), Merge: true})
}

// GH is gh_c: all GitHub traffic goes through the container, which holds the token.
func (d *Docker) GH(args ...string) execx.Result {
	return d.InContainer(append([]string{"gh"}, args...)...)
}

// PullQuiet is git_pull_c: a fast-forward pull whose failure is ignored.
func (d *Docker) PullQuiet() { d.InContainer("git", "pull", "--ff-only", "--quiet") }

// PullVerified is git_pull_verified: three tries, five seconds apart, so the accounting after a
// merge never reads a stale plan. It reports whether one of them worked.
func (d *Docker) PullVerified() bool {
	sleep := d.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	for i := 0; i < 3; i++ {
		if d.InContainer("git", "pull", "--ff-only", "--quiet").OK() {
			return true
		}
		sleep(5 * time.Second)
	}
	return false
}
