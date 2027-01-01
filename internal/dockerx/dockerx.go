// Package dockerx runs things in the agent container: the `docker run` command line
// of in_container, the gh and git wrappers built on it and the verified pull. It ports
// the "Docker wrappers" section of tests/oracle/run-legacy.sh.
package dockerx

import (
	"os"
	"os/exec"
	"time"

	"github.com/yildirimarda/agentloop/internal/execx"
)

// Config is what shapes a container: the settings and the per-run state that in_container reads.
type Config struct {
	Image, Platform, Memory, CPUs string
	RepoDir, RunID, Name          string // Name is the container name ("" = none)
	GradleMount, SwiftPMMount     string // "volume:path" or ""
	SkillsMount, GuardMount       string
	// ReadOnly are the paths of the project (relative to RepoDir) the host trusts and executes later: the
	// agent may read them but a prompt-injected session must not rewrite them.
	ReadOnly                    []string
	OpenRouterKey, AnthropicKey string
	CodexKey, NvidiaKey         string
	GHToken                     string // GH_RUN_TOKEN when set, else the agent token
	OCConfig, ClaudeSmall       string // inline engine config and the haiku slot, "" = off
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
	a = append(a, "--add-host=host.docker.internal:host-gateway", "-v", c.RepoDir+":/work", "-v", volumeName("agent-venv", c.RepoDir)+":/work/.venv", "-v", volumeName("agent-cache", c.RepoDir)+":/home/agent/.cache")
	opt("-v", c.GradleMount)
	opt("-v", c.SwiftPMMount)
	a = append(a, "-v", volumeName("agent-claude-home", c.RepoDir)+":/home/agent/.claude")
	opt("-v", c.SkillsMount)
	opt("-v", c.GuardMount)
	for _, p := range c.ReadOnly {
		a = append(a, "-v", c.RepoDir+"/"+p+":/work/"+p+":ro")
	}
	// the keys travel through the environment of the docker client ("-e NAME" takes the value from it), not through
	// the argument list, where any local user could read them with ps
	a = append(a, "-e", "OPENROUTER_API_KEY", "-e", "ANTHROPIC_API_KEY", "-e", "CODEX_API_KEY", "-e", "NVIDIA_API_KEY", "-e", "GH_TOKEN")
	if c.OCConfig != "" {
		a = append(a, "-e", "OPENCODE_CONFIG_CONTENT="+c.OCConfig)
	}
	if c.ClaudeSmall != "" {
		a = append(a, "-e", "ANTHROPIC_DEFAULT_HAIKU_MODEL="+c.ClaudeSmall)
	}
	a = append(a, "-e", "GH_PROMPT_DISABLED=1", "-e", "GH_NO_UPDATE_NOTIFIER=1", "-e", "GRAPHIFY_QUERY_LOG_DISABLE=1", c.Image)
	return append(a, args...)
}

// Env is the environment entries the docker client needs for RunArgs: the keys and tokens.
func (c Config) Env() []string {
	return []string{"OPENROUTER_API_KEY=" + c.OpenRouterKey, "ANTHROPIC_API_KEY=" + c.AnthropicKey, "CODEX_API_KEY=" + c.CodexKey,
		"NVIDIA_API_KEY=" + c.NvidiaKey, "GH_TOKEN=" + c.GHToken}
}

// Cmd is the docker command for one run of args in the image, secrets in its environment.
func (c Config) Cmd(args ...string) execx.Cmd {
	return execx.Cmd{Name: "docker", Args: c.RunArgs(args...), Env: c.Env()}
}

// Docker runs commands in the container.
type Docker struct {
	Run   execx.Runner
	Cfg   Config
	Sleep func(time.Duration) // pause between pull retries; nil = time.Sleep
	// AfterRun runs on the host after every container command that is not a gh call: the container can write
	// .git/config, and the host must not trust what a verify or push step left there (nil = nothing).
	AfterRun func()
}

// InContainer is in_container: docker run with the project mounted, the keys and the gh token set.
func (d *Docker) InContainer(args ...string) execx.Result {
	r := d.Run.Run(d.Cfg.Cmd(args...))
	if d.AfterRun != nil && (len(args) == 0 || args[0] != "gh") {
		d.AfterRun()
	}
	return r
}

// InContainerCombined is in_container with `2>&1`: the program's standard error comes back in Stdout, in order.
func (d *Docker) InContainerCombined(args ...string) execx.Result {
	c := d.Cfg.Cmd(args...)
	c.Merge = true
	r := d.Run.Run(c)
	if d.AfterRun != nil {
		d.AfterRun()
	}
	return r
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

// ProtectedPaths are the files and directories of the project that the host executes or reads for its
// own decisions (git hooks, the binary, the shim, the local settings). Only those that exist are listed:
// docker would create a missing mount source as a directory on the host.
func ProtectedPaths(repoDir string) []string {
	var out []string
	for _, p := range []string{".git/hooks", ".agentloop-bin", ".agentloop.local", "run.sh"} {
		if _, err := os.Stat(repoDir + "/" + p); err != nil {
			continue
		}
		// a tracked file git must be able to rewrite (a merge that changes run.sh): a bind mount would make
		// that fail with EBUSY. Tracked changes show up in the PR diff anyway.
		if p == "run.sh" && exec.Command("git", "-C", repoDir, "ls-files", "--error-unmatch", "run.sh").Run() == nil {
			continue
		}
		out = append(out, p)
	}
	return out
}

// volumeName is a named volume of one project: the venv, the package cache and the claude home are not shared
// between projects, so a session in one project cannot plant hooks, skills or a .venv that another project's
// container (with its own tokens) would then run.
func volumeName(base, repoDir string) string { return base + "-" + Slug(repoDir) }
