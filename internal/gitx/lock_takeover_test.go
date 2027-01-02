package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func lockEnv() (func(string) string, func(k, v string), func(string)) {
	env := map[string]string{}
	return func(k string) string { return env[k] }, func(k, v string) { env[k] = v }, func(string) {}
}

// a pid that is certainly gone: a child that has exited and been reaped
func deadPid(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Skip("cannot start a child process")
	}
	return cmd.Process.Pid
}

func writeLock(t *testing.T, gd, pid string) string {
	t.Helper()
	dir := filepath.Join(gd, "agentloop.lock")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pid"), []byte(pid+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLockStaleDeadPidIsTakenOver(t *testing.T) {
	gd := t.TempDir()
	dead := deadPid(t)
	writeLock(t, gd, strconv.Itoa(dead))
	get, set, _ := lockEnv()
	var notes []string
	me := os.Getpid()
	l, err := Acquire(gd, me, get, set, func(s string) { notes = append(notes, s) })
	if err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "pid "+strconv.Itoa(dead)) {
		t.Fatalf("take-over notice: %v", notes)
	}
	if got := strings.TrimSpace(readPid(filepath.Join(gd, "agentloop.lock"))); got != strconv.Itoa(me) {
		t.Fatalf("lock now owned by %q", got)
	}
	l.Release()
	if _, e := os.Stat(filepath.Join(gd, "agentloop.lock")); e == nil {
		t.Fatal("release must remove the lock")
	}
	leftovers, _ := filepath.Glob(filepath.Join(gd, "agentloop.lock.*"))
	if len(leftovers) != 0 {
		t.Fatalf("stale/new directories left behind: %v", leftovers)
	}
}

func TestLockLivePidIsRefusedAndUntouched(t *testing.T) {
	gd := t.TempDir()
	live := os.Getpid()
	dir := writeLock(t, gd, strconv.Itoa(live))
	get, set, info := lockEnv()
	l, err := Acquire(gd, live+1, get, set, info)
	if err == nil || l != nil || !strings.Contains(err.Error(), "pid "+strconv.Itoa(live)) {
		t.Fatalf("%v %v", l, err)
	}
	if got := strings.TrimSpace(readPid(dir)); got != strconv.Itoa(live) {
		t.Fatalf("a refused taker changed the lock: %q", got)
	}
}

func TestLockConcurrentTakeoverHasOneWinner(t *testing.T) {
	gd := t.TempDir()
	writeLock(t, gd, strconv.Itoa(deadPid(t)))
	const n = 8
	var (
		wg       sync.WaitGroup
		start    = make(chan struct{})
		mu       sync.Mutex
		wins     []*Lock
		failures int
	)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			get, set, info := lockEnv() // no shared owner variable: every taker is a separate run
			<-start
			// the takers share this process, so they are all "alive"; distinct pids in the file tell them apart
			l, err := Acquire(gd, os.Getpid(), get, set, info)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				wins = append(wins, l)
			} else {
				failures++
			}
		}(i)
	}
	close(start)
	wg.Wait()
	// Every taker uses this process's pid, so once one has won the others see a live owner and are
	// refused: exactly one winner either way.
	if len(wins) != 1 || failures != n-1 {
		t.Fatalf("winners=%d failures=%d, want 1 and %d", len(wins), failures, n-1)
	}
	if got := strings.TrimSpace(readPid(filepath.Join(gd, "agentloop.lock"))); got != strconv.Itoa(os.Getpid()) {
		t.Fatalf("lock owner %q", got)
	}
	wins[0].Release()
}
