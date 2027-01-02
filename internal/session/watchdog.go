package session

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/yildirimarda/agentloop/internal/engine"
	"github.com/yildirimarda/agentloop/internal/execx"
)

// Watchdog guards one agent session. It kills the session container when the log has been silent
// for StallMin minutes (a hung API call — the 504 stalls that otherwise burn hours), when with
// MaxItemTokens set the item's tokens (earlier sessions of the item plus this one's log so far)
// pass the cap, or when the session repeats one tool call LoopRepeat times in a row. Each writes
// its reason to the flag file. Total session length is deliberately not limited here; TIMEOUT_MIN
// covers the merge wait.
type Watchdog struct {
	Run                                 execx.Runner
	Name, Log, Flag                     string
	StallMin, MaxItemTokens, LoopRepeat int
	ItemTokens                          int // tokens of the item's earlier sessions
	Now                                 func() time.Time
	Interval                            time.Duration // 30 s; tests shorten it
	Sleep                               func(time.Duration)

	off  int64       // how much of the log was read already
	tail engine.Tail // what it said so far
}

func (w *Watchdog) now() time.Time {
	if w.Now != nil {
		return w.Now()
	}
	return time.Now()
}

func (w *Watchdog) kill(reason string) {
	_ = os.WriteFile(w.Flag, []byte(reason+"\n"), 0o644)
	if !w.Run.Run(execx.Cmd{Name: "docker", Args: []string{"kill", w.Name}}).OK() {
		_ = os.Remove(w.Flag) // the container was already gone (it finished between the check and the kill): not a watchdog stop
	}
}

// Step is one round of checks; it reports whether the session was killed.
func (w *Watchdog) Step() bool {
	if !w.Run.Run(execx.Cmd{Name: "docker", Args: []string{"inspect", "-f", "{{.State.Running}}", w.Name}}).OK() {
		return false
	}
	now := w.now()
	m := now
	if st, err := os.Stat(w.Log); err == nil {
		m = st.ModTime()
	}
	if w.StallMin > 0 && now.Sub(m) > time.Duration(w.StallMin)*time.Minute && int(now.Unix()-m.Unix()) > w.StallMin*60 {
		w.kill(fmt.Sprintf("no output for %dm — model/API looks hung (--stall-timeout)", w.StallMin))
		return true
	}
	if w.MaxItemTokens > 0 || w.LoopRepeat > 0 {
		w.readNew()
	}
	if w.MaxItemTokens > 0 {
		tok := w.ItemTokens + w.tail.Tokens()
		if tok > w.MaxItemTokens {
			w.kill(fmt.Sprintf("item token cap reached: %d tokens used, over MAX_ITEM_TOKENS=%d", tok, w.MaxItemTokens))
			return true
		}
	}
	if w.LoopRepeat > 0 {
		if n, call := w.tail.Repeat(); n >= w.LoopRepeat {
			w.kill(fmt.Sprintf("loop detected: the same tool call %d times in a row (%s) — LOOP_REPEAT=%d", n, call, w.LoopRepeat))
			return true
		}
	}
	return false
}

// Loop runs Step every interval until it kills the session or done is closed.
func (w *Watchdog) Loop(done <-chan struct{}) {
	iv := w.Interval
	if iv == 0 {
		iv = 30 * time.Second
	}
	sleep := w.Sleep
	if sleep == nil {
		sleep = time.Sleep
	}
	for {
		woke := make(chan struct{})
		go func() { sleep(iv); close(woke) }() // an external sleep cannot be interrupted: stop waiting for it instead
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
		if w.Step() {
			return
		}
	}
}

// readNew feeds the tail with what the transcript gained since the last step.
func (w *Watchdog) readNew() {
	f, err := os.Open(w.Log)
	if err != nil {
		return
	}
	defer f.Close()
	if _, err := f.Seek(w.off, 0); err != nil {
		return
	}
	b, _ := io.ReadAll(f)
	w.off += int64(len(b))
	w.tail.Feed(string(b))
}
