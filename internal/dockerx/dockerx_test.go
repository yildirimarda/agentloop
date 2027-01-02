package dockerx

import (
	"crypto/md5"
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/oracle"
)

func full() Config {
	return Config{Image: "agent", Platform: "linux/arm64", Memory: "8g", CPUs: "2", RepoDir: "/p/proj", RunID: "123-456", Name: "agentloop-123-456-1",
		GradleMount: "agent-gradle-x:/home/agent/.gradle", SwiftPMMount: "agent-swiftpm-x:/home/agent/.swiftpm", SkillsMount: "/p/skills:/skills:ro",
		GuardMount: "/p/guard:/usr/local/sbin/git:ro", OpenRouterKey: "or", AnthropicKey: "an", CodexKey: "cx", NvidiaKey: "nv", GHToken: "gh",
		OCConfig: `{"a":1}`, ClaudeSmall: "haiku-x"}
}

func TestRunArgsMinimalAndFull(t *testing.T) {
	min := Config{Image: "agent", RepoDir: "/p", RunID: "1-2"}.RunArgs("git", "status")
	if strings.Contains(strings.Join(min, " "), "--platform") || strings.Contains(strings.Join(min, " "), "--name") || min[len(min)-3] != "agent" {
		t.Fatalf("%v", min)
	}
	if got := full().RunArgs("gh", "pr", "list"); got[len(got)-4] != "agent" || got[0] != "run" {
		t.Fatalf("%v", got)
	}
}

// The argument list must be the one in_container builds, for every optional part on and off.
func TestRunArgsAgainstBash(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		oracle.Skip(t, "no bash")
	}
	b, err := os.ReadFile("../../tests/oracle/run-legacy.sh")
	if err != nil {
		oracle.Skip(t, "tests/oracle/run-legacy.sh not found")
	}
	fn := regexp.MustCompile(`(?ms)^in_container\(\) \{.*?^\}`).FindString(string(b))
	if fn == "" {
		t.Fatal("in_container not found")
	}
	dir := t.TempDir()
	os.WriteFile(dir+"/docker", []byte("#!/bin/sh\nfor a in \"$@\"; do printf '%s\\n' \"$a\"; done\n"), 0o755)
	min := Config{Image: "agent", RepoDir: "/p/proj", RunID: "1-2"}
	for name, c := range map[string]Config{"minimal": min, "full": full(), "name-only": {Image: "img", RepoDir: "/r", RunID: "9", Name: "n"}} {
		script := fn + "\nin_container git status 'a b'"
		cmd := exec.Command("bash", "-c", script)
		cmd.Env = []string{"PATH=" + dir + ":" + os.Getenv("PATH"), "PLATFORM=" + c.Platform, "DOCKER_MEMORY=" + c.Memory, "DOCKER_CPUS=" + c.CPUs,
			"REPO_DIR=" + c.RepoDir, "RUN_ID=" + c.RunID, "CONTAINER_NAME=" + c.Name, "GRADLE_MOUNT=" + c.GradleMount, "SWIFTPM_MOUNT=" + c.SwiftPMMount,
			"SKILLS_MOUNT=" + c.SkillsMount, "GUARD_MOUNT=" + c.GuardMount, "OPENROUTER_KEY=" + c.OpenRouterKey, "ANTHROPIC_KEY=" + c.AnthropicKey,
			"CODEX_KEY=" + c.CodexKey, "NVIDIA_KEY=" + c.NvidiaKey, "GH_RUN_TOKEN=" + c.GHToken, "OC_CONFIG=" + c.OCConfig, "CLAUDE_SMALL=" + c.ClaudeSmall, "IMAGE=" + c.Image}
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		want := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
		for i := 1; i < len(want); i++ { // the bash loop put the values on the command line, the Go loop takes them from the environment
			if want[i-1] == "-e" {
				for _, k := range []string{"OPENROUTER_API_KEY", "ANTHROPIC_API_KEY", "CODEX_API_KEY", "NVIDIA_API_KEY", "GH_TOKEN"} {
					if strings.HasPrefix(want[i], k+"=") {
						want[i] = k
					}
				}
			}
		}
		for i, w := range want { // the bash loop shared these three volumes between all projects; Go names them per project
			for _, v := range []string{"agent-venv", "agent-cache", "agent-claude-home"} {
				if strings.HasPrefix(w, v+":") {
					want[i] = volumeName(v, c.RepoDir) + strings.TrimPrefix(w, v)
				}
			}
		}
		if got := c.RunArgs("git", "status", "a b"); !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n go: %q\nbash: %q", name, got, want)
		}
	}
}

