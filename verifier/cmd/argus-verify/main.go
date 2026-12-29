//go:build linux

// Argus-verify runs reviewed checks of a pinned repository in a sandbox,
// compares them with the claims of its text and seals the result.
package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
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

  --version    [--details] show the installed build
  list         [--details] offline profile identities and requirements
  check-env    --profile ID [--tools DIR] check this host without starting work
  run          --profile ID --repository DIR --output NEW_DIR
               [--key FILE] [--root DIR] [--tools DIR] [--scratch DIR] [--run-id ID]
  poc          --request FILE [--files DIR] --output NEW_DIR
               [the options of run, except --profile and --repository]
  verify-seal  --bundle DIR (--trust PUBLIC_KEY_FILE | --integrity-only)
  ledger       --bundles DIR --trust PUBLIC_KEY_FILE --output DIR [--check]
  scan         --dir DIR [--details]
  keygen       --private NEW_FILE --public NEW_FILE
  serve        --config FILE    HTTP and MCP, including read-only mode

Put --json before the command for one argus.cli/v1 result on stdout.
For option values starting with a dash use --option=value.
ledger --check exits 1 on differences, scan exits 1 when review is needed.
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

// parse checks option boundaries before flag.Parse can consume another option
// as a string value. Paths beginning with a dash use the --name=value form.
func parse(f *flag.FlagSet, args []string, required ...string) error {
	seen := map[string]bool{}
	for i := 0; i < len(args); i++ {
		token, ok := strings.CutPrefix(args[i], "-")
		token = strings.TrimPrefix(token, "-")
		name, value, inline := strings.Cut(token, "=")
		opt := f.Lookup(name)
		if !ok || opt == nil {
			return usageError("unknown option or argument. See argus-verify --help")
		}
		if seen[name] {
			return usageError("--" + name + " was given twice")
		}
		seen[name] = true
		if b, ok := opt.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
			continue
		}
		if !inline {
			i++
			if i >= len(args) || strings.HasPrefix(args[i], "-") {
				return usageError("--" + name + " needs a value")
			}
			value = args[i]
		}
		if value == "" {
			return usageError("--" + name + " needs a value")
		}
	}
	if f.Parse(args) != nil || f.NArg() != 0 {
		return usageError("invalid option value. See argus-verify --help")
	}
	for _, name := range required {
		if !seen[name] {
			return usageError("--" + name + " is required")
		}
	}
	return nil
}

// place holds the options that run and poc share.
type place struct {
	output, key, root, tools, scratch, name *string
}

func options(f *flag.FlagSet) place {
	return place{output: f.String("output", "", ""), key: f.String("key", "", ""), root: f.String("root", "/", ""), tools: f.String("tools", "", ""), scratch: f.String("scratch", "", ""), name: f.String("run-id", "", "")}
}

func (o place) config(what, repository string, stdout *report) (runner.Config, error) {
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
	stdout.RunID = c.RunID
	if _, err := os.Lstat(c.Output); !errors.Is(err, os.ErrNotExist) {
		return c, errors.New("the output directory must be new")
	}
	var err error
	if *o.key == "" {
		_, c.Key, err = ed25519.GenerateKey(nil)
		const warning = "No --key was given: a one-time key seals this bundle, which shows its integrity and no signer."
		stdout.Warnings = append(stdout.Warnings, warning)
		fmt.Fprintln(stdout, warning)
	} else {
		c.Key, err = seal.LoadKey(*o.key)
	}
	return c, err
}

