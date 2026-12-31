// Command agentloop is the host side of agentloop, ported from template/run.sh.
// main only parses the command line and dispatches; the work lives in internal/.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/yildirimarda/agentloop/internal/config"
)

// version is stamped by the release build (-ldflags "-X main.version=...").
var version = "dev"

// modes lists what this binary implements. The bash shim hands a mode over only
// when it is listed here (docs/GO-MIGRATION.md, rule 3).
var modes = []string{"--save"}

const usage = `agentloop (Go port, in progress)

  agentloop --version        print the version
  agentloop --capabilities   list the modes this binary implements, one per line
  agentloop --handles ARGS   exit 0 when this binary serves exactly that command line

Everything else still runs through ./run.sh.
`

// handles says whether this binary serves exactly this command line. The shim in
// run.sh asks first and keeps anything else, malformed input included, on the bash
// code, so error messages stay where they are until the port is complete.
func handles(args []string) bool {
	_, ok := config.ParseSaveArgs(args)
	return ok
}

func run(args []string, out, errw io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(errw, usage)
		return 2
	}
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
	case "--help", "-h":
		fmt.Fprint(out, usage)
		return 0
	}
	if kvs, ok := config.ParseSaveArgs(args); ok {
		if err := config.Save(".", kvs, out); err != nil {
			fmt.Fprintf(errw, "error: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(errw, "agentloop: %s is not implemented in the Go port yet; use ./run.sh\n", args[0])
	return 2
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