func TestWrappersAndVerifiedPull(t *testing.T) {
	f := &execx.Fake{}
	d := &Docker{Run: f, Cfg: Config{Image: "agent", RepoDir: "/p", RunID: "1"}, Sleep: func(time.Duration) {}}
	d.GH("pr", "view", "3")
	d.PullQuiet()
	lines := f.Lines()
	if len(lines) != 2 || !strings.HasSuffix(lines[0], " agent gh pr view 3") || !strings.HasSuffix(lines[1], " agent git pull --ff-only --quiet") {
		t.Fatalf("%q", lines)
	}
	n := 0
	var slept []time.Duration
	f2 := &execx.Fake{Handler: func(execx.Cmd) execx.Result {
		n++
		if n < 3 {
			return execx.Result{Code: 1}
		}
		return execx.Result{}
	}}
	d2 := &Docker{Run: f2, Cfg: d.Cfg, Sleep: func(x time.Duration) { slept = append(slept, x) }}
	if !d2.PullVerified() || n != 3 || len(slept) != 2 || slept[0] != 5*time.Second {
		t.Fatalf("n=%d slept=%v", n, slept)
	}
	f3 := &execx.Fake{Handler: func(execx.Cmd) execx.Result { return execx.Result{Code: 1} }}
	if (&Docker{Run: f3, Cfg: d.Cfg, Sleep: func(time.Duration) {}}).PullVerified() || len(f3.Calls) != 3 {
		t.Fatal("three failed pulls must report false")
	}
}

func TestCksumAndSlugAgainstTheShell(t *testing.T) {
	if _, err := exec.LookPath("cksum"); err != nil {
		t.Skip("no cksum")
	}
	for _, p := range []string{"/Users/x/Projects/My App", "/tmp/a", "/home/ünï/Çode/Proj_1.2", ""} {
		out, _ := exec.Command("sh", "-c", `printf '%s' "$1" | cksum | cut -d' ' -f1`, "x", p).Output()
		if want := strings.TrimSpace(string(out)); want != strconv.FormatUint(uint64(Cksum([]byte(p))), 10) {
			t.Errorf("cksum(%q): go %d shell %s", p, Cksum([]byte(p)), want)
		}
		script := `printf '%s-%s' "$(basename "$1" | tr '[:upper:]' '[:lower:]' | tr -c 'a-z0-9_.\n-' '-')" "$(printf '%s' "$1" | cksum | cut -d' ' -f1)"`
		out, _ = exec.Command("bash", "-c", script, "x", p).Output()
		if p != "" && Slug(p) != string(out) {
			t.Errorf("slug(%q): go %q shell %q", p, Slug(p), out)
		}
	}
}

func TestCacheMounts(t *testing.T) {
	g, s, err := CacheMounts("/p/My Proj", "gradle,swiftpm")
	if err != nil || !strings.HasPrefix(g, "agent-gradle-my-proj-") || !strings.HasSuffix(g, ":/home/agent/.gradle") || !strings.HasPrefix(s, "agent-swiftpm-my-proj-") {
		t.Fatalf("%q %q %v", g, s, err)
	}
	if _, _, err := CacheMounts("/p", "npm"); err == nil || err.Error() != "CACHE_VOLUMES: unknown cache 'npm' (use gradle, swiftpm)" {
		t.Fatalf("%v", err)
	}
	if g, s, _ := CacheMounts("/p", ""); g != "" || s != "" {
		t.Fatal("no volumes, no mounts")
	}
}

func TestKillRunContainers(t *testing.T) {
	f := &execx.Fake{Handler: func(c execx.Cmd) execx.Result {
		if c.Args[0] == "ps" {
			return execx.Result{Stdout: "abc\ndef\n"}
		}
		return execx.Result{}
	}}
	KillRunContainers(f, "7-8")
	want := []string{"docker ps -q --filter label=agentloop.run=7-8", "docker unpause abc def", "docker kill abc def"}
	if !reflect.DeepEqual(f.Lines(), want) {
		t.Fatalf("%q", f.Lines())
	}
	none := &execx.Fake{}
	KillRunContainers(none, "1-2")
	if len(none.Calls) != 1 {
		t.Fatal("nothing running means nothing to kill")
	}
}

