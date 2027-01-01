package doctor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/yildirimarda/agentloop/internal/config"
	"github.com/yildirimarda/agentloop/internal/dockerx"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/ghx"
	"github.com/yildirimarda/agentloop/internal/gitx"
	"github.com/yildirimarda/agentloop/internal/plan"
	"github.com/yildirimarda/agentloop/internal/safefs"
	"github.com/yildirimarda/agentloop/internal/secrets"
	"github.com/yildirimarda/agentloop/internal/skills"
)

// Doctor is --doctor: every precondition of a run, checked without changing anything. (The only write: the
// regenerated git guard in the gitignored logs/, so the image check can confirm it wins on PATH.)
type Doctor struct {
	S         *config.Settings
	Run       execx.Runner
	Out       io.Writer
	Dir       string
	Store     *secrets.Store
	Base      string
	Profile   string
	FromStamp bool
	Ledger    string
	Now       func() time.Time

	fail, warn int
	cfg        dockerx.Config
}

func (d *Doctor) ok(f string, a ...any)   { fmt.Fprintf(d.Out, "  ✓ %s\n", fmt.Sprintf(f, a...)) }
func (d *Doctor) info(f string, a ...any) { fmt.Fprintf(d.Out, "  · %s\n", fmt.Sprintf(f, a...)) }
func (d *Doctor) warnf(f string, a ...any) {
	fmt.Fprintf(d.Out, "  ⚠ %s\n", fmt.Sprintf(f, a...))
	d.warn++
}
func (d *Doctor) failf(f string, a ...any) {
	fmt.Fprintf(d.Out, "  ✖ %s\n", fmt.Sprintf(f, a...))
	d.fail++
}
func (d *Doctor) head(s string) { fmt.Fprintf(d.Out, "\n%s\n", s) }

func (d *Doctor) now() time.Time {
	if d.Now != nil {
		return d.Now()
	}
	return time.Now()
}

func (d *Doctor) get(k string) string { return d.S.Get(k) }
func (d *Doctor) num(k string) int    { n, _ := strconv.Atoi(d.S.Get(k)); return n }

func (d *Doctor) has(name string) bool { _, err := exec.LookPath(name); return err == nil }

func (d *Doctor) docker(args ...string) execx.Result {
	return d.Run.Run(execx.Cmd{Name: "docker", Args: args, Timeout: 2 * time.Minute}) // a wedged daemon must not hang the diagnosis
}

func (d *Doctor) git(args ...string) execx.Result {
	return d.Run.Run(execx.Cmd{Name: "git", Args: args, Dir: d.Dir, Timeout: time.Minute, Env: execx.TrustedGitEnv(d.Dir)})
}

// freeGB is `df -Pk PATH | awk 'NR==2 { printf "%d", $4 / 1048576 }'`; ok is false when df says nothing.
func (d *Doctor) freeGB(path string) (int, bool) {
	r := d.Run.Run(execx.Cmd{Name: "df", Args: []string{"-Pk", path}})
	ls := strings.Split(strings.TrimSpace(r.Stdout), "\n")
	if len(ls) < 2 {
		return 0, false
	}
	f := strings.Fields(ls[1])
	if len(f) < 4 {
		return 0, false
	}
	kb, err := strconv.ParseFloat(f[3], 64)
	if err != nil {
		return 0, false
	}
	return int(kb / 1048576), true
}

func (d *Doctor) limitsOn() bool {
	for _, k := range []string{"RPM", "RPD", "TPM", "TPD", "ITPM", "OTPM"} {
		if d.get(k) != "0" {
			return true
		}
	}
	return false
}

// Main runs every check and returns the exit code (1 when something failed).
func (d *Doctor) Main() int {
	eng, model := d.get("ENGINE"), d.get("MODEL")
	fmt.Fprintf(d.Out, "agentloop doctor — %s\n", d.Dir)
	line := "engine: " + eng
	if model != "" {
		line += " · model: " + model
	}
	if v := d.get("SMALL_MODEL"); v != "" {
		line += " · small: " + v
	}
	if v := d.get("FALLBACK_MODELS"); v != "" {
		line += " · fallbacks: " + v
	}
	fmt.Fprintln(d.Out, line)
	if d.limitsOn() {
		fmt.Fprintf(d.Out, "rate limits: RPM=%s RPD=%s TPM=%s TPD=%s ITPM=%s OTPM=%s\n", d.get("RPM"), d.get("RPD"), d.get("TPM"), d.get("TPD"), d.get("ITPM"), d.get("OTPM"))
	}
	dockerOK := d.hostChecks()
	if d.Profile != "" {
		d.profileChecks(dockerOK)
	}
	d.repositoryChecks()
	d.planChecks()
	d.agentConfig()
	d.secretChecks()
	imageOK := d.imageChecks(dockerOK)
	d.githubChecks(imageOK)
	if eng == "opencode" {
		d.modelChecks(imageOK)
	}
	d.settingsChecks()
	fmt.Fprintln(d.Out)
	if d.fail > 0 {
		fmt.Fprintf(d.Out, "doctor: %d problem(s), %d warning(s) — fix the ✖ lines first\n", d.fail, d.warn)
		return 1
	}
	if d.warn > 0 {
		fmt.Fprintf(d.Out, "doctor: ready to run, with %d warning(s)\n", d.warn)
	} else {
		fmt.Fprintln(d.Out, "doctor: ready to run")
	}
	return 0
}

