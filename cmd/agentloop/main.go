// Command agentloop is the host side of agentloop, ported from tests/oracle/run-legacy.sh.
// main only parses the command line and dispatches; the work lives in internal/.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/yildirimarda/agentloop/internal/cli"
	"github.com/yildirimarda/agentloop/internal/config"
	"github.com/yildirimarda/agentloop/internal/coverage"
	"github.com/yildirimarda/agentloop/internal/history"
	"github.com/yildirimarda/agentloop/internal/plan"
	"github.com/yildirimarda/agentloop/internal/safefs"
	"github.com/yildirimarda/agentloop/internal/skills"
)

// version is stamped by the release build (-ldflags "-X main.version=...").
var version = "dev"

// modes lists what this binary implements, for humans and for the progress table
// of the test suite. The shim in run.sh relies on --handles, not on this list.
var modes = []string{"--help", "--save", "--next", "--stats", "--report", "--skills", "--coverage", "--task", "--issue", "--address-review", "--replan", "--init", "--lint-plan", "--github-setup", "--watch-issues", "--reindex", "--stop", "--doctor", "--build", "--selftest", "(plan loop)"}

// parse reads a run.sh command line against fresh settings (the environment and
// .agentloop.local are applied by the caller that needs them).
func parse(args []string, s *config.Settings) (*cli.Options, error) {
	o, err := cli.Parse(args, s, nil)
	if err != nil {
		return nil, err
	}
	return o, o.Finish()
}

// served says whether this binary implements what the parsed command line asks for.
func served(o *cli.Options) bool {
	return o.Help || len(o.SaveKVs) > 0 || o.Mode == "next" || o.Mode == "stats" || o.Mode == "report" || o.Mode == "skills" || o.Mode == "coverage" || o.Mode == "stop" || o.Mode == "doctor" || o.Mode == "build" || o.Mode == "selftest" || loopModes[o.Mode]
}

// handles says whether this binary serves exactly this command line. The shim in
// run.sh asks first and keeps anything else, malformed input included, on the bash
// code, so error messages stay where they are until the port is complete.
func handles(args []string) bool {
	o, err := parse(args, config.New(nil))
	return err == nil && served(o)
}

func run(args []string, out, errw io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "--version":
			fmt.Fprintf(out, "agentloop %s\n", version)
			return 0
		case "--capabilities":
			for _, m := range modes {
				fmt.Fprintln(out, m)
			}
			return 0
		case "--handles":
			if handles(args[1:]) {
				return 0
			}
			return 1
		}
	}
	s := config.New(os.Getenv)
	if err := s.LoadLocal(".", errw); err != nil {
		fmt.Fprintf(errw, "error: %v\n", err)
		return 1
	}
	o, err := parse(args, s)
	if err != nil {
		fmt.Fprintf(errw, "error: %v\n", err)
		return 1
	}
	switch {
	case o.Help:
		fmt.Fprint(out, cli.Usage)
		return 0
	case len(o.SaveKVs) > 0:
		if err := config.Save(".", o.SaveKVs, out); err != nil {
			fmt.Fprintf(errw, "error: %v\n", err)
			return 1
		}
		return 0
	}
	profile, fromStamp, err := prepare(o, s, errw)
	if err != nil {
		fmt.Fprintf(errw, "error: %v\n", err)
		return 1
	}
	if o.Mode == "next" {
		if err := dryRun(out); err != nil {
			fmt.Fprintf(errw, "error: %v\n", err)
			return 1
		}
		return 0
	}
	switch o.Mode {
	case "doctor", "build", "selftest":
		return runHostModes(o, s, profile, fromStamp, out, errw)
	case "stop":
		_ = os.MkdirAll("logs", 0o755)
		_ = safefs.WriteFile("logs/.stop-request", nil, 0o644)
		fmt.Fprintln(out, "stop requested: the run in this checkout ends after its current item")
		fmt.Fprintln(out, "(nothing running? the request is cleared when the next run starts)")
		return 0
	case "skills":
		return skills.Listing(out, skills.Dir)
	case "coverage":
		return coverage.Run(out, errw, coverage.Options{Spec: o.CoverageSpec, Plan: plan.File, Against: o.CoverageAgainst, Tests: o.CoverageTests})
	case "stats":
		history.Stats(out, history.File)
		return 0
	case "report":
		if err := history.Report(out, history.File, o.ReportHTML); err != nil {
			fmt.Fprintf(errw, "error: %v\n", err)
			return 1
		}
		return 0
	}
	if loopModes[o.Mode] {
		return runLoop(o, s, out, errw)
	}
	fmt.Fprintf(errw, "agentloop: mode %q is not implemented in the Go port yet; use ./run.sh\n", o.Mode)
	return 2
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