func TestImageHashes(t *testing.T) {
	f := &execx.Fake{Handler: func(c execx.Cmd) execx.Result {
		if c.Name == "docker" {
			return execx.Result{Stdout: "<no value>\n"}
		}
		return execx.Result{Code: 128}
	}}
	if ImageDockerfileHash(f, "agent") != "" {
		t.Fatal("an unstamped image has no hash")
	}
	dir := t.TempDir()
	os.WriteFile(dir+"/Dockerfile.agent", []byte("FROM x\n"), 0o644)
	h, err := DockerfileHash(f, dir) // git fails in the fake: md5 of the file
	if err != nil || h != fmt.Sprintf("%x", md5.Sum([]byte("FROM x\n"))) {
		t.Fatalf("%q %v", h, err)
	}
}

func TestKeysTravelThroughTheEnvironmentNotTheArguments(t *testing.T) {
	c := full()
	cmd := c.Cmd("git", "status")
	if strings.Contains(strings.Join(cmd.Args, " "), "gh") && strings.Contains(strings.Join(cmd.Args, " "), "GH_TOKEN=gh") {
		t.Fatal("a token is on the command line")
	}
	for _, a := range cmd.Args {
		for _, secret := range []string{"=or", "=an", "=cx", "=nv", "=gh"} {
			if strings.HasSuffix(a, "_KEY"+secret) || strings.HasSuffix(a, "TOKEN"+secret) {
				t.Fatalf("a secret is in the arguments: %s", a)
			}
		}
	}
	env := strings.Join(cmd.Env, " ")
	if !strings.Contains(env, "GH_TOKEN=gh") || !strings.Contains(env, "OPENROUTER_API_KEY=or") {
		t.Fatalf("%s", env)
	}
}

func TestProtectedPathsAreMountedReadOnly(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(dir+"/.git/hooks", 0o755)
	os.WriteFile(dir+"/run.sh", []byte("x"), 0o755)
	got := ProtectedPaths(dir)
	if len(got) != 2 || got[0] != ".git/hooks" || got[1] != "run.sh" { // .agentloop-bin and .agentloop.local do not exist
		t.Fatalf("got %v", got)
	}
	c := Config{Image: "img", RepoDir: dir, ReadOnly: got}
	joined := strings.Join(c.RunArgs("x"), " ")
	for _, want := range []string{dir + "/.git/hooks:/work/.git/hooks:ro", dir + "/run.sh:/work/run.sh:ro"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing %s in %s", want, joined)
		}
	}
}

func TestAfterRunFollowsContainerCommandsButNotGH(t *testing.T) {
	n := 0
	d := &Docker{Run: &execx.Fake{}, Cfg: Config{Image: "img", RepoDir: "/r"}, AfterRun: func() { n++ }}
	d.InContainer("git", "status")
	d.InContainerCombined("bash", "-lc", "make test")
	d.GH("pr", "view")
	if n != 2 {
		t.Fatalf("AfterRun ran %d times, want 2 (not after gh)", n)
	}
}

func TestVolumesArePerProject(t *testing.T) {
	a := strings.Join(Config{Image: "i", RepoDir: "/p/one"}.RunArgs("x"), " ")
	b := strings.Join(Config{Image: "i", RepoDir: "/p/two"}.RunArgs("x"), " ")
	for _, v := range []string{"agent-venv-", "agent-cache-", "agent-claude-home-"} {
		if !strings.Contains(a, v+Slug("/p/one")+":") || strings.Contains(a, v+Slug("/p/two")) || !strings.Contains(b, v+Slug("/p/two")+":") {
			t.Fatalf("%s is not per project:\n%s\n%s", v, a, b)
		}
	}
}

// The slug lower-cases ASCII only, whatever the locale: every other byte becomes "-".
func TestSlugIsByteWise(t *testing.T) {
	if got := Slug("/p/ABC_x.y-Z"); !strings.HasPrefix(got, "abc_x.y-z-") {
		t.Errorf("got %q", got)
	}
	if got := Slug("/p/Über"); !strings.HasPrefix(got, "--ber-") {
		t.Errorf("non-ASCII bytes must each become '-': %q", got)
	}
}