func (d *Doctor) hostChecks() (dockerOK bool) {
	d.head("host")
	if d.has("git") {
		v := strings.Fields(d.git("--version").Stdout)
		ver := ""
		if len(v) >= 3 {
			ver = v[2]
		}
		d.ok("git %s", ver)
		if gitOlderThan(ver, 2, 31) {
			d.warnf("git %s is older than 2.31: the loop cannot make its own git calls ignore a planted .git/config (GIT_CONFIG_COUNT); update git", ver)
		}
	} else {
		d.failf("git not found")
	}
	image := d.get("IMAGE")
	switch {
	case !d.has("docker"):
		d.failf("docker CLI not found (brew install docker colima)")
	case d.docker("info").OK():
		d.ok("docker daemon running")
		dockerOK = true
		// A full Docker VM disk breaks things in confusing ways (apt reports "invalid signature").
		if d.docker("image", "inspect", image).OK() {
			df := d.docker("run", "--rm", image, "df", "-Pk", "/")
			pct := -1
			if ls := strings.Split(strings.TrimSpace(df.Stdout), "\n"); len(ls) >= 2 {
				if f := strings.Fields(ls[1]); len(f) >= 5 {
					if n, err := strconv.Atoi(strings.TrimSuffix(f[4], "%")); err == nil {
						pct = n
					}
				}
			}
			clean := "docker builder prune -f  ·  docker image prune -f  ·  docker system df (shows what is large)"
			switch {
			case pct < 0:
				d.info("docker disk usage could not be read")
			case pct >= 95:
				d.failf("docker disk is %d%% full — builds and apt will fail. Free space: %s", pct, clean)
			case pct >= 85:
				d.warnf("docker disk is %d%% full. Free space before it fills up: %s", pct, clean)
			default:
				d.ok("docker disk %d%% full", pct)
			}
		} else {
			d.info("docker disk usage not checked (image '%s' not built yet)", image)
		}
	default:
		d.failf("docker daemon not running — colima start (or open Docker Desktop)")
	}
	if c := d.get("HOST_VERIFY_CMD"); c != "" {
		d.info("host verify: %s (runs on this machine, outside Docker, after VERIFY_CMD)", c)
	}
	if d.has("security") {
		d.ok("secrets: macOS keychain (environment variables as fallback)")
	} else {
		d.info("secrets: environment variables (no macOS keychain on this host)")
	}
	return dockerOK
}

func (d *Doctor) profileChecks(dockerOK bool) {
	d.head("profile " + d.Profile)
	if d.FromStamp {
		d.info("active because install.sh --profile %s recorded it in .agentloop (PROFILE= in .agentloop.local turns it off)", d.Profile)
	}
	need := strings.Fields(d.get("NEED_CMDS"))
	for _, c := range need {
		if d.has(c) {
			d.ok("%s found", c)
		} else {
			d.failf("'%s' not found on this host (needed by profile %s) — install it first", c, d.Profile)
		}
	}
	if gb := d.num("NEED_DISK_GB"); gb > 0 {
		free, ok := d.freeGB(d.Dir)
		switch {
		case !ok:
			d.info("free disk space could not be read")
		case free < gb:
			d.failf("only %d GB free, profile %s needs %d GB", free, d.Profile, gb)
		default:
			d.ok("%d GB free (profile needs %d GB)", free, gb)
		}
	}
	st := filepath.Join("logs", "selftest-"+d.Profile+".txt")
	if b, err := os.ReadFile(filepath.Join(d.Dir, st)); err == nil {
		res := ""
		first := strings.SplitN(string(b), "\n", 2)[0]
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "result:") {
				res = l
			}
		}
		if res == "result: PASS" {
			if i := strings.Index(first, "— "); i >= 0 {
				first = first[i+len("— "):]
			}
			d.ok("selftest: verified (%s)", first)
		} else {
			d.warnf("selftest: last run failed — see logs/selftest-%s.txt, then ./run.sh --selftest %s", d.Profile, d.Profile)
		}
	} else {
		d.warnf("profile %s was never verified on this machine — run ./run.sh --selftest %s", d.Profile, d.Profile)
	}
	hasTart := false
	for _, c := range need {
		if c == "tart" {
			hasTart = true
		}
	}
	if hasTart && d.has("tart") {
		d.tartChecks()
	}
	if plat := d.get("PLATFORM"); plat != "" && dockerOK {
		arch := strings.TrimSpace(d.docker("info", "--format", "{{.Architecture}}").Stdout)
		want := strings.Split(plat, "/")[len(strings.Split(plat, "/"))-1]
		if parts := strings.Split(plat, "/"); len(parts) > 1 {
			want = parts[1]
		}
		switch {
		case (arch == "x86_64" && want == "amd64") || (arch == "aarch64" && want == "arm64") || (arch == "arm64" && want == "arm64"):
			d.ok("docker engine matches %s", plat)
		case arch == "":
			d.info("docker engine architecture unknown — %s not checked", plat)
		default:
			d.info("docker engine is %s, %s runs under emulation (Rosetta/QEMU) — slower, the first build especially", arch, plat)
		}
	}
	fmt.Fprintln(d.Out)
}