func run(ctx context.Context, f *flag.FlagSet, args []string, stdout *report) (int, error) {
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

func runPoC(ctx context.Context, f *flag.FlagSet, args []string, stdout *report) (int, error) {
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

func finish(stdout *report, c runner.Config, out runner.Outcome, err error) (int, error) {
	if err != nil {
		// Never attribute a pre-existing directory to a refused request.
		path := filepath.Join(c.Output, "attempt.json")
		if raw, readErr := bounded(path, 64<<10); readErr == nil {
			var attempt struct {
				RunID string `json:"run_id"`
			}
			if json.Unmarshal(raw, &attempt) == nil && attempt.RunID == c.RunID {
				stdout.Artifacts["attempt"] = path
				fmt.Fprintf(stdout, "Attempt %s  %s\n", c.RunID, path)
			}
		}
		return 2, err
	}
	stdout.Artifacts["bundle"] = c.Output
	stdout.Data = out.Assessment
	stdout.Outcome = "assessed"
	if exitCode(out.Assessment) != 0 {
		stdout.Reasons = []string{string(out.Assessment.Verdict)}
		stdout.Retry = "inspect_evidence"
	}
	describe(stdout, out.Assessment)
	fmt.Fprintf(stdout, "\nBundle  %s\nSigner  %s\n", c.Output, out.Seal.Signature.KeyID)
	return exitCode(out.Assessment), nil
}

// Leave space in the receipt ID for the control suffix. The random suffix
// distinguishes concurrent runs on the same profile within one clock tick.
func runID(profile string, now time.Time) string {
	name := strings.NewReplacer("/", "-", ".", "-").Replace(profile)
	return name[:min(len(name), 14)] + "-" + now.UTC().Format("20060102T150405Z") + "-" + rand.Text()[:26]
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

func verifySeal(_ context.Context, f *flag.FlagSet, args []string, stdout *report) (int, error) {
	bundle, trust, integrity := f.String("bundle", "", ""), f.String("trust", "", ""), f.Bool("integrity-only", false, "")
	if err := parse(f, args, "bundle"); err != nil {
		return 2, err
	}
	if (*trust == "") != *integrity || f.NFlag() != 2 {
		return 2, usageError("give --trust with the public key that you got from the signer, or --integrity-only")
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
	trustLevel := "unchecked"
	if key != nil {
		trustLevel = "trusted"
	}
	stdout.RunID = a.RunID
	stdout.Artifacts["bundle"] = dir
	result := map[string]any{
		"file_integrity": "valid", "evidence_consistency": "valid", "signer_trust": trustLevel,
		"catalog_known": known, "profile": a.Profile, "verdict": a.Verdict, "audit": a.Audit,
	}
	stdout.Data = result
	if key != nil {
		result["trusted_key_id"] = seal.KeyID(key)
	} else {
		stdout.Warnings = append(stdout.Warnings, "The signer was not checked.")
	}
	if !known {
		stdout.Warnings = append(stdout.Warnings, "Profile unknown to this build.")
	}
	const limit = "Signed evidence does not establish security, authorship, or equivalence of a statement to its formalization."
	stdout.Warnings = append(stdout.Warnings, limit)
	fmt.Fprintf(stdout, "VALID: every file has its sealed digest, and results, audit, receipt and verdict follow from the evidence\n")
	if key == nil {
		fmt.Fprintln(stdout, "The signer was not checked: anyone could have sealed these files.")
	} else {
		fmt.Fprintln(stdout, "The seal is by the trusted key", seal.KeyID(key))
	}
	if !known {
		fmt.Fprintln(stdout, "The profile is not one of this build: read profile.json before you rely on the verdict.")
	}
	fmt.Fprintf(stdout, "File integrity valid, evidence consistent, profile recognized %t\n", known)
	fmt.Fprintln(stdout, limit)
	fmt.Fprintf(stdout, "%s  %s  run %s\n", a.Verdict, a.Profile, a.RunID)
	return 0, nil
}

func writeLedger(_ context.Context, f *flag.FlagSet, args []string, stdout *report) (int, error) {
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
	stdout.Artifacts["directory"] = *output
	stdout.Data = map[string]any{"entries": len(l.Entries), "producer": l.Tool, "check": *check}
	if *check {
		if err := l.Check(*output); err != nil {
			if errors.Is(err, ledger.ErrDifference) {
				return 1, err
			}
			return 2, err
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

func scanFolder(_ context.Context, f *flag.FlagSet, args []string, stdout *report) (int, error) {
	dir := f.String("dir", "", "")
	details := f.Bool("details", false, "")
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
	type finding struct {
		scan.Hit
		Reason string `json:"reason"`
		Review bool   `json:"review"`
	}
	reasons := map[scan.Class]string{
		scan.Axiom:         "Additional assumption declared.",
		scan.Placeholder:   "Potentially unproved step.",
		scan.CompilerTrust: "Relies on compiler evaluation.",
		scan.SkippedTest:   "Test may be disabled.",
		scan.Masked:        "Failure may be suppressed.",
		scan.TestCheat:     "Test may override state.",
		scan.Opaque:        "Opaque declaration, counted for information.",
	}
	findings := make([]finding, 0, len(result.Hits))
	encoder, gating := json.NewEncoder(stdout), 0
	for _, h := range result.Hits {
		if h.Class.Gating() {
			gating++
		}
		entry := finding{h, reasons[h.Class], h.Class.Gating()}
		findings = append(findings, entry)
		if *details || h.Class.Gating() {
			var item any = h
			if *details {
				item = entry
			}
			if err := encoder.Encode(item); err != nil {
				return 2, err
			}
		}
	}
	fmt.Fprintf(stdout, "%d files read, %d places that need a reviewed explanation, %d opaque definitions\n", result.Files, gating, len(result.Hits)-gating)
	stdout.Data = map[string]any{"files": result.Files, "review": gating, "informational": len(result.Hits) - gating, "findings": findings}
	if gating > 0 {
		stdout.Outcome = "review"
		stdout.Retry = "review_findings"
		stdout.Reasons = []string{"review_required"}
		return 1, nil
	}
	return 0, nil
}

func serve(ctx context.Context, f *flag.FlagSet, args []string, stdout *report) (int, error) {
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

func keygen(_ context.Context, f *flag.FlagSet, args []string, stdout *report) (int, error) {
	private, public := f.String("private", "", ""), f.String("public", "", "")
	if err := parse(f, args, "private", "public"); err != nil {
		return 2, err
	}
	var destinations [2]string
	for i, p := range []string{*private, *public} {
		full, err := filepath.Abs(p)
		if err != nil || !localio.PlainDir(filepath.Dir(full)) {
			return 2, errors.New("key output needs an existing plain parent directory")
		}
		if _, err := os.Lstat(full); !errors.Is(err, os.ErrNotExist) {
			return 2, errors.New("key output must be a new file")
		}
		destinations[i] = full
	}
	if destinations[0] == destinations[1] {
		return 2, usageError("use separate key files")
	}
	key, err := seal.GenerateKey(*private, *public)
	if err != nil {
		return 2, err
	}
	stdout.Artifacts["public_key"] = *public
	stdout.Data = map[string]string{"key_id": seal.KeyID(key)}
	fmt.Fprintf(stdout, "Wrote a new key pair. Key ID %s\nKeep %s to yourself, and give the public key to your readers over a channel that they trust.\n", seal.KeyID(key), *private)
	return 0, nil
}
