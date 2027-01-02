package main

import (
	"crypto/md5"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/yildirimarda/agentloop/internal/cli"
	"github.com/yildirimarda/agentloop/internal/config"
	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/flow"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/gitx"
	"github.com/yildirimarda/agentloop/internal/loop"
	"github.com/yildirimarda/agentloop/internal/plan"
	"github.com/yildirimarda/agentloop/internal/prompts"
	"github.com/yildirimarda/agentloop/internal/secrets"
	"github.com/yildirimarda/agentloop/internal/session"
	"github.com/yildirimarda/agentloop/internal/skills"
)

// loopModes are the modes that work: they need Docker, GitHub and an engine.
var loopModes = map[string]bool{"plan": true, "task": true, "issue": true, "review": true, "replan": true, "init": true, "lint": true, "ghsetup": true, "watchissues": true, "reindex": true}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }

// runLoop does what run.sh does after the settings are known: the preflight checks, the secrets, the
// run lock, and then the mode itself. out and errw are the terminal.
func runLoop(o *cli.Options, s *config.Settings, out, errw io.Writer) (rc int) {
	die := func(msg string) int { fmt.Fprintf(errw, "error: %s\n", msg); return 1 }
	runner := execx.OS{}
	cwd, _ := os.Getwd()
	repoDir, _ := filepath.Abs(cwd)
	if strings.Contains(repoDir, ":") { // docker would read the rest of the path as mount options
		return die("the project path contains a colon (" + repoDir + "); docker cannot mount it — move or rename the directory")
	}
	info := func(msg string) { fmt.Fprintf(out, "  %s\n", msg) }

	// the Tart settings reach scripts/tart-verify.sh (the host gate) through the environment
	os.Setenv("TART_IMAGE", s.Get("TART_IMAGE"))
	for _, k := range []string{"TART_CPUS", "TART_MEMORY"} {
		if v := s.Get(k); v != "" {
			os.Setenv(k, v)
		}
	}

	// ── the base branch ──
	repo := &gitx.Repo{Run: runner, Dir: repoDir, Mode: o.Mode, Plan: plan.File, ResumeBranch: o.ResumeBranch}
	base := s.Get("BASE_BRANCH")
	if base == "" {
		base = repo.DetectBaseBranch()
	}
	if !regexp.MustCompile(`^[A-Za-z0-9._/-]+$`).MatchString(base) {
		return die("BASE_BRANCH has odd characters (got '" + base + "')")
	}
	repo.Base = base

	// ── cheap guards: --init refuses to overwrite a plan somebody wrote ──
	if o.Mode == "init" {
		if _, err := os.Stat(plan.File); err == nil {
			stamp := ""
			if b, err := os.ReadFile(".agentloop"); err == nil {
				for _, l := range strings.Split(string(b), "\n") {
					if strings.HasPrefix(l, "hash:PLAN.md=") {
						stamp = strings.SplitN(l, "=", 2)[1]
						break
					}
				}
			}
			pb, _ := os.ReadFile(plan.File)
			if stamp != "" && fmt.Sprintf("%x", md5.Sum(pb)) == stamp {
				info("PLAN.md is the untouched installer skeleton — --init will replace it")
			} else {
				return die(plan.File + " already exists — refusing to overwrite it.\nUse ./run.sh --replan to restructure it, or delete the file first if you\nreally want a fresh start.")
			}
		}
	}

	// ── preflight ──
	if !runner.Run(execx.Cmd{Name: "docker", Args: []string{"info"}}).OK() {
		return die("Docker is not running. Start it with 'colima start' or open Docker Desktop.")
	}
	image := s.Get("IMAGE")
	if !runner.Run(execx.Cmd{Name: "docker", Args: []string{"image", "inspect", image}}).OK() {
		return die("image '" + image + "' not found. Build it:  ./run.sh --build")
	}
	if _, err := os.Stat("Dockerfile.agent"); err == nil {
		if ih := dockerx.ImageDockerfileHash(runner, image); ih != "" {
			if h, _ := dockerx.DockerfileHash(runner, repoDir); ih != h {
				fmt.Fprintf(out, "  ⚠ image '%s' was built from an older Dockerfile.agent — rebuild it: ./run.sh --build\n", image)
			}
		}
	}
	// A previous run killed with Ctrl+C / a crash can leave its container running against this
	// checkout. Containers are labelled per repo, so stop any leftovers before starting; a container
	// whose owning run.sh is still alive means a second run in this same checkout: refuse.
	stale := runner.Run(execx.Cmd{Name: "docker", Args: []string{"ps", "-a", "--filter", "label=agentloop.repo=" + repoDir, "--format", `{{.ID}} {{.Label "agentloop.run"}}`}})
	for _, line := range strings.Split(strings.TrimSpace(stale.Stdout), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		pidStr, _, _ := strings.Cut(strings.Join(f[1:], ""), "-")
		if pid, err := strconv.Atoi(pidStr); err == nil && pid > 0 && syscall.Kill(pid, 0) == nil {
			return die(fmt.Sprintf("another run.sh (pid %d) is already working in this checkout.\nStop it first (Ctrl+C in its terminal, or: kill %d).", pid, pid))
		}
		fmt.Fprintln(out, "  found a leftover agent container from an earlier run — stopping it")
		runner.Run(execx.Cmd{Name: "docker", Args: []string{"kill", f[0]}})
	}
	// The agent works in THIS checkout: refuse to start dirty (after restoring lockfile drift).
	if o.Mode != "ghsetup" && !o.Resume && repo.Git("rev-parse", "--git-dir").OK() {
		if repo.Dirty() {
			st := strings.TrimRight(repo.Git("status", "--porcelain").Stdout, "\n")
			lockOnly := !strings.Contains("\n"+st, "\n??")
			var paths []string
			for _, l := range strings.Split(st, "\n") {
				p := l
				if len(l) >= 4 {
					p = l[3:]
				}
				paths = append(paths, p)
				if !gitx.LockfilesRE.MatchString(p) {
					lockOnly = false
				}
			}
			if lockOnly {
				for _, p := range paths {
					repo.Git("checkout", "-q", "--", p)
				}
				fmt.Fprintf(out, "  restored lockfile drift (%s) left by an earlier run — a tool regenerated it behind the manifest's back\n", strings.Join(paths, " "))
			}
		}
		if repo.Dirty() {
			return die("working tree is not clean — commit or stash before starting a run.\nThe agent works in this same checkout; uncommitted changes would end up in\nits commits. See what's pending with:  git status")
		}
	}

	// ── secrets ──
	store := &secrets.Store{Run: runner, Getenv: os.Getenv}
	cfg := dockerx.Config{Image: image, Platform: s.Get("PLATFORM"), Memory: s.Get("DOCKER_MEMORY"), CPUs: s.Get("DOCKER_CPUS"), RepoDir: repoDir,
		RunID: fmt.Sprintf("%d-%d", os.Getpid(), time.Now().Unix())}
	if _, err := os.Stat(filepath.Join(repoDir, ".agentloop.local")); os.IsNotExist(err) {
		// an empty file now, so that it is mounted read-only: the agent must not be able to create one
		// (HOST_VERIFY_CMD, HUMAN_PATHS, GIT_GUARD) that the host then reads and runs
		_ = os.WriteFile(filepath.Join(repoDir, ".agentloop.local"), nil, 0o600)
		// keep it out of the "working tree is not clean" check where .gitignore does not cover it
		if !repo.Git("check-ignore", "-q", ".agentloop.local").OK() {
			if f, err := os.OpenFile(filepath.Join(repoDir, ".git", "info", "exclude"), os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644); err == nil {
				_, _ = f.WriteString(".agentloop.local\n")
				f.Close()
			}
		}
	}
	cfg.ReadOnly = dockerx.ProtectedPaths(repoDir)
	var err error
	if cfg.GradleMount, cfg.SwiftPMMount, err = dockerx.CacheMounts(repoDir, s.Get("CACHE_VOLUMES")); err != nil {
		return die(err.Error())
	}
	need := func(name string) (string, bool) {
		v, e := store.Require(name)
		if e != nil {
			die(e.Error())
			return "", false
		}
		return v, true
	}
	eng := s.Get("ENGINE")
	if o.Mode == "ghsetup" {
		var ok bool
		if cfg.GHToken, ok = need("gh-admin"); !ok {
			return 1
		}
	} else {
		var ok bool
		if cfg.GHToken, ok = need("gh-agent"); !ok {
			return 1
		}
		switch eng {
		case "claude":
			if cfg.AnthropicKey, ok = need("anthropic"); !ok {
				return 1
			}
			cfg.OpenRouterKey = store.Optional("openrouter")
		case "codex":
			if cfg.CodexKey, ok = need("codex"); !ok {
				return 1
			}
			cfg.OpenRouterKey = store.Optional("openrouter")
		default:
			if m := s.Get("MODEL"); regexp.MustCompile(`^nvidia[^/]*/`).MatchString(m) {
				if cfg.NvidiaKey, ok = need("nvidia"); !ok {
					return 1
				}
				cfg.OpenRouterKey = store.Optional("openrouter")
			} else {
				cfg.NvidiaKey = store.Optional("nvidia")
				if cfg.OpenRouterKey, ok = need("openrouter"); !ok {
					return 1
				}
			}
		}
	}
	_ = os.MkdirAll("logs", 0o755)
	if o.Mode == "plan" {
		if _, err := os.Stat(plan.File); err != nil {
			return die(plan.File + " not found. Bootstrap it first:  ./run.sh --init \"<project description>\"")
		}
	}
	if eng == "claude" {
		if st, err := os.Stat(filepath.Join(repoDir, skills.Dir)); err == nil && st.IsDir() {
			cfg.SkillsMount = filepath.Join(repoDir, skills.Dir) + ":/home/agent/.claude/skills:ro"
		}
	}
	if s.Get("GIT_GUARD") == "1" {
		if cfg.GuardMount, err = gitx.WriteGuard(repoDir, base); err != nil {
			return die(err.Error())
		}
		// the guard is mounted read-only at its container path; the same file must not be writable through /work either
		cfg.ReadOnly = append(cfg.ReadOnly, "logs/.git-guard")
	}

	// ── one-shot modes: keep awake, the run lock, the signal handler ──
	var caff *exec.Cmd
	if s.Get("KEEP_AWAKE") == "1" {
		if p, e := exec.LookPath("caffeinate"); e == nil {
			caff = exec.Command(p, "-i", "-w", strconv.Itoa(os.Getpid()))
			if caff.Start() == nil {
				info("keeping the Mac awake while this run lasts (caffeinate; --no-keep-awake to turn off)")
			}
		}
	}
	gitDirOut := strings.TrimSpace(repo.Git("rev-parse", "--git-dir").Stdout)
	if gitDirOut != "" && !filepath.IsAbs(gitDirOut) {
		gitDirOut = filepath.Join(repoDir, gitDirOut)
	}
	lock, lerr := gitx.Acquire(gitDirOut, os.Getpid(), os.Getenv, func(k, v string) { os.Setenv(k, v) }, info)
	if lerr != nil {
		return die(lerr.Error())
	}
	defer lock.Release()

	// Waiting goes through the sleep command, as in bash: the tests stub it (no real waiting, hooks
	// that run "while the loop sleeps"), and on a real machine it is the system's own sleep.
	plainSleep := func(dur time.Duration) {
		runner.Run(execx.Cmd{Name: "sleep", Args: []string{strconv.Itoa(int(math.Ceil(dur.Seconds())))}})
	}
	// the main goroutine notices an interrupt after each wait; goroutines (the watchdog) use plainSleep
	sleeper := func(dur time.Duration) {
		plainSleep(dur)
		loop.CheckInterrupt()
	}
	d := &dockerx.Docker{Run: runner, Cfg: cfg, Sleep: sleeper}
	gh := &ghx.Client{D: d}
	repo.D, repo.GH = d, gh
	repo.Info = info
	repo.Out = func(l string) { fmt.Fprintln(out, l) }
	var installed []string
	for _, f := range skills.List(skills.Dir) {
		installed = append(installed, filepath.Base(filepath.Dir(f)))
	}
	sk := prompts.Skills{Dir: skills.Dir, Present: installed}

	limits := session.Limits{RPM: atoi(s.Get("RPM")), RPD: atoi(s.Get("RPD")), TPM: atoi(s.Get("TPM")), TPD: atoi(s.Get("TPD")), ITPM: atoi(s.Get("ITPM")), OTPM: atoi(s.Get("OTPM"))}
	var limiter *session.Limiter
	if limits.Any() {
		limiter = &session.Limiter{Clock: session.Clock{Sleep: sleeper}, Limits: limits, Ledger: "logs/.rate-usage", Run: runner, Cache: s.Get("RATE_CACHE") == "1",
			Status: func(l string) { fmt.Fprintln(errw, l) }}
	}
	sess := &session.Runner{Docker: d, Stream: runner, Run: runner, Out: out, RunID: cfg.RunID, LogDir: "logs", TmpDir: os.TempDir(), Limiter: limiter, Clock: session.Clock{Sleep: sleeper}, Watch: session.Watchdog{Sleep: plainSleep},
		Set: session.Settings{Engine: eng, Model: s.Get("MODEL"), SmallModel: s.Get("SMALL_MODEL"), Headroom: s.Get("HEADROOM") == "1",
			StallMin: atoi(s.Get("STALL_MIN")), MaxItemTokens: atoi(s.Get("MAX_ITEM_TOKENS")), LoopRepeat: atoi(s.Get("LOOP_REPEAT"))}}
	retry := &session.Retrier{RetryErr: atoi(s.Get("RETRY_ERR")), RetryWait: atoi(s.Get("RETRY_WAIT")), Sleep: sleeper}

	l := &loop.Loop{Repo: repo, D: d, GH: gh, Sess: sess, Retry: retry, Secrets: store, Host: runner, Skills: sk, Out: out, Fall: session.NewFallback(s.Get("FALLBACK_MODELS")),
		Esc: &session.Escalation{Model: s.Get("ESCALATE_MODEL")}, Ambitious: s.Get("AMBITIOUS") == "1", Clock: session.Clock{Sleep: sleeper}}
	l.C = loop.Cfg{Mode: o.Mode, Engine: eng, Model: s.Get("MODEL"), SmallModel: s.Get("SMALL_MODEL"), Base: base, Count: atoi(o.Count), Wait: s.Get("WAIT") == "1",
		ContinueOnBlocked: s.Get("CONTINUE_ON_BLOCKED") == "1", CIRetries: atoi(s.Get("CI_RETRIES")), TimeoutMin: atoi(s.Get("TIMEOUT_MIN")), MaxGrowth: atoi(s.Get("MAX_GROWTH")),
		WatchMin: atoi(s.Get("WATCH_MIN")), AutoReplan: s.Get("AUTO_REPLAN") == "1", Notify: s.Get("NOTIFY") == "1", Learn: s.Get("LEARN") == "1", Discover: s.Get("DISCOVER") == "1",
		UseGraph: s.Get("USE_GRAPH") == "1", GraphContext: s.Get("GRAPH_CONTEXT") == "1", GraphBudget: atoi(s.Get("GRAPH_BUDGET")), MaxCost: s.Get("MAX_COST"),
		EscalateModel: s.Get("ESCALATE_MODEL"), HostVerifyCmd: s.Get("HOST_VERIFY_CMD"), IssueNum: o.IssueNum, ReviewPR: o.ReviewPR, TrustInput: o.TrustInput,
		ResumeBranch: o.ResumeBranch, Resume: o.Resume, Project: filepath.Base(repoDir), SkillsDir: skills.Dir, PlanFile: plan.File, HistoryFile: "logs/history.tsv",
		StopFile: "logs/.stop-request", ArgText: o.ArgText}
	l.PR = &flow.PR{GH: gh, D: d, Run: runner, Dir: repoDir, Info: info, Out: repo.Out, HumanPaths: s.Get("HUMAN_PATHS"), MaxLines: atoi(s.Get("MAX_PR_LINES")), Base: base,
		KeepBranchAndReturn: repo.KeepBranchAndReturn}
	waiter := &ghx.Waiter{C: gh, TimeoutMin: atoi(s.Get("TIMEOUT_MIN")), Env: ghx.Env{Base: base, Info: info, Sleep: sleeper}, Out: func(m string) { fmt.Fprintln(out, m) }}
	ci := &ghx.CILog{C: gh, Env: ghx.Env{Info: info, Sleep: sleeper}}
	l.G = &flow.Gates{D: d, Host: runner, HostDir: repoDir, GH: gh, Repo: repo, Info: info, Out: repo.Out, Base: base, VerifyCmd: s.Get("VERIFY_CMD"), HostCmd: s.Get("HOST_VERIFY_CMD"),
		ReviewMdl: s.Get("REVIEW_MODEL"), CIRetries: atoi(s.Get("CI_RETRIES")), RunAgent: l.RunAgent, EscalateOn: l.EscalateOn, EscalateOff: l.EscalateOff, Skills: sk,
		SetModel: func(m string) func() { prev := l.C.Model; l.SetModel(m); return func() { l.SetModel(prev) } },
		Wait:     func(pr string) (int, string) { c, w := waiter.Wait(pr); l.SetWaitWhy(w); return c, w },
		FailLog: func(pr string) string {
			return ci.Failing(pr, func(m string) { fmt.Fprintf(errw, "  %s\n", m) })
		}}
	repo.ConfigBaseline()
	d.AfterRun = repo.Guard
	l.G.Check = loop.CheckInterrupt
	l.G.Recheck = func(pr string) bool {
		if !l.PR.RiskHold(pr) {
			return false
		}
		removed := false
		for i := 0; i < 3 && !removed; i++ {
			removed = l.GH.RemoveLabel(pr, "automated")
		}
		l.GH.DisableAutoMerge(pr)
		if !removed {
			info("could not remove the 'automated' label from PR #" + pr + " — remove it by hand or GitHub will merge a held PR")
		}
		l.GH.Comment(pr, "agentloop removed the 'automated' label: after a fix session this PR is held — "+l.PR.HoldWhy+". Review it, then add the label to let it merge.")
		l.SetWaitWhy("a fix session changed the PR and now it is held: " + l.PR.HoldWhy)
		return true
	}
	l.G.Disarm = func(pr string) { l.PR.Disarm(pr) }
	l.G.Rearm = func(pr string) bool {
		if l.PR.EnsureAutomergeLabel(pr) {
			return true
		}
		l.SetWaitWhy("after a fix session the PR is " + l.PR.FlagPhrase())
		return false
	}
	l.PR.Blocked = func() bool { return l.G.ItemVerifyFailed || l.G.HostVerifyFailed }
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		for range sigs {
			fmt.Fprintln(out)
			fmt.Fprintln(out, "  interrupted — stopping the agent container...")
			loop.Interrupt()
			dockerx.KillRunContainers(runner, cfg.RunID)
		}
		// the flow in the main goroutine unwinds by itself; the cleanup below keeps the work branch
	}()
	defer func() {
		if caff != nil && caff.Process != nil {
			caff.Process.Kill()
		}
		dockerx.KillRunContainers(runner, cfg.RunID)
		if loop.Interrupted() {
			repo.KeepBranchAndReturn("interrupted", "")
			rc = 130
		}
		l.Finish(rc)
	}()
	return l.Dispatch(o.Mode, loop.ModeArgs{ArgText: o.ArgText, IssueNum: o.IssueNum, ReviewPR: o.ReviewPR, GHAction: o.GHAction, GHChecks: o.GHChecks, WatchLabel: o.WatchIssuesLabel, WatchPass: o.WatchIssuesPass})
}
