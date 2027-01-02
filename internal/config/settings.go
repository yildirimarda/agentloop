package config

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Settings holds every setting with its value, its default and whether it was
// given explicitly (.agentloop.local or --set). A profile fills only what the
// user left alone, which is why the default is kept next to the value.
type Settings struct {
	v        map[string]string
	dflt     map[string]string
	explicit map[string]bool
}

// New returns the built-in defaults. getenv supplies the few that the
// environment can preset (IMAGE, ENGINE, PLATFORM, ...); nil means no environment.
func New(getenv func(string) string) *Settings {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	env := func(k, d string) string { // ${K:-d}: unset and empty both give d
		if v := getenv(k); v != "" {
			return v
		}
		return d
	}
	d := map[string]string{
		"ENGINE": env("ENGINE", "opencode"), "MODEL": "", "SMALL_MODEL": "", "FALLBACK_MODELS": "",
		"CI_RETRIES": "1", "TIMEOUT_MIN": "45", "STALL_MIN": "45", "MAX_GROWTH": "10", "IMAGE": env("IMAGE", "agent"),
		"PLATFORM": env("PLATFORM", ""), "DOCKER_MEMORY": env("DOCKER_MEMORY", ""), "DOCKER_CPUS": env("DOCKER_CPUS", ""),
		"CACHE_VOLUMES": env("CACHE_VOLUMES", ""), "PROFILE": env("PROFILE", ""), "NEED_CMDS": env("NEED_CMDS", ""),
		"NEED_DISK_GB": env("NEED_DISK_GB", "0"), "TART_IMAGE": env("TART_IMAGE", "ghcr.io/cirruslabs/macos-tahoe-xcode:latest"),
		"TART_CPUS": env("TART_CPUS", ""), "TART_MEMORY": env("TART_MEMORY", ""),
		"AUTO_REPLAN": "0", "CONTINUE_ON_BLOCKED": "0", "KEEP_AWAKE": "1", "HUMAN_PATHS": "", "MAX_PR_LINES": "0",
		"MAX_ITEM_TOKENS": "0", "ESCALATE_MODEL": "", "LOOP_REPEAT": env("AGENTLOOP_LOOP_REPEAT", "8"),
		"HEADROOM": "0", "AMBITIOUS": "0", "WAIT": "1", "DISCOVER": "1", "LEARN": "1", "USE_GRAPH": "1", "GRAPH_CONTEXT": "1",
		"GRAPH_BUDGET": "1200", "GIT_GUARD": "1", "BASE_BRANCH": "", "MAX_COST": "", "VERIFY_CMD": "", "HOST_VERIFY_CMD": "",
		"REVIEW_MODEL": "", "WATCH_MIN": "0", "NOTIFY": "0", "RPM": "0", "RPD": "0", "TPM": "0", "TPD": "0", "ITPM": "0",
		"OTPM": "0", "RATE_CACHE": "1", "RETRY_ERR": "3", "RETRY_WAIT": "60",
	}
	s := &Settings{v: map[string]string{}, dflt: d, explicit: map[string]bool{}}
	for k, x := range d {
		s.v[k] = x
	}
	return s
}

// Get returns a setting's value ("" for an unknown key).
func (s *Settings) Get(k string) string { return s.v[k] }

// Default returns the built-in default of a key.
func (s *Settings) Default(k string) string { return s.dflt[k] }

// Explicit reports whether the key was set by .agentloop.local or --set.
func (s *Settings) Explicit(k string) bool { return s.explicit[k] }

// Set assigns a value the way a dedicated flag does: the key counts as explicit (a profile no longer
// fills it), and no checks run here (Validate does that).
func (s *Settings) Set(k, v string) { s.v[k] = v; s.explicit[k] = true }

// Apply is apply_setting: trim, drop one pair of quotes, accept only known keys,
// and mark the key explicit. An unknown key is an error unless origin names a file,
// in which case it only warns (the warning is returned, nothing is assigned).
func (s *Settings) Apply(k, v, origin string) (warning string, err error) {
	v = Unquote(TrimValue(v))
	if !IsKey(k) {
		if origin != "" {
			return fmt.Sprintf("warning: ignoring unknown setting '%s' in %s", k, origin), nil
		}
		return "", fmt.Errorf("unknown setting '%s' (known: %s)", k, strings.Join(Keys, " "))
	}
	s.v[k] = v
	s.explicit[k] = true
	return "", nil
}

// LoadLocal applies dir/.agentloop.local; a missing file is fine. Warnings go to warn.
func (s *Settings) LoadLocal(dir string, warn io.Writer) error {
	f, err := os.Open(filepath.Join(dir, LocalFile))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	l, err := ParseLocal(f)
	if err != nil {
		return err
	}
	for _, w := range l.Warnings {
		fmt.Fprintln(warn, w)
	}
	for _, k := range l.Order {
		s.v[k] = l.Values[k]
		s.explicit[k] = true
	}
	return nil
}