func (d *Doctor) tartChecks() {
	v := strings.SplitN(strings.TrimSpace(d.Run.Run(execx.Cmd{Name: "tart", Args: []string{"--version"}}).Stdout), "\n", 2)[0]
	d.ok("tart %s", v)
	extra := ""
	if c := d.get("TART_CPUS"); c != "" {
		extra += ", " + c + " cpus"
	}
	if m := d.get("TART_MEMORY"); m != "" {
		extra += ", " + m + " MB"
	}
	d.info("tart image: %s%s", d.get("TART_IMAGE"), extra)
	vms := d.Run.Run(execx.Cmd{Name: "tart", Args: []string{"list", "--source", "local", "-q"}}).Stdout
	home := os.Getenv("TART_HOME")
	if home == "" {
		home = os.Getenv("HOME") + "/.tart"
	}
	if st, err := os.Stat(home); err != nil || !st.IsDir() {
		home = os.Getenv("HOME")
	}
	free, haveFree := d.freeGB(home)
	base := false
	for _, l := range strings.Split(vms, "\n") {
		if l == "agentloop-base" {
			base = true
		}
	}
	if base {
		d.ok("tart base image 'agentloop-base' is downloaded")
		if haveFree && free < 20 {
			d.warnf("only %d GB free for Tart VMs (each run clones the base; keep 20 GB or more)", free)
		}
	} else {
		d.tartMissingBase(haveFree, free)
	}
	list := d.Run.Run(execx.Cmd{Name: "tart", Args: []string{"list", "--format", "json"}}).Stdout
	running := len(regexp.MustCompile(`"Running" *: *true`).FindAllString(list, -1))
	if running >= 2 {
		d.warnf("%d macOS VMs are running (Apple's limit is 2): a Tart run cannot start until one stops", running)
	}
}

func (d *Doctor) tartMissingBase(haveFree bool, free int) {
	d.info("tart base image not downloaded yet: the first --selftest or tart-verify run clones %s (large: about 83 GB on disk)", d.get("TART_IMAGE"))
	switch {
	case haveFree && free < 100:
		d.failf("only %d GB free for the Tart base image (needs about 100 GB; ~/.tart is on the same disk as your home)", free)
	case haveFree:
		d.ok("%d GB free for the Tart base image", free)
	}
}

func (d *Doctor) repositoryChecks() {
	d.head("repository")
	if d.git("rev-parse", "--git-dir").OK() {
		origin := strings.TrimSpace(d.git("remote", "get-url", "origin").Stdout)
		switch {
		case strings.Contains(origin, "github.com"):
			d.ok("origin: %s", origin)
		case origin == "":
			d.failf("no 'origin' remote — the loop pushes branches and opens PRs on GitHub")
		default:
			d.warnf("origin is not on github.com (%s) — PRs, CI polling and automerge assume GitHub", origin)
		}
		br := strings.TrimSpace(d.git("rev-parse", "--abbrev-ref", "HEAD").Stdout)
		d.ok("default branch: %s", d.Base)
		if br == d.Base {
			d.ok("on %s", d.Base)
		} else {
			d.warnf("on '%s' — plan runs start from %s", br, d.Base)
		}
		if strings.TrimSpace(d.git("status", "--porcelain").Stdout) == "" {
			d.ok("working tree clean")
		} else {
			d.warnf("working tree not clean — runs refuse to start (see: git status)")
		}
	} else {
		d.failf("not a git repository")
	}
	if b, err := os.ReadFile(filepath.Join(d.Dir, ".agentloop")); err == nil {
		ver := ""
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "version=") {
				ver = strings.SplitN(l, "=", 2)[1]
				break
			}
		}
		d.ok("agentloop %s installed", ver)
	} else {
		d.warnf("no .agentloop stamp — later updates need: install.sh . --force --update")
	}
	gi, _ := os.ReadFile(filepath.Join(d.Dir, ".gitignore"))
	for _, g := range []string{"logs/", "graphify-out/", ".agentloop.local"} {
		found := false
		for _, l := range strings.Split(string(gi), "\n") {
			if ignoresPath(strings.TrimSpace(l), g) {
				found = true
			}
		}
		probe := strings.TrimSuffix(g, "/")
		if strings.HasSuffix(g, "/") {
			probe += "/x"
		}
		if !found && d.git("check-ignore", "-q", probe).OK() { // git knows forms the line match does not (*.local, /logs/**)
			found = true
		}
		if !found {
			d.warnf(".gitignore lacks '%s' — loop files would dirty the tree", g)
		}
	}
}

