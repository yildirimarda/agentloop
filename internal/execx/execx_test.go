package execx

import (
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
