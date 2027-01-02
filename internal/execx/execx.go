// Package execx runs external programs (docker, git, gh, the engines) behind a
// small interface, so every other package can be tested with an in-memory fake
// and the real runner is the only place that touches os/exec.
package execx

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// Cmd is one invocation.
type Cmd struct {
	Name    string
	Args    []string
	Dir     string
	Env     []string // extra KEY=VALUE entries on top of the current environment
	Stdin   io.Reader
	Timeout time.Duration // 0 = none; the whole process group is killed when it passes
	Stderr  io.Writer     // Stream only: where the program's stderr goes (nil = discarded)
	Merge   bool          // Run only: stderr goes into Stdout, interleaved (2>&1)
}

// Result is what a finished command left behind. Code is -1 when the program could
// not be started or was killed by the timeout (Err says which).
type Result struct {
	Stdout, Stderr string
	Code           int
	Err            error
}

// OK reports a zero exit code.
func (r Result) OK() bool { return r.Err == nil && r.Code == 0 }

// Runner runs commands.
type Runner interface {
	Run(Cmd) Result
}

// OS is the real runner.
type OS struct{}

// ErrTimeout is the Err of a command killed for running too long.
var ErrTimeout = errors.New("command timed out")

// Run starts the program in its own process group, so a timeout (or the caller's
// cancel) takes the children with it, and waits for it.
func (OS) Run(c Cmd) Result {
	ctx := context.Background()
	if c.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}
	cmd := exec.Command(c.Name, c.Args...)
	cmd.Dir = c.Dir
	cmd.Env = append(os.Environ(), c.Env...)
	cmd.Stdin = c.Stdin
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if c.Merge {
		cmd.Stderr = &out
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 5 * time.Second // a grandchild that keeps the pipes open must not hang the wait
	if err := cmd.Start(); err != nil {
		return Result{Code: -1, Err: err}
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return finish(out.String(), errb.String(), err, nil)
	case <-ctx.Done():
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
		return Result{Stdout: out.String(), Stderr: errb.String(), Code: -1, Err: ErrTimeout}
	}
}

func finish(out, errb string, err, forced error) Result {
	r := Result{Stdout: out, Stderr: errb}
	var ee *exec.ExitError
	switch {
	case err == nil:
	case errors.Is(err, exec.ErrWaitDelay): // the command exited 0; a background child still held a pipe
	case errors.As(err, &ee):
		r.Code = ee.ExitCode()
	default:
		r.Code, r.Err = -1, err
	}
	if forced != nil {
		r.Err = forced
	}
	return r
}

// Streamer runs a command and hands its standard output over line by line while it runs (the
// engines print one JSON event per line, and the loop shows them as they come).
type Streamer interface {
	Stream(c Cmd, line func(string)) Result
}

// Stream runs the program in its own process group and calls line for every line of its output.
// The returned Result has no Stdout: the lines went to the callback.
func (OS) Stream(c Cmd, line func(string)) Result {
	cmd := exec.Command(c.Name, c.Args...)
	cmd.Dir = c.Dir
	cmd.Env = append(os.Environ(), c.Env...)
	cmd.Stdin = c.Stdin
	cmd.Stderr = c.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = 5 * time.Second
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		return Result{Code: -1, Err: err}
	}
	if err := cmd.Start(); err != nil {
		return Result{Code: -1, Err: err}
	}
	var timedOut atomic.Bool
	if c.Timeout > 0 {
		t := time.AfterFunc(c.Timeout, func() {
			timedOut.Store(true)
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			_ = pipe.Close() // a descendant outside the group may hold the pipe open
		})
		defer t.Stop()
	}
	rd := bufio.NewReaderSize(pipe, 1<<20)
	for {
		l, rerr := readCapped(rd, maxLine)
		if l != "" {
			line(strings.TrimSuffix(l, "\n"))
		}
		if rerr != nil {
			break
		}
	}
	err = cmd.Wait()
	if timedOut.Load() {
		return Result{Code: -1, Err: ErrTimeout}
	}
	return finish("", "", err, nil)
}

// Fake records calls and answers them from a handler; it is the test double of every package.
type Fake struct {
	mu      sync.Mutex
	Calls   []Cmd
	Handler func(Cmd) Result // nil answers every call with exit code 0 and no output
}

// Run records the call and returns the handler's answer.
func (f *Fake) Run(c Cmd) Result {
	f.mu.Lock()
	f.Calls = append(f.Calls, c)
	h := f.Handler
	f.mu.Unlock()
	if h == nil {
		return Result{}
	}
	return h(c)
}

// Lines returns each recorded call as one string: the program and its arguments joined by spaces.
func (f *Fake) Lines() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, c := range f.Calls {
		s := c.Name
		for _, a := range c.Args {
			s += " " + a
		}
		out = append(out, s)
	}
	return out
}

// Stream records the call like Run and emits the handler's Stdout line by line.
func (f *Fake) Stream(c Cmd, line func(string)) Result {
	r := f.Run(c)
	if r.Stdout != "" {
		for _, l := range strings.Split(strings.TrimSuffix(r.Stdout, "\n"), "\n") {
			line(l)
		}
	}
	r.Stdout = ""
	return r
}

// maxLine is the longest line Stream hands over whole; the rest of a longer one is dropped, so an engine
// that prints endlessly without a newline cannot exhaust the memory of the loop.
const maxLine = 8 << 20

// readCapped reads up to and including the next newline, keeping at most max bytes of it.
func readCapped(rd *bufio.Reader, max int) (string, error) {
	var buf []byte
	for {
		frag, err := rd.ReadSlice('\n')
		if len(buf) < max {
			room := max - len(buf)
			if len(frag) > room {
				frag = frag[:room]
			}
			buf = append(buf, frag...)
		}
		if err != bufio.ErrBufferFull {
			return string(buf), err
		}
	}
}

// TrustedGitEnv makes the host's own git calls ignore what a session could have planted in .git/config
// (the container may write it): hooks come from .git/hooks only (mounted read-only for the agent) and no
// fsmonitor command runs. Needs git 2.31; older versions ignore the variables.
func TrustedGitEnv(dir string) []string {
	// entries the caller already exports (safe.directory, url.insteadOf) stay: ours are numbered after them
	n, _ := strconv.Atoi(os.Getenv("GIT_CONFIG_COUNT"))
	env := []string{}
	add := func(k, v string) {
		env = append(env, "GIT_CONFIG_KEY_"+strconv.Itoa(n)+"="+k, "GIT_CONFIG_VALUE_"+strconv.Itoa(n)+"="+v)
		n++
	}
	if st, err := os.Stat(dir + "/.git/hooks"); err == nil && st.IsDir() { // a worktree or submodule has no such directory
		add("core.hooksPath", dir+"/.git/hooks")
	}
	add("core.fsmonitor", "false")
	// replace refs (.git/refs/replace, writable by a session) must not change what the host's git shows
	return append(env, "GIT_NO_REPLACE_OBJECTS=1", "GIT_CONFIG_COUNT="+strconv.Itoa(n))
}