func (d *Doctor) planChecks() {
	d.head("plan")
	p, err := plan.Load(filepath.Join(d.Dir, plan.File))
	if err != nil {
		d.failf("no PLAN.md — ./run.sh --init \"<what you are building>\"")
		return
	}
	d.ok("PLAN.md: %d done, %d remaining", p.DoneCount(), p.Remaining())
	if p.DoneCount()+p.Remaining() == 0 {
		d.failf("PLAN.md has no '- [ ]' items the loop can parse — ./run.sh --replan converts other formats")
	}
	for _, l := range p.Lint() {
		d.warnf("PLAN.md %s", l)
	}
	if !strings.Contains("\n"+strings.Join(p.Lines, "\n"), "\n## Discovered") {
		d.warnf("PLAN.md has no '## Discovered' section for discovered work")
	}
}

func (d *Doctor) agentConfig() {
	d.head("agent configuration")
	eng := d.get("ENGINE")
	agents, err := os.ReadFile(filepath.Join(d.Dir, "AGENTS.md"))
	switch {
	case err != nil:
		d.failf("no AGENTS.md — the workflow contract is missing (install.sh . --update)")
	case strings.Contains(string(agents), "Spark jobs live in `src/jobs/`"):
		d.warnf("AGENTS.md 'Project reference' still holds the template's example commands — put this project's real test/lint commands there")
	default:
		d.ok("AGENTS.md with a project reference")
	}
	if eng == "claude" {
		cm, _ := os.ReadFile(filepath.Join(d.Dir, "CLAUDE.md"))
		if strings.HasPrefix(string(cm), "@AGENTS.md") || strings.Contains("\n"+string(cm), "\n@AGENTS.md") {
			d.ok("CLAUDE.md imports AGENTS.md")
		} else {
			d.failf("CLAUDE.md does not import AGENTS.md — Claude Code would not see the contract")
		}
	}
	if oc, err := os.ReadFile(filepath.Join(d.Dir, "opencode.json")); err == nil {
		valid := json.Valid(stripJSONC(oc)) // opencode reads JSONC: comments and trailing commas are fine
		switch {
		case !valid:
			d.failf("opencode.json is not valid JSON")
		case strings.Contains(string(oc), "CHANGE_ME"):
			if eng == "opencode" && d.get("MODEL") == "" {
				d.failf("opencode.json still has CHANGE_ME models — pick one, or MODEL=... in .agentloop.local")
			} else {
				d.warnf("opencode.json still has CHANGE_ME models")
			}
		default:
			d.ok("opencode.json valid")
		}
	} else if eng == "opencode" {
		d.failf("no opencode.json (install.sh . --update)")
	}
	files := skills.List(filepath.Join(d.Dir, skills.Dir))
	bad := 0
	for _, f := range files {
		if p := skills.Problems(f); len(p) > 0 {
			bad++
			d.warnf("skill %s: %s", filepath.Base(filepath.Dir(f)), p[0])
		}
	}
	switch {
	case len(files) == 0:
		d.warnf("no skills in %s/ — install.sh . --update installs agentloop's", skills.Dir)
	case bad == 0:
		d.ok("%d skills, all valid (./run.sh --skills lists them)", len(files))
	}
}

func (d *Doctor) secretChecks() {
	d.head("secrets")
	need := "openrouter"
	switch d.get("ENGINE") {
	case "claude":
		need = "anthropic"
	case "codex":
		need = "codex"
	default:
		if regexp.MustCompile(`^nvidia[^/]*/`).MatchString(d.effectiveModel()) {
			need = "nvidia"
		}
	}
	for _, s := range []string{"gh-agent", need} {
		if d.Store.Optional(s) != "" {
			d.ok("secret '%s'", s)
		} else {
			d.failf("secret '%s' missing — security add-generic-password -s %s -a \"$USER\" -w '<secret>' (or export %s)", s, s, secrets.EnvName(s))
		}
	}
	if d.Store.Optional("gh-admin") != "" {
		d.ok("secret 'gh-admin' (for --github-setup)")
	} else {
		d.info("no 'gh-admin' secret — only ./run.sh --github-setup needs it")
	}
	if d.get("NOTIFY") == "1" {
		if d.Store.Optional("agentloop-notify") != "" {
			d.ok("notification webhook set")
		} else {
			d.info("notifications on, no 'agentloop-notify' webhook — macOS banner only")
		}
	}
}