var (
	profileName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	wholeNumber = regexp.MustCompile(`^(0|[1-9][0-9]{0,14})$`)
)

// ApplyProfile fills the settings the user left alone from profiles/NAME.env.
// With no PROFILE it falls back to the `profile=` line of the .agentloop stamp
// (install.sh --profile records it). It returns the active profile and whether
// the stamp chose it.
func (s *Settings) ApplyProfile(dir string, warn io.Writer) (profile string, fromStamp bool, err error) {
	fromStamp = false
	if s.v["PROFILE"] == "" && !s.explicit["PROFILE"] {
		if b, e := os.ReadFile(filepath.Join(dir, ".agentloop")); e == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if strings.HasPrefix(line, "profile=") {
					sp := strings.TrimSuffix(strings.SplitN(line, "=", 3)[1], "\r")
					if profileName.MatchString(sp) {
						if _, e := os.Stat(filepath.Join(dir, "profiles", sp+".env")); e == nil {
							s.v["PROFILE"], fromStamp = sp, true
						} else {
							fmt.Fprintf(warn, "warning: .agentloop says profile '%s' but profiles/%s.env is missing — running without a profile (re-run install.sh --profile %s)\n", sp, sp, sp)
						}
					}
					break
				}
			}
		}
	}
	p := s.v["PROFILE"]
	if p == "" {
		return "", false, nil
	}
	if !profileName.MatchString(p) {
		return "", false, fmt.Errorf("PROFILE must be a plain name like android (got '%s')", p)
	}
	f, e := os.Open(filepath.Join(dir, "profiles", p+".env"))
	if e != nil {
		avail, _ := filepath.Glob(filepath.Join(dir, "profiles", "*.env"))
		var names []string
		for _, a := range avail {
			names = append(names, strings.TrimSuffix(filepath.Base(a), ".env"))
		}
		list := strings.Join(names, " ")
		if list == "" {
			list = "none"
		}
		return "", false, fmt.Errorf("unknown PROFILE '%s' (no profiles/%s.env; available: %s)", p, p, list)
	}
	defer f.Close()
	br := bufio.NewReader(f)
	for {
		line, rerr := br.ReadString('\n')
		if line != "" {
			k, v, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "=")
			k = strings.TrimSuffix(k, "\r")
			s.profileKey(p, k, v, warn)
		}
		if rerr != nil {
			break
		}
	}
	return p, fromStamp, nil
}

func (s *Settings) profileKey(profile, k, v string, warn io.Writer) {
	if !keyShape.MatchString(k) || k == "PROFILE" {
		return
	}
	switch k { // committed files must not weaken the guards of the loop
	case "GIT_GUARD", "HUMAN_PATHS", "MAX_PR_LINES":
		fmt.Fprintf(warn, "warning: profiles/%s.env may not set %s (it weakens a guard) — ignored\n", profile, k)
		return
	}
	if k == "HOST_VERIFY_CMD" { // committed files must never choose what runs on the host
		fmt.Fprintf(warn, "warning: profiles/%s.env may not set HOST_VERIFY_CMD (it runs outside Docker) — ignored\n", profile)
		return
	}
	if !IsKey(k) {
		fmt.Fprintf(warn, "warning: ignoring unknown key '%s' in profiles/%s.env\n", k, profile)
		return
	}
	if !s.explicit[k] && s.v[k] == s.dflt[k] {
		s.v[k] = Unquote(TrimValue(v))
	}
}

// ValidModel reports whether s looks like a model id (the check MODEL and friends get).
func ValidModel(s string) bool { return reModel.MatchString(s) }

