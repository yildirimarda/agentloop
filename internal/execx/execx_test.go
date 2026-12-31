package execx

import (
	"bufio"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestOSRunCapturesOutputAndCode(t *testing.T) {
	r := OS{}.Run(Cmd{Name: "sh", Args: []string{"-c", "echo out; echo err >&2; exit 3"}})
	if r.Stdout != "out\n" || r.Stderr != "err\n" || r.Code != 3 || r.Err != nil || r.OK() {
		t.Fatalf("%+v", r)
	}
	if r := (OS{}).Run(Cmd{Name: "true"}); !r.OK() {
		t.Fatalf("%+v", r)
	}
}

func TestOSRunEnvDirStdin(t *testing.T) {
	r := OS{}.Run(Cmd{Name: "sh", Args: []string{"-c", "echo $FOO; pwd; cat"}, Env: []string{"FOO=bar"}, Dir: "/", Stdin: strings.NewReader("in")})
	if r.Stdout != "bar\n/\nin" {
		t.Fatalf("%q", r.Stdout)
	}
}

func TestOSRunMissingProgram(t *testing.T) {
	r := OS{}.Run(Cmd{Name: "definitely-not-a-program"})
	if r.Code != -1 || r.Err == nil || r.OK() {
		t.Fatalf("%+v", r)
	}
}

func TestTimeoutKillsTheWholeGroup(t *testing.T) {
	start := time.Now()
	r := OS{}.Run(Cmd{Name: "sh", Args: []string{"-c", "sleep 30 & sleep 30"}, Timeout: 200 * time.Millisecond})
	if !errors.Is(r.Err, ErrTimeout) || r.Code != -1 {
		t.Fatalf("%+v", r)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("the timeout did not stop the children")
	}
}

func TestFake(t *testing.T) {
	f := &Fake{Handler: func(c Cmd) Result {
		if c.Name == "git" {
			return Result{Stdout: "main\n"}
		}
		return Result{Code: 1}
	}}
	if r := f.Run(Cmd{Name: "git", Args: []string{"branch"}}); r.Stdout != "main\n" {
		t.Fatal(r)
	}
	f.Run(Cmd{Name: "docker", Args: []string{"ps", "-a"}})
	if got := strings.Join(f.Lines(), "|"); got != "git branch|docker ps -a" {
		t.Fatalf("%q", got)
	}
}

func TestStreamDeliversLinesAsTheyComeAndTheExitCode(t *testing.T) {
	var got []string
	r := OS{}.Stream(Cmd{Name: "sh", Args: []string{"-c", "echo one; echo two; printf last; exit 4"}}, func(l string) { got = append(got, l) })
	if strings.Join(got, "|") != "one|two|last" || r.Code != 4 {
		t.Fatalf("%v %+v", got, r)
	}
	f := &Fake{Handler: func(Cmd) Result { return Result{Stdout: "a\nb\n", Code: 2} }}
	got = nil
	if r := f.Stream(Cmd{Name: "x"}, func(l string) { got = append(got, l) }); strings.Join(got, "|") != "a|b" || r.Code != 2 || len(f.Calls) != 1 {
		t.Fatalf("%v %+v", got, r)
	}
}

func TestReadCappedDropsTheRestOfAHugeLine(t *testing.T) {
	rd := bufio.NewReaderSize(strings.NewReader(strings.Repeat("x", 100)+"\nnext\n"), 16)
	l, err := readCapped(rd, 40)
	if err != nil || len(l) != 40 {
		t.Fatalf("len %d err %v", len(l), err)
	}
	l, err = readCapped(rd, 40)
	if err != nil || l != "next\n" {
		t.Fatalf("%q %v", l, err)
	}
}

func TestStreamHonoursTimeout(t *testing.T) {
	start := time.Now()
	r := OS{}.Stream(Cmd{Name: "sh", Args: []string{"-c", "echo a; sleep 30"}, Timeout: 300 * time.Millisecond}, func(string) {})
	if !errors.Is(r.Err, ErrTimeout) || time.Since(start) > 10*time.Second {
		t.Fatalf("%+v after %v", r, time.Since(start))
	}
}