// docker2 runs in the container with the configuration as it stands at this point of the checks: like in the
// bash code, the keys are only loaded where a check needs them (the GitHub token for the GitHub checks,
// the OpenRouter and NVIDIA keys for the model lists), and the git guard once it was written.
func (d *Doctor) docker2() *dockerx.Docker {
	if d.cfg.Image == "" {
		d.cfg = dockerx.Config{Image: d.get("IMAGE"), Platform: d.get("PLATFORM"), Memory: d.get("DOCKER_MEMORY"), CPUs: d.get("DOCKER_CPUS"), RepoDir: d.Dir,
			RunID: fmt.Sprintf("%d-%d", os.Getpid(), d.now().Unix())}
		d.cfg.GradleMount, d.cfg.SwiftPMMount, _ = dockerx.CacheMounts(d.Dir, d.get("CACHE_VOLUMES"))
	}
	return &dockerx.Docker{Run: d.Run, Cfg: d.cfg}
}

func (d *Doctor) imageChecks(dockerOK bool) (imageOK bool) {
	d.head("agent image")
	image := d.get("IMAGE")
	switch {
	case !dockerOK:
		d.info("skipped (docker not running)")
		return false
	case !d.docker("image", "inspect", image).OK():
		d.failf("image '%s' not found — ./run.sh --build", image)
		return false
	}
	ih := dockerx.ImageDockerfileHash(d.Run, image)
	cur, _ := dockerx.DockerfileHash(d.Run, d.Dir)
	_, dfErr := os.Stat(filepath.Join(d.Dir, "Dockerfile.agent"))
	switch {
	case ih == "":
		d.info("image '%s' present, unstamped — build it with ./run.sh --build to enable staleness checks", image)
	case dfErr == nil && ih != cur:
		d.warnf("image '%s' was built from an older Dockerfile.agent — ./run.sh --build", image)
	default:
		d.ok("image '%s' built from the current Dockerfile.agent", image)
	}
	_ = os.MkdirAll(filepath.Join(d.Dir, "logs"), 0o755)
	d.docker2()
	if d.get("GIT_GUARD") == "1" {
		d.cfg.GuardMount, _ = gitx.WriteGuard(d.Dir, d.Base)
	}
	dk := d.docker2()
	tools := dk.InContainer("bash", "-c", `for t in git gh opencode claude codex graphify uv jq curl; do
                if command -v "$t" >/dev/null 2>&1; then echo "have $t"; else echo "miss $t"; fi
              done; echo "git-path $(command -v git)"`).Stdout
	if strings.TrimSpace(tools) == "" {
		d.failf("could not run a command in '%s'", image)
		return true
	}
	var miss []string
	gitPath := ""
	engMissing := false
	for _, l := range strings.Split(tools, "\n") {
		switch {
		case strings.HasPrefix(l, "miss "):
			miss = append(miss, l[5:])
			if l[5:] == d.get("ENGINE") {
				engMissing = true
			}
		case strings.HasPrefix(l, "git-path "):
			gitPath = l[9:]
		}
	}
	if len(miss) == 0 {
		d.ok("tools: git gh opencode claude codex graphify uv jq curl")
	} else {
		d.warnf("not in the image: %s — ./run.sh --build", strings.Join(miss, " "))
	}
	if engMissing {
		d.failf("the '%s' CLI is not in the image — ./run.sh --build", d.get("ENGINE"))
	}
	if d.get("GIT_GUARD") == "1" {
		if gitPath == "/usr/local/sbin/git" {
			d.ok("git guard is the first git on PATH")
		} else {
			d.warnf("git guard is not the first git on PATH — keep /usr/local/sbin ahead of /usr/bin if Dockerfile.agent sets PATH")
		}
	}
	return true
}

