//go:build linux

// Argus-verify runs reviewed checks of a pinned repository in a sandbox,
// compares them with the claims of its text and seals the result.
package main

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/pkg/audit"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/gateway"
	"github.com/Animus-OSC/argus-open/verifier/ledger"
	"github.com/Animus-OSC/argus-open/verifier/poc"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/scan"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const overview = `argus-verify runs reviewed checks of a pinned repository in a sandbox, compares
them with the claims of its text and seals the result.

  list         the profiles of this build
  run          --profile ID --repository DIR --output NEW_DIR
               [--key FILE] [--root DIR] [--tools DIR] [--scratch DIR] [--run-id ID]
  poc          --request FILE [--files DIR] --output NEW_DIR
               [the options of run, except --profile and --repository]
  verify-seal  --bundle DIR (--trust PUBLIC_KEY_FILE | --integrity-only)
  ledger       --bundles DIR --trust PUBLIC_KEY_FILE --output DIR [--check]
  scan         --dir DIR
  keygen       --private NEW_FILE --public NEW_FILE
  serve        --config FILE    the HTTP and MCP gateway, with payments by x402

run and poc exit with 0 for VERIFIED and VERIFIED_WITH_EXEMPTIONS, 1 for FAILED
and OVERCLAIMED, 2 for INCOMPLETE, ENVIRONMENT_MISSING and a refused request, 4
for a run with an unknown end. verify-seal exits with 0 only for a valid seal.
Run it as a user without privileges, inside a cgroup with a memory limit. The
sandbox is no boundary against hostile code: read a proof of concept first.
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := command(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func command(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "--version" {
		fmt.Fprintln(stdout, runner.ToolName, runner.ToolVersion)
		return 0
	}
	if len(args) == 0 || args[0] == "--help" {
		fmt.Fprint(stdout, overview)
		return 0
	}
	commands := map[string]func(context.Context, *flag.FlagSet, []string, io.Writer) (int, error){
		"list": list, "run": run, "poc": runPoC, "verify-seal": verifySeal, "ledger": writeLedger, "scan": scanFolder, "keygen": keygen, "serve": serve}
	do, ok := commands[args[0]]
	if !ok {
		fmt.Fprintln(stderr, "unknown command. See argus-verify --help.")
		return 2
	}
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	f.SetOutput(io.Discard)
	code, err := do(ctx, f, args[1:], stdout)
	if err != nil {
		fmt.Fprintln(stderr, "BLOCKED:", err)
	}
	return code
}

// parse refuses arguments without a name and options given twice.
func parse(f *flag.FlagSet, args []string, required ...string) error {
	seen := map[string]bool{}
	for _, a := range args {
		if name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "="); strings.HasPrefix(a, "-") {
			if seen[name] {
				return errors.New("an option was given twice")
			}
			seen[name] = true
		}
	}
	if f.Parse(args) != nil || f.NArg() != 0 {
		return errors.New("unknown option or argument. See argus-verify --help")
	}
	for _, name := range required {
		if f.Lookup(name).Value.String() == "" {
			return errors.New("--" + name + " is required")
		}
	}
	return nil
}

func list(_ context.Context, f *flag.FlagSet, args []string, stdout io.Writer) (int, error) {
	if err := parse(f, args); err != nil {
		return 2, err
	}
	ids, err := catalog.IDs()
	if err != nil {
		return 2, err
	}
	for _, id := range ids {
		p, _, err := catalog.Get(id)
		if err != nil {
			return 2, err
		}
		room := ""
		if p.Runner.Processes > 0 {
			room = fmt.Sprintf(", %d processes", p.Runner.Processes)
		}
		fmt.Fprintf(stdout, "%-34s %s (%d checks, %d MB%s)\n", id, p.Title, len(p.Stages), p.Runner.MemoryMB, room)
	}
	return 0, nil
}

// place holds the options that run and poc share.
type place struct {
	output, key, root, tools, scratch, name *string
}

func options(f *flag.FlagSet) place {
	return place{output: f.String("output", "", ""), key: f.String("key", "", ""), root: f.String("root", "/", ""), tools: f.String("tools", "", ""), scratch: f.String("scratch", "", ""), name: f.String("run-id", "", "")}
}

func (o place) config(what, repository string, stdout io.Writer) (runner.Config, error) {
	c := runner.Config{RunID: *o.name}
	for to, from := range map[*string]string{&c.Repository: repository, &c.Output: *o.output, &c.Root: *o.root, &c.Tools: *o.tools, &c.Scratch: *o.scratch} {
		if from != "" {
			full, err := filepath.Abs(from)
			if err != nil {
				return c, err
			}
			*to = full
		}
	}
	if c.Scratch == "" {
		c.Scratch = filepath.Dir(c.Output)
	}
	if c.RunID == "" {
		c.RunID = runID(what, time.Now())
	}
	var err error
	if *o.key == "" {
		_, c.Key, err = ed25519.GenerateKey(nil)
		fmt.Fprintln(stdout, "No --key was given: a one-time key seals this bundle, which shows its integrity and no signer.")
	} else {
		c.Key, err = seal.LoadKey(*o.key)
	}
	return c, err
}

