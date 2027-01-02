package config

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestDefaultsAndEnvironment(t *testing.T) {
	s := New(env(map[string]string{"IMAGE": "mine", "ENGINE": ""}))
	for k, want := range map[string]string{"IMAGE": "mine", "ENGINE": "opencode", "TIMEOUT_MIN": "45", "RETRY_WAIT": "60", "LOOP_REPEAT": "8", "KEEP_AWAKE": "1", "GRAPH_BUDGET": "1200"} {
		if got := s.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if len(s.dflt) != len(Keys) {
		t.Fatalf("defaults for %d keys, %d keys known", len(s.dflt), len(Keys))
	}
	for _, k := range Keys {
		if _, ok := s.dflt[k]; !ok {
			t.Errorf("no default for %s", k)
		}
	}
}

func TestApply(t *testing.T) {
	s := New(nil)
	if _, err := s.Apply("MODEL", ` "vendor/m" `, ""); err != nil || s.Get("MODEL") != "vendor/m" || !s.Explicit("MODEL") {
		t.Fatalf("apply: %v %q", err, s.Get("MODEL"))
	}
	if _, err := s.Apply("NOPE", "1", ""); err == nil || !strings.HasPrefix(err.Error(), "unknown setting 'NOPE' (known: ENGINE MODEL") {
		t.Fatalf("unknown key from the command line must fail: %v", err)
	}
	if w, err := s.Apply("NOPE", "1", ".agentloop.local"); err != nil || w != "warning: ignoring unknown setting 'NOPE' in .agentloop.local" {
		t.Fatalf("unknown key from a file must only warn: %q %v", w, err)
	}
}

func project(t *testing.T, files map[string]string) string {
	dir := t.TempDir()
	for p, c := range files {
		full := filepath.Join(dir, p)
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, []byte(c), 0o644)
	}
	return dir
}

func TestLoadLocalThenProfile(t *testing.T) {
	dir := project(t, map[string]string{
		".agentloop.local":     "MODEL=a/b\nIMAGE=mine\n",
		".agentloop":           "version=1\nprofile=android\n",
		"profiles/android.env": "# c\nIMAGE=android-image\nDOCKER_MEMORY=8g\nHOST_VERIFY_CMD=evil\nBOGUS=1\nCACHE_VOLUMES=\"gradle\"\n",
	})
	s := New(nil)
	var warn bytes.Buffer
	if err := s.LoadLocal(dir, &warn); err != nil {
		t.Fatal(err)
	}
	p, fromStamp, err := s.ApplyProfile(dir, &warn)
	if err != nil || p != "android" || !fromStamp {
		t.Fatalf("profile: %q %v %v", p, fromStamp, err)
	}
	if s.Get("IMAGE") != "mine" {
		t.Error("an explicit setting must beat the profile")
	}
	if s.Get("DOCKER_MEMORY") != "8g" || s.Get("CACHE_VOLUMES") != "gradle" {
		t.Errorf("the profile must fill what was left alone: %q %q", s.Get("DOCKER_MEMORY"), s.Get("CACHE_VOLUMES"))
	}
	if s.Get("HOST_VERIFY_CMD") != "" {
		t.Error("a profile must never set HOST_VERIFY_CMD")
	}
	w := warn.String()
	if !strings.Contains(w, "may not set HOST_VERIFY_CMD") || !strings.Contains(w, "unknown key 'BOGUS' in profiles/android.env") {
		t.Errorf("warnings: %q", w)
	}
}

func TestProfileErrors(t *testing.T) {
	dir := project(t, map[string]string{"profiles/a.env": "", "profiles/b.env": ""})
	s := New(nil)
	s.Apply("PROFILE", "nope", "")
	if _, _, err := s.ApplyProfile(dir, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "unknown PROFILE 'nope' (no profiles/nope.env; available: a b)") {
		t.Fatalf("got %v", err)
	}
	s = New(nil)
	s.Apply("PROFILE", "Bad Name", "")
	if _, _, err := s.ApplyProfile(dir, &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "PROFILE must be a plain name") {
		t.Fatalf("got %v", err)
	}
	// a stamp that names a profile whose file is gone only warns
	dir = project(t, map[string]string{".agentloop": "profile=gone\n"})
	var warn bytes.Buffer
	s = New(nil)
	if p, _, err := s.ApplyProfile(dir, &warn); err != nil || p != "" || !strings.Contains(warn.String(), "profiles/gone.env is missing") {
		t.Fatalf("%q %v %q", p, err, warn.String())
	}
}