func (d *Doctor) githubChecks(imageOK bool) {
	d.head("github (gh-agent token, from inside the container)")
	if !imageOK || d.Store.Optional("gh-agent") == "" {
		d.info("skipped (needs docker, the image and the gh-agent secret)")
		return
	}
	d.docker2()
	d.cfg.GHToken = d.Store.Optional("gh-agent")
	gh := &ghx.Client{D: d.docker2()}
	repo := strings.TrimRight(gh.D.GH("repo", "view", "--json", "nameWithOwner,viewerPermission", "-q", `.nameWithOwner + " " + .viewerPermission`).Stdout, "\n")
	if repo == "" {
		d.failf("the gh-agent token cannot see this repo — expired, or the repo is missing from its list (github.com/settings/personal-access-tokens)")
		return
	}
	i := strings.LastIndex(repo, " ")
	if i < 0 {
		d.failf("the gh-agent token cannot see this repo — unexpected answer from gh: %q", repo)
		return
	}
	name, perm := repo[:i], repo[i+1:]
	switch perm {
	case "ADMIN", "MAINTAIN", "WRITE":
		d.ok("%s: %s access", name, perm)
	default:
		d.failf("%s: only %s access — the token needs Contents and Pull requests: Read and write", name, perm)
	}
	labels := gh.D.GH("label", "list", "--limit", "200", "--json", "name", "-q", ".[].name").Stdout
	have := map[string]bool{}
	for _, l := range strings.Split(labels, "\n") {
		have[l] = true
	}
	missing := ""
	for _, l := range []string{"automated", "blocked", "plan"} {
		if !have[l] {
			missing += " " + l
		}
	}
	if missing == "" {
		d.ok("labels: automated, blocked, plan")
	} else {
		d.warnf("missing labels:%s — ./run.sh --github-setup", missing)
	}
	if gh.D.GH("api", "repos/{owner}/{repo}/actions/runs?per_page=1", "--jq", ".total_count").OK() {
		d.ok("Actions readable (CI verdicts and failure logs)")
	} else {
		d.warnf("Actions not readable — give the token 'Actions: Read-only', or CI verdicts and auto-fix fail")
	}
	set := strings.TrimRight(gh.D.GH("api", "repos/{owner}/{repo}", "--jq", `[.allow_auto_merge, .delete_branch_on_merge] | map(tostring) | join(" ")`).Stdout, "\n")
	switch set {
	case "true true":
		d.ok("auto-merge and delete-branch-on-merge enabled")
	case "":
		d.info("repository settings not readable with this token")
	default:
		d.warnf("auto-merge / delete-branch-on-merge: %s — automerge falls back to watching CI (./run.sh --github-setup)", set)
	}
	if nb := strings.TrimRight(gh.D.GH("pr", "list", "--label", "blocked", "--json", "number", "-q", "length").Stdout, "\n"); nb != "" && nb != "0" {
		d.warnf("%s open PR(s) labelled 'blocked' are waiting for you", nb)
	}
}

const openrouterCheck = `#!/usr/bin/env bash
# written by ./run.sh --doctor
models="$(curl -fsS -m 20 https://openrouter.ai/api/v1/models 2>/dev/null)" || { echo "error models"; exit 0; }
for id in "$@"; do
  printf '%s' "$models" | jq -r --arg id "$id" '
    [.data[] | select(.id == $id)] as $m
    | if ($m | length) == 0 then "model \($id) missing"
      else $m[0] | "model \($id) \((((.supported_parameters // []) | index("tools")) != null)) \(((.pricing.prompt // "1") | tostring) == "0")"
      end' 2>/dev/null || echo "error models"
done
if [[ -n "${OPENROUTER_API_KEY:-}" ]]; then
  curl -fsS -m 20 -H "Authorization: Bearer $OPENROUTER_API_KEY" https://openrouter.ai/api/v1/key 2>/dev/null \
    | jq -r '"key \(.data.free_model_daily_requests.limit // "?") \(.data.free_model_daily_requests.remaining // "?")"' 2>/dev/null \
    || echo "error key"
fi
`

const nimCheck = `#!/usr/bin/env bash
# written by ./run.sh --doctor
list="$(curl -fsS -m 20 -H "Authorization: Bearer ${NVIDIA_API_KEY:-}" https://integrate.api.nvidia.com/v1/models 2>/dev/null | jq -r '.data[].id' 2>/dev/null)" || list=""
[[ -n "$list" ]] || { echo "error nim"; exit 0; }
for id in "$@"; do
  if grep -qxF "$id" <<< "$list"; then echo "nim $id ok"; else echo "nim $id missing"; fi
done
`

var optionModelRe = regexp.MustCompile(`(?m)^[[:space:]]*"model"[[:space:]]*:[[:space:]]*"([^"]*)"`)

func (d *Doctor) modelChecks(imageOK bool) {
	d.head("models")
	m := d.effectiveModel()
	var ids, nimIDs []string
	seen := map[string]bool{}
	for _, mm := range strings.Split(m+","+d.get("FALLBACK_MODELS")+","+d.get("ESCALATE_MODEL")+","+d.get("REVIEW_MODEL"), ",") {
		mm = strings.ReplaceAll(mm, " ", "")
		if mm == "" || seen[mm] {
			continue
		}
		seen[mm] = true
		switch {
		case strings.HasPrefix(mm, "openrouter/") && strings.Contains(mm, "CHANGE_ME"):
		case strings.HasPrefix(mm, "openrouter/"):
			ids = append(ids, strings.TrimPrefix(mm, "openrouter/"))
		case strings.HasPrefix(mm, "nvidia-nim/"):
			nimIDs = append(nimIDs, strings.TrimPrefix(mm, "nvidia-nim/"))
		default:
			d.info("%s — not an OpenRouter or NVIDIA NIM model, not checked", mm)
		}
	}
	_ = os.MkdirAll(filepath.Join(d.Dir, "logs"), 0o755)
	if !imageOK {
		d.info("skipped (needs docker and the image)")
	} else if len(ids) > 0 {
		d.openrouterModels(ids)
	}
	if len(nimIDs) > 0 {
		d.nimModels(nimIDs, imageOK)
	}
}

