//go:build linux

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/ledger"
	"github.com/Animus-OSC/argus-open/verifier/poc"
	"github.com/Animus-OSC/argus-open/verifier/receipt"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const resultVersion = "argus.cli/v1"

type build struct {
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Target   string   `json:"target"`
	Go       string   `json:"go"`
	Revision string   `json:"revision"`
	Modified *bool    `json:"modified"`
	Schemas  []string `json:"schemas"`
}

func thisBuild() build {
	b := build{Name: runner.ToolName, Version: runner.ToolVersion, Target: runtime.GOOS + "/" + runtime.GOARCH, Go: runtime.Version(), Revision: "unknown", Schemas: []string{
		resultVersion, catalog.ManifestVersion, catalog.Version, ledger.Version, seal.Version, seal.StatementVersion, receipt.Version, poc.Version, audit.PlanVersion, audit.ResultsVersion, "argus.crypto-assessment/v1",
	}}
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch s.Key {
			case "vcs.revision":
				b.Revision = s.Value
			case "vcs.modified":
				v := s.Value == "true"
				b.Modified = &v
			}
		}
	}
	return b
}

func (b build) describe(w io.Writer) {
	rev := b.Revision
	if b.Modified != nil && *b.Modified {
		rev += " (modified)"
	}
	fmt.Fprintf(w, "Target  %s, %s\nSource  %s\nFormats %s\n", b.Target, b.Go, rev, strings.Join(b.Schemas, ", "))
}

// result is independent of every signed document. Outcome describes a CLI
// operation. For instance verification can succeed with a FAILED verdict.
type result struct {
	Version   string            `json:"version"`
	Operation string            `json:"operation"`
	Build     build             `json:"build"`
	RunID     string            `json:"run_id,omitempty"`
	Outcome   string            `json:"outcome"`
	Reasons   []string          `json:"reason_codes"`
	Retry     string            `json:"retry"`
	Artifacts map[string]string `json:"artifacts"`
	Warnings  []string          `json:"warnings"`
	Exit      int               `json:"exit_code"`
	Data      any               `json:"data"`
}

type report struct {
	io.Writer
	result
}

type operation func(context.Context, *flag.FlagSet, []string, *report) (int, error)

func command(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	machine := len(args) > 0 && args[0] == "--json"
	if machine {
		args = args[1:]
	}
	if len(args) == 0 {
		args = []string{"--help"}
	}
	r := &report{Writer: stdout, result: result{Version: resultVersion, Operation: args[0], Build: thisBuild(),
		Outcome: "ok", Retry: "none", Reasons: []string{}, Warnings: []string{}, Artifacts: map[string]string{}}}
	if machine {
		r.Writer = io.Discard
	}
	commands := map[string]operation{"--help": info, "--version": info, "list": list, "check-env": checkEnv, "run": run, "poc": runPoC, "verify-seal": verifySeal, "ledger": writeLedger, "scan": scanFolder, "keygen": keygen, "serve": serve}
	var err error
	if do, ok := commands[r.Operation]; !ok {
		r.Operation = "unknown"
		r.Exit, err = 2, usageError("unknown command. See argus-verify --help.")
	} else if ctx.Err() != nil {
		r.Exit, err = 2, ctx.Err()
	} else {
		f := flag.NewFlagSet(r.Operation, flag.ContinueOnError)
		f.SetOutput(io.Discard)
		if machine && r.Operation == "serve" {
			r.Writer = stderr
		}
		r.Exit, err = do(ctx, f, args[1:], r)
	}
	if err != nil {
		fmt.Fprintln(stderr, "BLOCKED:", err)
		if r.Outcome == "ok" {
			r.Outcome, r.Retry = "refused", "correct_inputs"
			var usage usageError
			switch {
			case ctx.Err() != nil:
				r.Outcome, r.Retry = "interrupted", "inspect_attempt"
				r.Reasons = []string{"interrupted"}
			case errors.As(err, &usage):
				r.Reasons = []string{"invalid_arguments"}
			case errors.Is(err, ledger.ErrDifference):
				r.Outcome = "different"
				r.Reasons = []string{"ledger_difference"}
			case r.Operation == "verify-seal":
				r.Reasons = []string{"verification_refused"}
			default:
				r.Reasons = []string{"operation_refused"}
			}
		}
	}
	if machine {
		if err := json.NewEncoder(stdout).Encode(r.result); err != nil {
			fmt.Fprintln(stderr, "cannot write the command result:", err)
			return 2
		}
	}
	return r.Exit
}

type usageError string

func (e usageError) Error() string { return string(e) }

func info(_ context.Context, f *flag.FlagSet, args []string, out *report) (int, error) {
	details := f.Bool("details", false, "")
	if err := parse(f, args); err != nil {
		return 2, err
	}
	if f.Name() == "--help" {
		fmt.Fprint(out, overview)
		out.Data = map[string]string{"help": overview}
	}
	fmt.Fprintln(out, runner.ToolName, runner.ToolVersion)
	if *details || f.Name() == "--help" {
		out.Build.describe(out)
	}
	return 0, nil
}

func list(_ context.Context, f *flag.FlagSet, args []string, out *report) (int, error) {
	details := f.Bool("details", false, "")
	if err := parse(f, args); err != nil {
		return 2, err
	}
	m, err := catalog.Inventory()
	if err != nil {
		return 2, err
	}
	out.Data = m
	if *details {
		fmt.Fprintln(out, runner.ToolName, runner.ToolVersion)
		out.Build.describe(out)
		fmt.Fprintln(out, "Catalog", m.Digest)
	}
	for _, p := range m.Profiles {
		room := ""
		if p.Tasks > 0 {
			room = fmt.Sprintf(", %d processes", p.Tasks)
		}
		if !*details {
			fmt.Fprintf(out, "%-34s %s (%d checks, %d MB%s)\n", p.ID, p.Title, p.Checks, p.MemoryMiB, room)
			continue
		}
		level, tasks := p.Level, "undeclared"
		if level == "" {
			level = "n/a"
		}
		if p.Tasks > 0 {
			tasks = fmt.Sprint(p.Tasks)
		}
		fmt.Fprintf(out, "\n%s  %s\n  Revision %s\n  Commit %s\n", p.ID, p.Title, p.Revision, p.Commit)
		fmt.Fprintf(out, "  Runner %s, level %s, %d checks, %d MiB, tasks %s, %d s, %d jobs\n", p.Runner, level, p.Checks, p.MemoryMiB, tasks, p.WallSeconds, p.Jobs)
		fmt.Fprintf(out, "  Tools %v, CPU features %v\n", p.Tools, p.CPU)
		c := p.Coverage
		fmt.Fprintf(out, "  Planned headlines %d, direct %d, records %d, unformalized %d\n", c.Headlines, c.ByCheck, c.ByRecord, c.Unformalized)
	}
	return 0, nil
}
