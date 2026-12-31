package gitx

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// OwnerEnv names the environment variable by which a child run (--watch-issues starts
// "--issue N" runs) recognises the lock its parent holds.
const OwnerEnv = "AGENTLOOP_LOCK_OWNER"

// Lock is the one-run-per-working-tree lock: a directory inside the git dir (mkdir is atomic, so
// there is no check-then-create race) holding the owner's pid, so a lock left behind by a killed
// run is recognised and taken over.
type Lock struct {
	dir string
	pid int
}

func alive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

// Acquire takes the lock of the working tree at repoDir. gitDir is the path of its git directory
// (git rev-parse --git-dir; "" means the directory is not a repository and nothing is locked).
// getenv/setenv carry OwnerEnv. info receives the take-over notice.
func Acquire(gitDir string, pid int, getenv func(string) string, setenv func(k, v string), info func(string)) (*Lock, error) {
	if gitDir == "" {
		return &Lock{}, nil
	}
	dir := filepath.Join(gitDir, "agentloop.lock")
	read := func() string { b, _ := os.ReadFile(filepath.Join(dir, "pid")); return strings.TrimSpace(string(b)) }
	if owner := getenv(OwnerEnv); owner != "" && read() == owner {
		return &Lock{}, nil // a child of the run that holds it
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		held := read()
		for i := 0; held == "" && i < 20; i++ { // the owner is between mkdir and writing its pid
			time.Sleep(50 * time.Millisecond)
			held = read()
		}
		if p, e := strconv.Atoi(held); e == nil && alive(p) {
			return nil, fmt.Errorf("another run is already working in this directory (pid %d). Wait for it, stop it with ./run.sh --stop, or use a second clone.", p)
		}
		if held == "" {
			held = "unknown"
		}
		info(fmt.Sprintf("taking over a lock left by a run that is gone (pid %s)", held))
		// Rename the stale lock away (atomic) instead of deleting it: of two runs taking over at once only
		// one rename succeeds, and a lock that turns out to be someone's fresh one is put back.
		stale := fmt.Sprintf("%s.stale.%d", dir, pid)
		if err := os.Rename(dir, stale); err == nil {
			if now, e := strconv.Atoi(strings.TrimSpace(readPid(stale))); e == nil && strconv.Itoa(now) != held && alive(now) {
				_ = os.Rename(stale, dir)
				return nil, fmt.Errorf("another run is already working in this directory (pid %d). Wait for it, stop it with ./run.sh --stop, or use a second clone.", now)
			}
			_ = os.RemoveAll(stale)
		}
		// a directory that already holds its pid, renamed into place: rename onto a non-empty directory
		// fails, so of two runs taking over at once exactly one wins
		mine := fmt.Sprintf("%s.new.%d", dir, pid)
		_ = os.RemoveAll(mine)
		if err := os.Mkdir(mine, 0o755); err != nil {
			return nil, fmt.Errorf("could not take the run lock in %s", gitDir)
		}
		_ = os.WriteFile(filepath.Join(mine, "pid"), []byte(strconv.Itoa(pid)+"\n"), 0o644)
		if err := os.Rename(mine, dir); err != nil {
			_ = os.RemoveAll(mine)
			return nil, fmt.Errorf("another run is already working in this directory. Wait for it, stop it with ./run.sh --stop, or use a second clone.")
		}
	}
	_ = os.WriteFile(filepath.Join(dir, "pid"), []byte(strconv.Itoa(pid)+"\n"), 0o644)
	setenv(OwnerEnv, strconv.Itoa(pid))
	return &Lock{dir: dir, pid: pid}, nil
}

func readPid(dir string) string { b, _ := os.ReadFile(filepath.Join(dir, "pid")); return string(b) }

// Release removes the lock if this process still owns it.
func (l *Lock) Release() {
	if l == nil || l.dir == "" {
		return
	}
	if b, _ := os.ReadFile(filepath.Join(l.dir, "pid")); strings.TrimSpace(string(b)) == strconv.Itoa(l.pid) {
		_ = os.RemoveAll(l.dir)
	}
	l.dir = ""
}
