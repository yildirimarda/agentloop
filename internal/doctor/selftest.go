package doctor

import (
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/safefs"
)

// Selftest verifies platform profiles on the host, one PASS/FAIL line per step. A profile lives in
// profiles/NAME.env (installed projects) or in template/profiles/NAME/ (this repository). Not
// installed: --selftest NAME fails, --selftest all skips it, so HOST_VERIFY_CMD can be enabled early.
type Selftest struct {
	Run      execx.Runner
	Stream   execx.Streamer
	Out      io.Writer
	Dir      string // the project (REPO_DIR)
	Memory   string // DOCKER_MEMORY
	Xcode    bool
	Emulator bool
	KVM      string // SELFTEST_KVM, default /dev/kvm
	Sleep    func(time.Duration)
	Now      func() time.Time
	mu       sync.Mutex
}

var profileRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

func (s *Selftest) lookPath(name string) bool {
	_, err := exec.LookPath(name) // not a shell: the name comes from a profile file in the repository
	return err == nil
}

func (s *Selftest) printf(f string, a ...any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(s.Out, f, a...)
}

// EnvFile is the path of the profile's env file, "" when it is not installed ("/dev/null" for a profile
// that only has a Dockerfile).
func (s *Selftest) EnvFile(name string) string {
	for _, p := range []string{filepath.Join(s.Dir, "profiles", name+".env"), filepath.Join(s.Dir, "template/profiles", name, "profile.env")} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if _, err := os.Stat(filepath.Join(s.Dir, "template/profiles", name, "Dockerfile.agent")); err == nil {
		return "/dev/null"
	}
	return ""
}

// EnvGet reads KEY from an env file (the last assignment; one pair of quotes removed).
func EnvGet(file, key string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	v := ""
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, key+"=") {
			v = strings.TrimSuffix(l[len(key)+1:], "\r")
		}
	}
	if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
		v = v[1 : len(v)-1]
	}
	return v
}

// heartbeat prints a progress line every 20 seconds while a long step runs, until done is closed.
func (s *Selftest) heartbeat(kind string, last func() string, done <-chan struct{}) {
	t0 := s.now()
	sleep := s.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	for {
		woke := make(chan struct{})
		go func() { sleep(20 * time.Second); close(woke) }()
		select {
		case <-done:
			return
		case <-woke:
		}
		select {
		case <-done:
			return
		default:
		}
		s.printf("    ... %s, %d min so far: %s\n", kind, int(s.now().Sub(t0).Minutes()), oneLine(last(), 110))
	}
}

