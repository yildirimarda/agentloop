package execx

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A hook planted through the repo's own config (core.hooksPath) must not run: the host forces .git/hooks.
func TestTrustedGitEnvIgnoresAPlantedHooksPath(t *testing.T) {
	dir := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	git("-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "a")
	marker := filepath.Join(dir, "marker")
	evil := filepath.Join(dir, "evil")
	os.MkdirAll(evil, 0o755)
	os.WriteFile(filepath.Join(evil, "post-checkout"), []byte("#!/bin/sh\ntouch '"+marker+"'\n"), 0o755)
	git("config", "core.hooksPath", "evil")

	// control: without the trusted env the planted hook does run (else the test proves nothing)
	ctl := exec.Command("git", "-C", dir, "checkout", "-q", "-b", "ctl")
	ctl.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	ctl.Run()
	if _, err := os.Stat(marker); err != nil {
		t.Skip("this git does not run the planted hook at all")
	}
	os.Remove(marker)

	res := OS{}.Run(Cmd{Name: "git", Args: []string{"checkout", "-q", "-b", "trusted"}, Dir: dir,
		Env: append([]string{"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null"}, TrustedGitEnv(dir)...)})
	if !res.OK() {
		t.Fatalf("%+v", res)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("the planted hook ran")
	}
}

func TestTrustedGitEnvIgnoresReplaceObjects(t *testing.T) {
	for _, e := range TrustedGitEnv(t.TempDir()) {
		if e == "GIT_NO_REPLACE_OBJECTS=1" {
			return
		}
	}
	t.Fatal("GIT_NO_REPLACE_OBJECTS=1 is not set")
}