func (d *Doctor) openrouterModels(ids []string) {
	d.docker2()
	d.cfg.OpenRouterKey = d.Store.Optional("openrouter")
	saved := d.cfg // the probe container gets the one key it needs, not the GitHub or NVIDIA ones
	d.cfg.GHToken, d.cfg.NvidiaKey, d.cfg.AnthropicKey, d.cfg.CodexKey = "", "", "", ""
	defer func() { d.cfg = saved }()
	script := filepath.Join(d.Dir, "logs/.doctor-openrouter.sh")
	_ = safefs.WriteFile(script, []byte(openrouterCheck), 0o644)
	defer os.Remove(script)
	out := d.docker2().InContainer(append([]string{"bash", "logs/.doctor-openrouter.sh"}, ids...)...).Stdout
	if strings.TrimSpace(out) == "" {
		d.warnf("no answer from openrouter.ai (offline?)")
	}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		for len(f) < 4 {
			f = append(f, "")
		}
		switch f[0] {
		case "model":
			switch {
			case f[2] == "missing":
				d.failf("%s is not on OpenRouter (renamed, or its free variant is gone) — openrouter.ai/models?supported_parameters=tools", f[1])
			case f[2] != "true":
				d.failf("%s cannot call tools — useless for agent work", f[1])
			default:
				free := ""
				if f[3] == "true" {
					free = ", free"
				}
				d.ok("%s: available, tool calling%s", f[1], free)
			}
		case "key":
			a, e1 := strconv.Atoi(f[1])
			b, e2 := strconv.Atoi(f[2])
			if e1 == nil && e2 == nil {
				d.info("free-model requests today: %d of %d left", b, a)
				if a <= 50 {
					d.warnf("free-model limit is %d/day — $10 of OpenRouter credit raises it to 1000/day", a)
				}
				if b < 60 {
					d.warnf("only %d free requests left today — an item takes roughly 20-60", b)
				}
			}
		case "error":
			d.warnf("could not query openrouter.ai (%s)", f[1])
		}
	}
}

// nimModels checks that each NVIDIA NIM model id is in the endpoint's model list. Only the key is sent
// (as the bearer token). No key, no image or no network is an info line.
func (d *Doctor) nimModels(ids []string, imageOK bool) {
	key := d.Store.Optional("nvidia")
	switch {
	case !imageOK:
		d.info("nvidia-nim models: skipped (needs docker and the image)")
		return
	case key == "":
		d.info("nvidia-nim models not checked: no key (keychain entry 'nvidia' or NVIDIA_API_KEY)")
		return
	}
	d.docker2()
	if d.cfg.NvidiaKey == "" {
		d.cfg.NvidiaKey = key
	}
	saved := d.cfg
	d.cfg.GHToken, d.cfg.OpenRouterKey, d.cfg.AnthropicKey, d.cfg.CodexKey = "", "", "", ""
	defer func() { d.cfg = saved }()
	script := filepath.Join(d.Dir, "logs/.doctor-nim.sh")
	_ = safefs.WriteFile(script, []byte(nimCheck), 0o644)
	defer os.Remove(script)
	out := strings.TrimSpace(d.docker2().InContainer(append([]string{"bash", "logs/.doctor-nim.sh"}, ids...)...).Stdout)
	if out == "" || out == "error nim" {
		d.info("nvidia-nim models not checked: no usable answer from integrate.api.nvidia.com (offline, or the key is wrong)")
		return
	}
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 3 || f[0] != "nim" {
			continue
		}
		if f[2] == "ok" {
			d.ok("%s: listed on NVIDIA NIM", f[1])
		} else {
			d.failf("%s is not in NVIDIA NIM's model list — check the id (integrate.api.nvidia.com/v1/models)", f[1])
		}
	}
}