func (s *Selftest) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// One runs the selftest of one profile and reports whether it passed.
func (s *Selftest) One(name string) bool {
	out := filepath.Join(s.Dir, "logs", "selftest-"+name+".txt")
	envf := s.EnvFile(name)
	plat, need := EnvGet(envf, "PLATFORM"), EnvGet(envf, "NEED_CMDS")
	df := filepath.Join(s.Dir, "Dockerfile.agent")
	if p := filepath.Join(s.Dir, "template/profiles", name, "Dockerfile.agent"); fileExists(p) {
		df = p
	}
	// no PLATFORM in the profile: take it from the Dockerfile's `FROM --platform=X` (the classic builder
	// ignores that flag when the base tag exists locally in another architecture, so the build must be told)
	if plat == "" {
		if b, err := os.ReadFile(df); err == nil {
			if m := regexp.MustCompile(`(?m)^FROM --platform=([^ ]+)`).FindSubmatch(b); m != nil {
				plat = string(m[1])
			}
		}
	}
	tag := "agentloop-selftest-" + name
	_ = os.MkdirAll(filepath.Join(s.Dir, "logs"), 0o755)
	_ = safefs.WriteFile(out, nil, 0o644)
	// every step is printed as it happens (a first emulated build takes many minutes) and also recorded in the file
	var record strings.Builder
	say := func(f string, a ...any) {
		line := fmt.Sprintf(f, a...)
		s.printf("%s\n", line)
		record.WriteString(line + "\n")
		_ = safefs.WriteFile(out, []byte(record.String()), 0o644)
	}
	fails := 0
	say("selftest %s — %s", name, s.now().Format("2006-01-02 15:04:05"))
	for _, c := range strings.Fields(need) {
		if s.lookPath(c) {
			say("PASS host tool: %s", c)
		} else {
			say("FAIL host tool: %s not found", c)
			fails++
		}
	}
	platArg := func(a []string) []string {
		if plat != "" {
			return append([]string{"--platform", plat}, a...)
		}
		return a
	}
	tail15 := func(log string) {
		if log == "" {
			return
		}
		ls := strings.Split(strings.TrimSuffix(log, "\n"), "\n")
		if len(ls) > 15 {
			ls = ls[len(ls)-15:]
		}
		for _, l := range ls {
			say("     %s", oneLine(l, 300))
		}
	}
	switch {
	case !s.Run.Run(execx.Cmd{Name: "docker", Args: []string{"info"}}).OK():
		say("FAIL docker is not running")
		fails++
	case !fileExists(df):
		say("FAIL no Dockerfile.agent for profile %s", name)
		fails++
	default:
		p := ""
		if plat != "" {
			p = "(platform " + plat + ") "
		}
		say("... docker build %s- the first build can take 10+ minutes", p)
		var logMu sync.Mutex
		var blog strings.Builder
		lastLine := ""
		args := []string{"build"}
		args = append(args, platArg(nil)...)
		if s.Memory != "" {
			args = append(args, "--memory", s.Memory)
		}
		args = append(args, "-t", tag, "-f", df, s.Dir)
		done := make(chan struct{})
		go s.heartbeat("building", func() string { logMu.Lock(); defer logMu.Unlock(); return lastLine }, done)
		res := s.Stream.Stream(execx.Cmd{Name: "docker", Args: args, Stderr: &lockedWriter{&logMu, &blog, &lastLine}}, func(l string) {
			logMu.Lock()
			blog.WriteString(l + "\n")
			lastLine = l
			logMu.Unlock()
		})
		close(done)
		if res.Code == 0 {
			say("PASS docker build (%s/%s)", filepath.Base(filepath.Dir(df)), filepath.Base(df))
			// Without the buildx plugin the classic builder ignores --platform and silently builds for the host architecture.
			arch := strings.TrimSpace(s.Run.Run(execx.Cmd{Name: "docker", Args: []string{"image", "inspect", "-f", "{{.Architecture}}", tag}}).Stdout)
			want := plat[strings.LastIndex(plat, "/")+1:]
			if plat != "" && arch != "" && arch != want {
				say("FAIL image architecture is %s, expected %s: docker ignored --platform (the classic builder does). Install buildx: brew install docker-buildx, then link it into ~/.docker/cli-plugins (docs/SETUP.md, Manual verification)", arch, want)
				fails++
			} else if s.Run.Run(execx.Cmd{Name: "docker", Args: append(append([]string{"run", "--rm"}, platArg(nil)...), tag, "true")}).OK() {
				say("PASS image starts")
				fails += s.sample(name, tag, plat, say, tail15)
				s.emulator(name, tag, say)
			} else {
				say("FAIL image does not start (docker run --rm %s true)", tag)
				fails++
			}
		} else {
			say("FAIL docker build")
			logMu.Lock()
			tail15(blog.String())
			logMu.Unlock()
			fails++
		}
	}
	if strings.Contains(" "+need+" ", " tart ") && s.lookPath("tart") {
		fails += s.tart(name, say, tail15)
	}
	if fails > 0 {
		say("result: FAIL (%d step(s))", fails)
		return false
	}
	say("result: PASS")
	return true
}

// lockedWriter collects stderr of a build next to its stdout lines.
type lockedWriter struct {
	mu   *sync.Mutex
	b    *strings.Builder
	last *string
}

func (w *lockedWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.b.Write(p)
	if t := strings.TrimRight(string(p), "\n"); t != "" {
		parts := strings.Split(t, "\n")
		*w.last = parts[len(parts)-1]
	}
	return len(p), nil
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func firstNonComment(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if !strings.HasPrefix(l, "#") && strings.TrimSpace(l) != "" {
			return l
		}
	}
	return ""
}

