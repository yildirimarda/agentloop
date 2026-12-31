package main

import (
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/yildirimarda/agentloop/internal/cli"
	"github.com/yildirimarda/agentloop/internal/config"
	"github.com/yildirimarda/agentloop/internal/doctor"
	"github.com/yildirimarda/agentloop/internal/execx"
	"github.com/yildirimarda/agentloop/internal/gitx"
	"github.com/yildirimarda/agentloop/internal/secrets"
)

// runHostModes serves --doctor, --build and --selftest: checks and builds on the host, no loop.
func runHostModes(o *cli.Options, s *config.Settings, profile string, fromStamp bool, out, errw io.Writer) int {
	runner := execx.OS{}
	dir, _ := filepath.Abs(".")
	sleeper := func(d time.Duration) {
		runner.Run(execx.Cmd{Name: "sleep", Args: []string{strconv.Itoa(int(math.Ceil(d.Seconds())))}})
	}
	switch o.Mode {
	case "build":
		rc, err := doctor.Build(runner, runner, out, dir, s.Get("IMAGE"), s.Get("PLATFORM"), s.Get("DOCKER_MEMORY"))
		if err != nil {
			fmt.Fprintf(errw, "error: %v\n", err)
			return 1
		}
		return rc
	case "selftest":
		st := &doctor.Selftest{Run: runner, Stream: runner, Out: out, Dir: dir, Memory: s.Get("DOCKER_MEMORY"), Xcode: o.SelftestXcode, Emulator: o.SelftestEmulator,
			KVM: os.Getenv("SELFTEST_KVM"), Sleep: sleeper}
		rc, err := st.Main(o.SelftestName)
		if err != nil {
			fmt.Fprintf(errw, "error: %v\n", err)
			return 1
		}
		return rc
	}
	repo := &gitx.Repo{Run: runner, Dir: dir}
	base := s.Get("BASE_BRANCH")
	if base == "" {
		base = repo.DetectBaseBranch()
	}
	d := &doctor.Doctor{S: s, Run: runner, Out: out, Dir: dir, Store: &secrets.Store{Run: runner, Getenv: os.Getenv}, Base: base, Profile: profile, FromStamp: fromStamp, Ledger: "logs/.rate-usage"}
	return d.Main()
}