var (
	rePlatform = regexp.MustCompile(`^[a-z0-9]+/[a-z0-9]+(/[a-z0-9]+)?$`)
	reMemory   = regexp.MustCompile(`^[1-9][0-9]*[bkmgBKMG]?$`)
	reCPUs     = regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`)
	reTartImg  = regexp.MustCompile(`^[A-Za-z0-9._/:@][A-Za-z0-9._/:@-]*$`)
	rePosInt   = regexp.MustCompile(`^[1-9][0-9]*$`)
	reCost     = regexp.MustCompile(`^[0-9]+([.][0-9]+)?$`)
	reModel    = regexp.MustCompile(`^[A-Za-z0-9._:/@+][A-Za-z0-9._:/@+-]*$`)
	reBranch   = regexp.MustCompile(`^[A-Za-z0-9._/][A-Za-z0-9._/-]*$`)
)

var numberKeys = []string{"MAX_PR_LINES", "MAX_ITEM_TOKENS", "LOOP_REPEAT", "NEED_DISK_GB", "CI_RETRIES", "TIMEOUT_MIN", "STALL_MIN",
	"MAX_GROWTH", "GRAPH_BUDGET", "WATCH_MIN", "RPM", "RPD", "TPM", "TPD", "ITPM", "OTPM", "RETRY_ERR", "RETRY_WAIT"}

var boolKeys = []string{"AUTO_REPLAN", "CONTINUE_ON_BLOCKED", "KEEP_AWAKE", "HEADROOM", "AMBITIOUS", "WAIT", "DISCOVER", "USE_GRAPH",
	"LEARN", "GIT_GUARD", "GRAPH_CONTEXT", "NOTIFY", "RATE_CACHE"}

// Validate checks the values in the order run.sh does and normalises booleans to
// 1 or 0. The first problem is returned; its text is what bash prints after "error: ".
func (s *Settings) Validate() error {
	for _, k := range numberKeys {
		if !wholeNumber.MatchString(s.v[k]) {
			return fmt.Errorf("%s must be a whole number (got '%s')", k, s.v[k])
		}
	}
	if s.v["LOOP_REPEAT"] == "1" {
		return fmt.Errorf("LOOP_REPEAT must be 0 (off) or at least 2: 1 would end a session on any single tool call (got '1')")
	}
	for _, k := range []string{"TIMEOUT_MIN", "STALL_MIN", "WATCH_MIN", "RETRY_WAIT"} {
		if n, _ := strconv.Atoi(s.v[k]); n > 1000000 { // minutes and seconds this large overflow a time.Duration
			return fmt.Errorf("%s is too large (got '%s')", k, s.v[k])
		}
	}
	chk := func(k string, re *regexp.Regexp, allowEmpty bool, msg string) error {
		if (allowEmpty && s.v[k] == "") || re.MatchString(s.v[k]) {
			return nil
		}
		return fmt.Errorf(msg, s.v[k])
	}
	for _, c := range []struct {
		k     string
		re    *regexp.Regexp
		empty bool
		msg   string
	}{
		{"PLATFORM", rePlatform, true, "PLATFORM must look like linux/amd64 (got '%s')"},
		{"DOCKER_MEMORY", reMemory, true, "DOCKER_MEMORY must look like 8g or 4096m (got '%s')"},
		{"DOCKER_CPUS", reCPUs, true, "DOCKER_CPUS must be a number like 2 or 1.5 (got '%s')"},
		{"TART_IMAGE", reTartImg, false, "TART_IMAGE must be an image reference like ghcr.io/cirruslabs/macos-tahoe-xcode:latest (got '%s')"},
		{"TART_CPUS", rePosInt, true, "TART_CPUS must be a whole number (got '%s')"},
		{"TART_MEMORY", rePosInt, true, "TART_MEMORY must be a whole number of megabytes like 8192 (got '%s')"},
	} {
		if err := chk(c.k, c.re, c.empty, c.msg); err != nil {
			return err
		}
	}
	for _, c := range strings.Split(strings.ReplaceAll(s.v["CACHE_VOLUMES"], ",", " "), " ") {
		if c != "" && c != "gradle" && c != "swiftpm" {
			return fmt.Errorf("CACHE_VOLUMES: unknown cache '%s' (use gradle, swiftpm)", c)
		}
	}
	for _, k := range boolKeys {
		switch strings.ToLower(s.v[k]) {
		case "1", "true", "yes", "on":
			s.v[k] = "1"
		case "0", "false", "no", "off":
			s.v[k] = "0"
		default:
			return fmt.Errorf("%s must be 1 or 0 (got '%s')", k, s.v[k])
		}
	}
	if err := chk("MAX_COST", reCost, true, "MAX_COST / --max-cost needs an amount in USD, like 5 or 2.50 (got '%s')"); err != nil {
		return err
	}
	if err := chk("SMALL_MODEL", reModel, true, "SMALL_MODEL has odd characters (got '%s')"); err != nil {
		return err
	}
	for _, k := range []string{"MODEL", "ESCALATE_MODEL", "REVIEW_MODEL"} {
		if err := chk(k, reModel, true, k+" has odd characters (got '%s')"); err != nil {
			return err
		}
	}
	for _, m := range strings.Split(s.v["FALLBACK_MODELS"], ",") {
		if m = strings.TrimSpace(m); m != "" && !reModel.MatchString(m) {
			return fmt.Errorf("FALLBACK_MODELS has odd characters (got '%s')", m)
		}
	}
	if err := chk("IMAGE", reTartImg, false, "IMAGE must be an image name like agent or ghcr.io/org/image:tag (got '%s')"); err != nil {
		return err
	}
	if b := s.v["BASE_BRANCH"]; b != "" && !reBranch.MatchString(b) {
		return fmt.Errorf("BASE_BRANCH has odd characters (got '%s')", b)
	}
	return nil
}