func run(ctx context.Context, f *flag.FlagSet, args []string, stdout io.Writer) (int, error) {
	id, repository, o := f.String("profile", "", ""), f.String("repository", "", ""), options(f)
	if err := parse(f, args, "profile", "repository", "output"); err != nil {
		return 2, err
	}
	c, err := o.config(*id, *repository, stdout)
	if err != nil {
		return 2, err
	}
	out, err := runner.Run(ctx, *id, c)
	return finish(stdout, c, out, err)
}

func runPoC(ctx context.Context, f *flag.FlagSet, args []string, stdout io.Writer) (int, error) {
	request, files, o := f.String("request", "", ""), f.String("files", "", ""), options(f)
	if err := parse(f, args, "request", "output"); err != nil {
		return 2, err
	}
	raw, err := bounded(*request, 32<<20)
	if err != nil {
		return 2, err
	}
	r, err := poc.Decode(raw)
	if err == nil && *files != "" {
		if len(r.Files) > 0 {
			return 2, errors.New("the request holds files already")
		}
		err = r.ReadFolder(*files)
	}
	if err != nil {
		return 2, err
	}
	c, err := o.config("poc-"+r.Kind, "", stdout)
	if err != nil {
		return 2, err
	}
	out, err := poc.Run(ctx, r, c)
	return finish(stdout, c, out, err)
}

func finish(stdout io.Writer, c runner.Config, out runner.Outcome, err error) (int, error) {
	if err != nil {
		return 2, err
	}
	describe(stdout, out.Assessment)
	fmt.Fprintf(stdout, "\nBundle  %s\nSigner  %s\n", c.Output, out.Seal.Signature.KeyID)
	return exitCode(out.Assessment), nil
}

// runID names a run after its profile and the time.
func runID(profile string, now time.Time) string {
	name := strings.NewReplacer("/", "-", ".", "-").Replace(profile)
	return name[:min(len(name), 40)] + "-" + now.UTC().Format("20060102T150405Z")
}

func exitCode(a runner.Assessment) int {
	switch {
	case a.Verdict == gap.Verified || a.Verdict == gap.WithExemptions:
		return 0
	case a.Verdict == gap.Failed || a.Verdict == gap.Overclaimed:
		return 1
	case a.Audit == audit.Uncertain:
		return 4
	}
	return 2
}

func describe(w io.Writer, a runner.Assessment) {
	fmt.Fprintf(w, "%s  %s\n%s, commit %.12s, %.1f s on %s\n", a.Verdict, a.Profile, a.Title, a.Commit, a.Seconds, a.Processor)
	section := func(title string, n int) {
		if n > 0 {
			fmt.Fprintf(w, "\n%s\n", title)
		}
	}
	section("Reasons", len(a.Reasons))
	for _, r := range a.Reasons {
		fmt.Fprintln(w, "  -", r)
	}
	section("Claims (* headline)", len(a.Claims))
	for _, c := range a.Claims {
		mark := " "
		if c.Headline {
			mark = "*"
		}
		fmt.Fprintf(w, "  %s %-14s %-28s %s\n", mark, c.Status, c.ID, c.Detail)
	}
	section("Exemptions", len(a.Exemptions))
	for _, e := range a.Exemptions {
		told := "not disclosed by the note"
		if e.Disclosed {
			told = "disclosed"
		}
		fmt.Fprintf(w, "  - %s x%d, %s, %s: %s\n", e.Kind, e.Count, told, e.Where, e.Detail)
	}
	section("Checks", len(a.Checks))
	for _, c := range a.Checks {
		fmt.Fprintf(w, "  %-8s %-40s %4d s  %s\n", c.State, c.Name, c.Seconds, c.Detail)
	}
	if a.Problem != "" {
		fmt.Fprintln(w, "\nProblem:", a.Problem)
	}
}

// bounded reads a file that the caller names, by any path to it.
func bounded(name string, limit int64) ([]byte, error) {
	full, err := filepath.Abs(name)
	if err != nil {
		return nil, err
	}
	raw, err := localio.Read(full, limit)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return raw, nil
}

// publicKey reads the key of a signer whom the reader trusts.
func publicKey(name string) (ed25519.PublicKey, error) {
	raw, err := bounded(name, 4096)
	if err != nil {
		return nil, fmt.Errorf("--trust takes the file of a public key, as keygen writes it: %w", err)
	}
	return seal.ParsePublicKey(raw)
}

