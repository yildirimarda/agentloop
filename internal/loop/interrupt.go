package loop

import (
	"errors"
	"sync/atomic"
)

// ErrInterrupted is what a flow unwinds with after Ctrl+C or a termination signal. The signal handler only
// stops the containers and sets the flag; the main goroutine, at its next wait or session, unwinds to
// Dispatch, which turns it into exit code 130, and the deferred cleanup in the caller keeps the work branch.
// (A handler that did git work itself would race with the flow that is still running.)
var ErrInterrupted = errors.New("interrupted")

var interrupted atomic.Bool

// Interrupt records that the run was asked to stop.
func Interrupt() { interrupted.Store(true) }

// Interrupted reports whether it was.
func Interrupted() bool { return interrupted.Load() }

// CheckInterrupt unwinds the flow when the run was asked to stop. Call it from the main goroutine only.
func CheckInterrupt() {
	if interrupted.Load() {
		panic(ErrInterrupted)
	}
}
