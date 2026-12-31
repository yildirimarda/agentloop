// Command agentloop is the host side of agentloop, ported from template/run.sh.
// main only parses the command line and dispatches; the work lives in internal/.
package main

import (
	"fmt"
	"io"
	"os"
)

// version is stamped by the release build (-ldflags "-X main.version=...").
var version = "dev"

// modes lists what this binary implements. The bash shim hands a mode over only
// when it is listed here (docs/GO-MIGRATION.md, rule 3).
var modes = []string{}

const usage = `agentloop (Go port, in progress)

  agentloop --version        print the version
  agentloop --capabilities   list the modes this binary implements, one per line

Everything else still runs through ./run.sh.
`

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
	case "--help", "-h":
		fmt.Fprint(out, usage)
		return 0
	}
	fmt.Fprintf(errw, "agentloop: %s is not implemented in the Go port yet; use ./run.sh\n", args[0])
	return 2
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
