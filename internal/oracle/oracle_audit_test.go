package oracle

import (
	"runtime"
	"testing"
)

// fakeTB records what Skip does; Fatalf/Skip end the goroutine like the real ones.
type fakeTB struct {
	testing.TB
	fatal, skipped bool
}

func (f *fakeTB) Helper()               {}
func (f *fakeTB) Fatalf(string, ...any) { f.fatal = true; runtime.Goexit() }
func (f *fakeTB) Skip(...any)           { f.skipped = true; runtime.Goexit() }

func run(f *fakeTB) {
	done := make(chan struct{})
	go func() { defer close(done); Skip(f, "no oracle") }()
	<-done
}

func TestSkipFailsWhenTheOracleIsRequired(t *testing.T) {
	t.Setenv("REQUIRE_ORACLE", "1")
	f := &fakeTB{}
	run(f)
	if !f.fatal || f.skipped {
		t.Fatalf("fatal %v skipped %v", f.fatal, f.skipped)
	}
}

func TestSkipSkipsWithoutRequirement(t *testing.T) {
	t.Setenv("REQUIRE_ORACLE", "")
	f := &fakeTB{}
	run(f)
	if f.fatal || !f.skipped {
		t.Fatalf("fatal %v skipped %v", f.fatal, f.skipped)
	}
}