// sample builds a profile's tiny sample project in the image (selftest/sample + selftest/cmd).
func (s *Selftest) sample(name, tag, plat string, say func(string, ...any), tail15 func(string)) int {
	sdir := filepath.Join(s.Dir, "template/profiles", name, "selftest")
	cmdB, err := os.ReadFile(filepath.Join(sdir, "cmd"))
	if err != nil || !dirExists(filepath.Join(sdir, "sample")) {
		return 0
	}
	// under logs/ (gitignored), not $TMPDIR: the Docker VM only shares the home directory
	proj := filepath.Join(s.Dir, "logs", ".selftest-sample."+randomSuffix())
	if err := os.Mkdir(proj, 0o755); err != nil {
		return 1
	}
	defer os.RemoveAll(proj)
	s.Run.Run(execx.Cmd{Name: "cp", Args: []string{"-R", filepath.Join(sdir, "sample") + "/.", proj + "/"}})
	say("... sample project: %s", oneLine(strings.Split(strings.TrimSpace(firstLine(string(cmdB))), "\n")[0], 80))
	args := []string{"run", "--rm"}
	if plat != "" {
		args = append(args, "--platform", plat)
	}
	args = append(args, "-v", proj+":/work", tag, "bash", "-c", strings.TrimRight(string(cmdB), "\n"))
	r := s.Run.Run(execx.Cmd{Name: "docker", Args: args, Merge: true})
	if r.OK() {
		say("PASS sample project builds")
		return 0
	}
	say("FAIL sample project (selftest/cmd)")
	tail15(r.Stdout)
	return 1
}

func firstLine(s string) string { return firstNonComment(s) }

func dirExists(p string) bool { st, err := os.Stat(p); return err == nil && st.IsDir() }

// emulator is the optional Android emulator experiment: never a failure.
func (s *Selftest) emulator(name, tag string, say func(string, ...any)) {
	if !s.Emulator {
		return
	}
	if name != "android" {
		say("SKIP emulator: only the android profile has one")
		return
	}
	kvm := s.KVM
	if kvm == "" {
		kvm = "/dev/kvm"
	}
	why := ""
	if !s.Run.Run(execx.Cmd{Name: "docker", Args: []string{"run", "--rm", "--privileged", tag, "test", "-c", kvm}}).OK() {
		why = kvm + " is missing in a privileged container (colima stop && colima start --vm-type vz --nested-virtualization --arch aarch64; needs an M3 or newer Mac)"
	}
	if why == "" && !s.Run.Run(execx.Cmd{Name: "docker", Args: []string{"run", "--rm", tag, "sh", "-c", "sdkmanager --list 2>/dev/null | grep -q '^ *emulator '"}}).OK() {
		why = "the image's sdkmanager has no emulator package (Google ships none for Linux arm64)"
	}
	if why != "" {
		say("NO-GO emulator: %s", why)
	} else {
		say("GO emulator: /dev/kvm and an emulator package are present; boot an arm64 system image by hand to confirm (docs/SETUP.md)")
	}
}

