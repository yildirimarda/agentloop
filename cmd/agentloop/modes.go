package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/yildirimarda/agentloop/internal/cli"
	"github.com/yildirimarda/agentloop/internal/config"
	"github.com/yildirimarda/agentloop/internal/engine"
	"github.com/yildirimarda/agentloop/internal/plan"
)

// prepare does what run.sh does between its argument loop and its first mode:
// the profile defaults, then the validation of every value.
func prepare(o *cli.Options, s *config.Settings, errw io.Writer) (profile string, fromStamp bool, err error) {
	if !engine.Valid(s.Get("ENGINE")) {
		return "", false, fmt.Errorf("unknown engine: '%s' (use opencode, claude or codex)", s.Get("ENGINE"))
	}
	profile, fromStamp, err = s.ApplyProfile(".", errw)
	if err != nil {
		return "", false, err
	}
	if err := o.Validate(s); err != nil {
		return "", false, err
	}
	for _, k := range []string{"RPM", "RPD", "TPM", "TPD", "ITPM", "OTPM"} {
		if s.Get(k) != "0" {
			if _, err := exec.LookPath("jq"); err != nil {
				return "", false, fmt.Errorf("rate limits (RPM/RPD/TPM/TPD/ITPM/OTPM) need jq to read the engine's usage events — install jq or leave the limits at 0")
			}
			break
		}
	}
	return profile, fromStamp, nil
}

// dryRun is --next: what the loop would do, without doing it.
func dryRun(out io.Writer) error {
	p, err := plan.Load(plan.File)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%s not found. Bootstrap it:  ./run.sh --init \"<description>\"", plan.File)
		}
		return err
	}
	next, ok := p.Next(nil)
	if !ok {
		next = "<nothing left>"
	}
	fmt.Fprintf(out, "done:      %d\n", p.DoneCount())
	fmt.Fprintf(out, "remaining: %d\n", p.Remaining())
	fmt.Fprintf(out, "next:      %s\n", next)
	for _, d := range p.Pick("details", nil) {
		fmt.Fprintf(out, "           %s\n", d)
	}
	if p.DoneCount() == 0 && p.Remaining() == 0 {
		fmt.Fprintln(out)
		fmt.Fprintln(out, "note: no '- [ ]' items found. If PLAN.md uses another format")
		fmt.Fprintln(out, "(tables, prose, bare [x] lines), convert it:  ./run.sh --replan")
	}
	return nil
}
