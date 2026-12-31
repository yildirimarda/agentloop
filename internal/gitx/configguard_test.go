package gitx

import (
	"strings"
	"testing"
)

func TestRestoreConfigUndoesWhatASessionPlanted(t *testing.T) {
	r, dir, infos := newRepo(t)
	sh(t, dir, "git", "config", "--local", "alias.keep", "status")
	r.ConfigBaseline()
	// a session plants a clean filter, a changed alias and an ssh command
	sh(t, dir, "git", "config", "--local", "filter.x.clean", "touch /tmp/pwned")
	sh(t, dir, "git", "config", "--local", "alias.keep", "!evil")
	sh(t, dir, "git", "config", "--local", "core.sshCommand", "evil")
	sh(t, dir, "git", "config", "--local", "user.name", "harmless") // not risky: stays
	r.RestoreConfig()
	list := sh(t, dir, "git", "config", "--local", "--list")
	for _, bad := range []string{"filter.x.clean", "alias.keep=!evil", "core.sshcommand"} {
		if strings.Contains(strings.ToLower(list), bad) {
			t.Fatalf("%s survived:\n%s", bad, list)
		}
	}
	if !strings.Contains(list, "alias.keep=status") || !strings.Contains(list, "user.name=harmless") {
		t.Fatalf("baseline or harmless setting lost:\n%s", list)
	}
	if len(*infos) != 3 {
		t.Fatalf("%v", *infos)
	}
}