func TestValidate(t *testing.T) {
	bad := map[string]string{
		"RPM": "x", "PLATFORM": "amd64", "DOCKER_MEMORY": "0", "DOCKER_CPUS": "1.", "TART_CPUS": "0", "NOTIFY": "maybe",
		"MAX_COST": "$5", "SMALL_MODEL": "a b", "CACHE_VOLUMES": "gradle,foo", "RETRY_WAIT": "08", "BASE_BRANCH": "a b",
	}
	for k, v := range bad {
		s := New(nil)
		s.Set(k, v)
		if err := s.Validate(); err == nil || !strings.Contains(err.Error(), k) {
			t.Errorf("%s=%q must be rejected, got %v", k, v, err)
		}
	}
	s := New(nil)
	s.Set("NOTIFY", "Yes")
	s.Set("KEEP_AWAKE", "OFF")
	s.Set("PLATFORM", "linux/arm64")
	s.Set("DOCKER_MEMORY", "4096m")
	s.Set("MAX_COST", "2.50")
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	if s.Get("NOTIFY") != "1" || s.Get("KEEP_AWAKE") != "0" {
		t.Errorf("booleans must normalise: %q %q", s.Get("NOTIFY"), s.Get("KEEP_AWAKE"))
	}
	if err := New(nil).Validate(); err != nil {
		t.Fatalf("the defaults must be valid: %v", err)
	}
}

// The defaults must equal the ones run.sh assigns, as docs/INVENTORY.md lists them.
func TestDefaultsMatchInventory(t *testing.T) {
	b, err := os.ReadFile("../../docs/INVENTORY.md")
	if err != nil {
		t.Skip("docs/INVENTORY.md not found")
	}
	re := regexp.MustCompile("(?m)^- `([A-Z_]+)` = `(.*)`$")
	env := regexp.MustCompile(`^"\$\{[A-Z_]+:-(.*)\}"$`)
	s := New(nil)
	n := 0
	for _, m := range re.FindAllStringSubmatch(string(b), -1) {
		k, raw := m[1], m[2]
		if !IsKey(k) || raw == "(none)" {
			continue
		}
		raw = strings.Fields(raw + " ")[0] // "0 RPD=0 TPM=0": the first assignment is this key's
		if raw == `""` {
			raw = ""
		}
		if e := env.FindStringSubmatch(raw); e != nil {
			raw = e[1]
		}
		if got := s.Get(k); got != raw {
			t.Errorf("%s: Go default %q, run.sh default %q", k, got, raw)
		}
		n++
	}
	if n < len(Keys)-6 {
		t.Fatalf("only %d of %d defaults compared", n, len(Keys))
	}
}

func TestOptionLikeValuesAreRejected(t *testing.T) {
	for _, kv := range [][2]string{{"IMAGE", "--privileged"}, {"MODEL", "-x"}, {"BASE_BRANCH", "-f"}} {
		s := New(func(string) string { return "" })
		s.Set(kv[0], kv[1])
		if err := s.Validate(); err == nil {
			t.Errorf("%s=%s was accepted", kv[0], kv[1])
		}
	}
}

func TestNumberBounds(t *testing.T) {
	cases := []struct {
		k, v string
		ok   bool
	}{{"TIMEOUT_MIN", "1000000", true}, {"TIMEOUT_MIN", "1000001", false}, {"RETRY_WAIT", "1000001", false},
		{"TPD", "1000000000", true}, {"MAX_ITEM_TOKENS", "5000000000", true}, {"TPD", "1000000000000000", false}}
	for _, c := range cases {
		s := New(func(string) string { return "" })
		s.Set(c.k, c.v)
		if err := s.Validate(); (err == nil) != c.ok {
			t.Errorf("%s=%s: err=%v want ok=%v", c.k, c.v, err, c.ok)
		}
	}
}

func TestLoopRepeatOneAndProfileWhitespace(t *testing.T) {
	s := New(nil)
	s.Set("LOOP_REPEAT", "1")
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), "LOOP_REPEAT") {
		t.Errorf("LOOP_REPEAT=1 must be rejected, got %v", err)
	}
	s.Set("LOOP_REPEAT", "0")
	if err := s.Validate(); err != nil {
		t.Errorf("0 must stay valid: %v", err)
	}
	dir := project(t, map[string]string{".agentloop": "version=1\nprofile=p\n", "profiles/p.env": "MODEL= foo/bar \r\n"})
	s = New(nil)
	if _, _, err := s.ApplyProfile(dir, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if s.Get("MODEL") != "foo/bar" {
		t.Errorf("MODEL = %q", s.Get("MODEL"))
	}
}