// tart runs the profile's Tart samples in throwaway VMs through scripts/tart-verify.sh.
func (s *Selftest) tart(name string, say func(string, ...any), tail15 func(string)) int {
	fails := 0
	if s.Run.Run(execx.Cmd{Name: "tart", Args: []string{"list"}}).OK() {
		say("PASS tart list")
	} else {
		say("FAIL tart list")
		fails++
	}
	tdir := filepath.Join(s.Dir, "template/profiles", name)
	for _, kind := range []string{"tart", "xcode"} {
		if kind == "xcode" && !s.Xcode {
			continue
		}
		cmdF := filepath.Join(tdir, "selftest", kind, "cmd")
		cmdB, err := os.ReadFile(cmdF)
		if err != nil || !dirExists(filepath.Join(tdir, "selftest", kind, "sample")) || !fileExists(filepath.Join(tdir, "scripts/tart-verify.sh")) {
			continue
		}
		first := ""
		for _, l := range strings.Split(string(cmdB), "\n") {
			if !strings.HasPrefix(l, "#") && l != "" {
				first = l
				break
			}
		}
		say("... %s sample: %s (the first run downloads the base image, can take a long time)", kind, oneLine(first, 80))
		timeout := "30"
		if kind == "xcode" {
			timeout = "45"
		}
		var mu sync.Mutex
		var tlog strings.Builder
		last := ""
		done := make(chan struct{})
		go s.heartbeat(kind, func() string { mu.Lock(); defer mu.Unlock(); return last }, done)
		t0 := s.now()
		res := s.Stream.Stream(execx.Cmd{Name: "bash", Args: []string{filepath.Join(tdir, "scripts/tart-verify.sh"), "--", "bash", "-c", strings.TrimRight(string(cmdB), "\n")}, Dir: s.Dir,
			Env: []string{"TART_PROJECT=" + filepath.Join(tdir, "selftest", kind, "sample"), "TART_TIMEOUT_MIN=" + timeout}, Stderr: &lockedWriter{&mu, &tlog, &last}},
			func(l string) { mu.Lock(); tlog.WriteString(l + "\n"); last = l; mu.Unlock() })
		close(done)
		if res.Code == 0 {
			say("PASS %s sample (%ds)", kind, int(s.now().Sub(t0).Seconds()))
		} else {
			say("FAIL %s sample (scripts/tart-verify.sh)", kind)
			mu.Lock()
			tail15(tlog.String())
			mu.Unlock()
			fails++
		}
		list := s.Run.Run(execx.Cmd{Name: "tart", Args: []string{"list", "--source", "local", "-q"}}).Stdout
		left := false
		for _, l := range strings.Split(list, "\n") {
			if strings.HasPrefix(l, "agentloop-run-") {
				left = true
			}
		}
		if left {
			say("FAIL a run VM was left behind (tart list shows agentloop-run-*)")
			fails++
		} else {
			say("PASS no leftover VM")
		}
	}
	return fails
}

// ProfileNames lists the profiles of a project: installed ones and those of this repository.
func (s *Selftest) ProfileNames() []string {
	set := map[string]bool{}
	for _, pat := range []string{"profiles/*.env", "template/profiles/*/profile.env", "template/profiles/*/Dockerfile.agent"} {
		ms, _ := filepath.Glob(filepath.Join(s.Dir, pat))
		for _, m := range ms {
			rel, _ := filepath.Rel(s.Dir, m)
			switch {
			case strings.HasPrefix(rel, "profiles/"):
				set[strings.TrimSuffix(filepath.Base(rel), ".env")] = true
			default:
				set[filepath.Base(filepath.Dir(rel))] = true
			}
		}
	}
	var names []string
	for n := range set {
		if profileRe.MatchString(n) { // a directory like "Foo" or "a b" is no profile and no docker tag
			names = append(names, n)
		}
	}
	sort.Strings(names)
	return names
}

// Main is --selftest NAME|all and returns the exit code; errors carry the text after "error: ".
func (s *Selftest) Main(name string) (int, error) {
	rc := 0
	if name == "all" {
		names := s.ProfileNames()
		if len(names) == 0 {
			fmt.Fprintln(s.Out, "selftest: no profiles installed — nothing to check")
			return 0, nil
		}
		for _, n := range names {
			if !s.One(n) {
				rc = 1
			}
			fmt.Fprintln(s.Out)
		}
		return rc, nil
	}
	if !profileRe.MatchString(name) {
		return 1, fmt.Errorf("selftest name must be a plain profile name like android (got '%s')", name)
	}
	if s.EnvFile(name) == "" {
		return 1, fmt.Errorf("profile '%s' is not installed (no profiles/%s.env)", name, name)
	}
	if !s.One(name) {
		rc = 1
	}
	return rc, nil
}

// randomSuffix is what mktemp puts in place of XXXXXX: six letters and digits.
func randomSuffix() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, 6)
	rnd := make([]byte, 6)
	if _, err := rand.Read(rnd); err != nil { // never happens; fall back to the clock
		rnd = []byte(fmt.Sprintf("%06d", time.Now().UnixNano()%1000000))
	}
	for i := range b {
		b[i] = chars[int(rnd[i])%len(chars)]
	}
	return string(b)
}