func (d *Doctor) settingsChecks() {
	d.head("settings")
	if d.limitsOn() {
		d.ok("rate limits: RPM=%s RPD=%s TPM=%s TPD=%s ITPM=%s OTPM=%s (0 = unlimited)", d.get("RPM"), d.get("RPD"), d.get("TPM"), d.get("TPD"), d.get("ITPM"), d.get("OTPM"))
		use := ""
		if b, err := os.ReadFile(filepath.Join(d.Dir, d.Ledger)); err == nil && len(b) > 0 {
			now := d.now().Unix()
			var dReq, dTok, mReq, mTok int64
			for _, l := range strings.Split(string(b), "\n") {
				f := strings.Fields(l)
				if len(f) < 1 {
					continue
				}
				t, _ := strconv.ParseInt(f[0], 10, 64)
				var in, out int64
				if len(f) > 1 {
					in, _ = strconv.ParseInt(f[1], 10, 64)
				}
				if len(f) > 2 {
					out, _ = strconv.ParseInt(f[2], 10, 64)
				}
				if t > now-86400 {
					dReq++
					dTok += in + out
				}
				if t > now-60 {
					mReq++
					mTok += in + out
				}
			}
			use = fmt.Sprintf("%d req / %d tokens in the last minute, %d req / %d tokens in the last day", mReq, mTok, dReq, dTok)
		}
		if use == "" {
			use = "nothing yet"
		}
		d.info("usage recorded: %s", use)
	} else {
		d.info("rate limits: none (free endpoint quotas? --rpm / --rpd / --tpm / --tpd / --itpm / --otpm)")
	}
	if n := d.num("RETRY_ERR"); n > 0 {
		d.ok("provider errors (429/5xx/timeout): up to %d retries per task, first wait %ss (doubling)", n, d.get("RETRY_WAIT"))
	} else {
		d.info("provider-error retries: off (RETRY_ERR=0)")
	}
	if _, err := os.Stat(filepath.Join(d.Dir, "uv.lock")); err == nil {
		rel, _ := os.ReadFile(filepath.Join(d.Dir, ".github/workflows/release.yml"))
		cfg, _ := os.ReadFile(filepath.Join(d.Dir, "release-please-config.json"))
		if len(rel) > 0 && strings.Contains(string(rel), "release-please") && !strings.Contains(string(rel), "uv.lock") && !strings.Contains(string(cfg), "uv.lock") {
			d.warnf("uv.lock: release-please bumps the version in pyproject.toml but not in uv.lock, so each release leaves it stale (the next 'uv run' rewrites it; the loop restores such drift). Fix at the source: docs/SETUP.md, 'uv.lock and release-please'")
		}
	}
	if m := d.get("SMALL_MODEL"); m != "" {
		if d.get("ENGINE") == "codex" {
			d.warnf("SMALL_MODEL is ignored by the codex engine")
		} else {
			d.ok("small model: %s", m)
		}
	}
}

// ignoresPath reports whether a .gitignore line covers the directory or file g ("logs/").
func ignoresPath(line, g string) bool {
	line = strings.TrimPrefix(strings.TrimPrefix(line, "**/"), "/")
	base := strings.TrimSuffix(g, "/")
	for _, ok := range []string{g, base, base + "/*", base + "/**"} {
		if line == ok {
			return true
		}
	}
	return false
}

// stripJSONC removes a BOM, // and /* */ comments and trailing commas so encoding/json can check the rest.
func stripJSONC(b []byte) []byte {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	var out []byte
	inStr := false
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case inStr:
			out = append(out, c)
			if c == '\\' && i+1 < len(b) {
				i++
				out = append(out, b[i])
			} else if c == '"' {
				inStr = false
			}
		case c == '"':
			inStr = true
			out = append(out, c)
		case c == '/' && i+1 < len(b) && b[i+1] == '/':
			for i < len(b) && b[i] != '\n' {
				i++
			}
			out = append(out, '\n')
		case c == '/' && i+1 < len(b) && b[i+1] == '*':
			i += 2
			for i+1 < len(b) && !(b[i] == '*' && b[i+1] == '/') {
				i++
			}
			if i+1 >= len(b) { // unterminated: leave it in, so the JSON check fails
				out = append(out, '/', '*')
				continue
			}
			i++
			out = append(out, ' ')
		default:
			out = append(out, c)
		}
	}
	// trailing commas: a comma followed (after blanks) by } or ]
	var res []byte
	inStr = false
	for i := 0; i < len(out); i++ {
		c := out[i]
		if inStr {
			res = append(res, c)
			if c == '\\' && i+1 < len(out) {
				i++
				res = append(res, out[i])
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
		} else if c == ',' {
			j := i + 1
			for j < len(out) && (out[j] == ' ' || out[j] == '\t' || out[j] == '\n' || out[j] == '\r') {
				j++
			}
			if j < len(out) && (out[j] == '}' || out[j] == ']') {
				continue
			}
		}
		res = append(res, c)
	}
	return res
}

// gitOlderThan reports whether a version like "2.39.5" or "2.39.5 (Apple Git-154)" is below major.minor.
func gitOlderThan(ver string, major, minor int) bool {
	parts := strings.SplitN(ver, ".", 3)
	if len(parts) < 2 {
		return false
	}
	a, err1 := strconv.Atoi(parts[0])
	b, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return false
	}
	return a < major || (a == major && b < minor)
}

// effectiveModel is the model the session will use: MODEL, else the top-level "model" of opencode.json
// (read as JSONC; a "model" key nested under another section is not it).
func (d *Doctor) effectiveModel() string {
	if m := d.get("MODEL"); m != "" {
		return m
	}
	b, err := os.ReadFile(filepath.Join(d.Dir, "opencode.json"))
	if err != nil {
		return ""
	}
	var top map[string]any
	if json.Unmarshal(stripJSONC(b), &top) == nil {
		if m, ok := top["model"].(string); ok {
			return m
		}
		return ""
	}
	if x := optionModelRe.FindSubmatch(b); x != nil { // not parseable: the old line match
		return string(x[1])
	}
	return ""
}
