package gitx

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestLock(t *testing.T) {
	gd := t.TempDir()
	env := map[string]string{}
	get := func(k string) string { return env[k] }
	set := func(k, v string) { env[k] = v }
	var info []string
	note := func(s string) { info = append(info, s) }
	me := os.Getpid()

	l, err := Acquire(gd, me, get, set, note)
	if err != nil || env[OwnerEnv] != strconv.Itoa(me) {
		t.Fatalf("%v %v", err, env)
	}
	// a second run, not a child, is refused and leaves the lock alone
	if _, err := Acquire(gd, me+1, func(string) string { return "" }, set, note); err == nil || !strings.HasPrefix(err.Error(), "another run is already working in this directory (pid "+strconv.Itoa(me)+")") {
		t.Fatalf("%v", err)
	}
	// a child that inherited the owner variable passes and must not release the parent's lock
	child, err := Acquire(gd, me+2, get, set, note)
	if err != nil {
		t.Fatal(err)
	}
	child.Release()
	if _, e := os.Stat(filepath.Join(gd, "agentloop.lock")); e != nil {
		t.Fatal("a child's release removed the parent's lock")
	}
	l.Release()
	if _, e := os.Stat(filepath.Join(gd, "agentloop.lock")); e == nil {
		t.Fatal("the owner's release must remove the lock")
	}
	// a stale lock (its owner is gone) is taken over
	os.Mkdir(filepath.Join(gd, "agentloop.lock"), 0o755)
	os.WriteFile(filepath.Join(gd, "agentloop.lock", "pid"), []byte("999999\n"), 0o644)
	delete(env, OwnerEnv)
	l2, err := Acquire(gd, me, get, set, note)
	if err != nil || len(info) != 1 || info[0] != "taking over a lock left by a run that is gone (pid 999999)" {
		t.Fatalf("%v %v", err, info)
	}
	l2.Release()
	// no repository, no lock
	if l3, err := Acquire("", me, get, set, note); err != nil || l3 == nil {
		t.Fatal("outside a repository there is nothing to lock")
	}
}