func verifySeal(_ context.Context, f *flag.FlagSet, args []string, stdout io.Writer) (int, error) {
	bundle, trust, integrity := f.String("bundle", "", ""), f.String("trust", "", ""), f.Bool("integrity-only", false, "")
	if err := parse(f, args, "bundle"); err != nil {
		return 2, err
	}
	if (*trust == "") != *integrity {
		return 2, errors.New("give --trust with the public key that you got from the signer, or --integrity-only")
	}
	var key ed25519.PublicKey
	if *trust != "" {
		var err error
		if key, err = publicKey(*trust); err != nil {
			return 2, err
		}
	}
	dir, err := filepath.Abs(*bundle)
	if err != nil {
		return 2, err
	}
	a, known, err := runner.Verify(dir, key)
	if err != nil {
		return 2, err
	}
	fmt.Fprintf(stdout, "VALID: every file has its sealed digest, and results, audit, receipt and verdict follow from the evidence\n")
	if key == nil {
		fmt.Fprintln(stdout, "The signer was not checked: anyone could have sealed these files.")
	} else {
		fmt.Fprintln(stdout, "The seal is by the trusted key", seal.KeyID(key))
	}
	if !known {
		fmt.Fprintln(stdout, "The profile is not one of this build: read profile.json before you rely on the verdict.")
	}
	fmt.Fprintf(stdout, "%s  %s  run %s\n", a.Verdict, a.Profile, a.RunID)
	return 0, nil
}

func writeLedger(_ context.Context, f *flag.FlagSet, args []string, stdout io.Writer) (int, error) {
	bundles, trust, output, check := f.String("bundles", "", ""), f.String("trust", "", ""), f.String("output", "", ""), f.Bool("check", false, "")
	if err := parse(f, args, "bundles", "trust", "output"); err != nil {
		return 2, err
	}
	key, err := publicKey(*trust)
	if err != nil {
		return 2, err
	}
	for _, dir := range []*string{bundles, output} {
		if *dir, err = filepath.Abs(*dir); err != nil {
			return 2, err
		}
	}
	l, err := ledger.Build(*bundles, key)
	if err != nil {
		return 2, err
	}
	if *check {
		if err := l.Check(*output); err != nil {
			return 1, err
		}
		fmt.Fprintf(stdout, "The ledger follows from its %d sealed bundles.\n", len(l.Entries))
		return 0, nil
	}
	if err := l.Write(*output); err != nil {
		return 2, err
	}
	fmt.Fprintf(stdout, "Wrote the ledger of %d sealed bundles.\n", len(l.Entries))
	return 0, nil
}

func scanFolder(_ context.Context, f *flag.FlagSet, args []string, stdout io.Writer) (int, error) {
	dir := f.String("dir", "", "")
	if err := parse(f, args, "dir"); err != nil {
		return 2, err
	}
	root, err := os.OpenRoot(*dir)
	if err != nil {
		return 2, err
	}
	defer root.Close()
	result, err := scan.Tree(root.FS())
	if err != nil {
		return 2, err
	}
	encoder, gating := json.NewEncoder(stdout), 0
	for _, h := range result.Hits {
		if h.Class.Gating() {
			gating++
			if err := encoder.Encode(h); err != nil {
				return 2, err
			}
		}
	}
	fmt.Fprintf(stdout, "%d files read, %d places that need a reviewed explanation, %d opaque definitions\n", result.Files, gating, len(result.Hits)-gating)
	if gating > 0 {
		return 1, nil
	}
	return 0, nil
}

func serve(ctx context.Context, f *flag.FlagSet, args []string, stdout io.Writer) (int, error) {
	file := f.String("config", "", "")
	if err := parse(f, args, "config"); err != nil {
		return 2, err
	}
	raw, err := bounded(*file, 64<<10)
	if err != nil {
		return 2, err
	}
	c, err := gateway.DecodeConfig(raw)
	if err != nil {
		return 2, err
	}
	s, err := gateway.New(c, stdout)
	if err != nil {
		return 2, err
	}
	if err := s.Serve(ctx); err != nil {
		return 1, err
	}
	return 0, nil
}

func keygen(_ context.Context, f *flag.FlagSet, args []string, stdout io.Writer) (int, error) {
	private, public := f.String("private", "", ""), f.String("public", "", "")
	if err := parse(f, args, "private", "public"); err != nil {
		return 2, err
	}
	key, err := seal.GenerateKey(*private, *public)
	if err != nil {
		return 2, err
	}
	fmt.Fprintf(stdout, "Wrote a new key pair. Key ID %s\nKeep %s to yourself, and give the public key to your readers over a channel that they trust.\n", seal.KeyID(key), *private)
	return 0, nil
}
