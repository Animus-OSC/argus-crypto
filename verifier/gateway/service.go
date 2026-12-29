//go:build linux

package gateway

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	v1 "github.com/Animus-OSC/argus-open/api/v1"
	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/poc"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const (
	ResultVersion = "argus.gateway-result/v1"
	// settling is the time that a payment has to stay valid after the longest run.
	settling = time.Minute
)

// Result is what a request gets. Bundle is a tar.gz of all sealed files, which
// argus-verify verify-seal checks without this gateway.
type Result struct {
	Version    string            `json:"version"`
	Operation  string            `json:"operation"`
	Verdict    gap.Verdict       `json:"verdict"`
	Payment    string            `json:"payment"` // free, dry-run, settled, not-charged or pending
	Assessment runner.Assessment `json:"assessment"`
	Receipt    *v1.Envelope      `json:"receipt"` // null if the harness did not run to its end
	Seal       seal.Envelope     `json:"seal"`
	SealSHA256 string            `json:"seal_sha256"`
	Bundle     []byte            `json:"bundle,omitempty"`
}

// failure is a request that got no result.
type failure struct {
	status    int
	Code      string `json:"error"`
	Text      string `json:"message"`
	RequestID string `json:"request_id"`
	Retryable bool   `json:"retryable"`
}

func (f *failure) Error() string { return f.Text }

func refuse(status int, code, format string, args ...any) *failure {
	return &failure{status: status, Code: code, Text: fmt.Sprintf(format, args...), Retryable: status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable}
}

// job is a request that was read and may run.
type job struct {
	operation string
	profile   string
	poc       poc.Request
}

type Service struct {
	config  Config
	archive *snapshot
	orders  *simulationStore
	key     ed25519.PrivateKey
	pay     Facilitator // nil in a free gateway
	nonces  nonces
	limiter limiter
	slot    chan struct{}
	now     func() time.Time
	log     *slog.Logger
	run     func(context.Context, job, runner.Config) (runner.Outcome, error)
}

// New checks the settings against this machine.
func New(c Config, log io.Writer) (*Service, error) {
	if err := c.check(); err != nil {
		return nil, err
	}
	if _, err := catalog.IDs(); err != nil {
		return nil, err
	}
	for name, dir := range map[string]string{"root": c.Root, "scratch": c.Scratch, "repository": c.Repository, "tools": c.Tools, "ledger": c.Ledger} {
		if dir != "" && (!filepath.IsAbs(dir) || !localio.PlainDir(dir)) {
			return nil, fmt.Errorf("%s: %q is not the absolute path of a folder, without links and dots", name, dir)
		}
	}
	c.Live = slices.Clone(c.Live)
	c.Origins = slices.Clone(c.Origins)
	c.Prices = maps.Clone(c.Prices)
	s := &Service{config: c, limiter: limiter{perMinute: c.PerMinute, clients: map[string]*bucket{}},
		now: time.Now, log: slog.New(slog.NewJSONHandler(log, nil))}
	if c.Ledger != "" {
		archive, err := loadSnapshot(c)
		if err != nil {
			return nil, fmt.Errorf("cannot verify published snapshot: %w", err)
		}
		s.archive = archive
	}
	// This branch never constructs an executor, nonce store or settlement client.
	if c.SimulationStore != "" {
		store, err := openSimulationStore(c.SimulationStore, c.Ledger, s.now())
		if err != nil {
			return nil, err
		}
		s.orders = store
		return s, nil
	}
	if c.Mode == ReadOnly {
		return s, nil
	}
	key, err := seal.LoadKey(c.Key)
	if err != nil {
		return nil, err
	}
	s.key = key
	s.nonces = nonces{until: map[string]time.Time{}}
	s.slot = make(chan struct{}, 1)
	s.run = execute
	switch c.Mode {
	case Free:
	case DryRun:
		s.pay = rehearsal{}
	default:
		if s.pay, err = newRemote(c); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func execute(ctx context.Context, j job, c runner.Config) (runner.Outcome, error) {
	if j.operation == PoC {
		return poc.Run(ctx, j.poc, c)
	}
	return runner.Run(ctx, j.profile, c)
}

// parse reads a request. Nothing in it is a command, a path or an address.
func (s *Service) parse(operation string, body []byte) (job, *failure) {
	j := job{operation: operation}
	if (s.config.Mode == ReadOnly || s.orders != nil) && (operation == RepoClaim || operation == PoC) {
		return j, refuse(http.StatusForbidden, "read_only", "this gateway serves archived data only")
	}
	switch operation {
	case RepoClaim:
		var r struct {
			Profile string `json:"profile"`
		}
		d := json.NewDecoder(bytes.NewReader(body))
		d.DisallowUnknownFields()
		if !wire.Unique(body, 2) || d.Decode(&r) != nil || r.Profile == "" {
			return j, refuse(http.StatusBadRequest, "invalid_request", `the request is {"profile": "NAME"}, with a name from /v1/catalog`)
		}
		if _, _, err := catalog.Get(r.Profile); err != nil {
			return j, refuse(http.StatusNotFound, "unknown_profile", "the catalog has no such profile. It lists reviewed checks only, and a request cannot add one")
		}
		if !slices.Contains(s.config.Live, r.Profile) {
			return j, refuse(http.StatusConflict, "not_live", "this gateway does not run that profile on request. The ledger has its last sealed run, and argus-verify runs it on your machine")
		}
		j.profile = r.Profile
	case PoC:
		if !s.config.AcceptPoC {
			return j, refuse(http.StatusForbidden, "poc_disabled", "this gateway takes no programs of others. Run argus-verify poc on your own machine")
		}
		r, err := poc.Decode(body)
		if err == nil {
			err = r.Check()
		}
		if err != nil {
			return j, refuse(http.StatusBadRequest, "invalid_request", "the submitted program request is invalid")
		}
		j.poc = r
	default:
		return j, refuse(http.StatusNotFound, "unknown_operation", "there is no such operation")
	}
	return j, nil
}

// Definite verdicts are paid for, whichever they are. A run that ended without
// one costs nothing, so that no price depends on the result being good.
func definite(v gap.Verdict) bool {
	return slices.Contains([]gap.Verdict{gap.Verified, gap.WithExemptions, gap.Overclaimed, gap.Failed}, v)
}

func (s *Service) price(operation, url, reason string, extensions map[string]any) *Required {
	n := s.config.terms()
	return &Required{X402Version: 2, Error: reason, Extensions: extensions,
		Resource: Resource{URL: url, Description: about[operation], MimeType: "application/json", ServiceName: s.config.Name, Tags: []string{"verification", "security", "proofs", "receipts"}},
		Accepts: []Terms{{Scheme: "exact", Network: n.id, Amount: s.config.Prices[operation], Asset: n.asset, PayTo: s.config.PayTo,
			MaxTimeoutSeconds: s.config.MaxSeconds + int(2*settling/time.Second), Extra: map[string]string{"name": n.name, "version": "2"}}}}
}

// sell verifies the payment, runs the job and settles. It returns the result, or
// a failure, or what has to be paid; and the settlement if there was one.
func (s *Service) sell(ctx context.Context, j job, paid []byte, required *Required) (*Result, *Settlement, *Required, *failure) {
	if s.config.Mode == ReadOnly || s.orders != nil {
		return nil, nil, nil, refuse(http.StatusForbidden, "read_only", "this gateway serves archived data only")
	}
	demand := func(reason string) (*Result, *Settlement, *Required, *failure) {
		required.Error = reason
		return nil, nil, required, nil
	}
	var p payment
	if s.pay != nil {
		if len(paid) == 0 {
			return demand("Payment required")
		}
		var err error
		if p, err = parsePayment(paid); err != nil {
			return nil, nil, nil, refuse(http.StatusBadRequest, "invalid_payload", "expected an x402 version 2 payload")
		}
		if err := p.check(required.Accepts[0], s.now(), time.Duration(s.config.MaxSeconds)*time.Second+settling); err != nil {
			return demand(err.Error())
		}
	}
	select {
	case s.slot <- struct{}{}:
		defer func() { <-s.slot }()
	default:
		return nil, nil, nil, refuse(http.StatusServiceUnavailable, "busy", "another run is in progress. Nothing was charged; try again later with the same payment")
	}
	terms := Terms{}
	if s.pay != nil {
		terms = required.Accepts[0]
		if !s.nonces.take(p, s.now()) {
			return demand("the payment was used already")
		}
		v, err := s.pay.Verify(ctx, paid, terms)
		if err != nil || !v.IsValid {
			s.nonces.release(p)
			if err != nil {
				return nil, nil, nil, refuse(http.StatusBadGateway, "facilitator", "authorization service unavailable. Nothing was charged")
			}
			return demand("authorization_refused")
		}
	}
	start := s.now()
	result, err := s.work(ctx, j)
	if err != nil {
		if s.pay != nil {
			s.nonces.release(p)
		}
		s.log.Error("run", "operation", logOperation(j.operation), "reason", "no_result")
		return nil, nil, nil, refuse(http.StatusInternalServerError, "no_result", "the run left no bundle. Nothing was charged")
	}
	result.Payment = s.config.Mode
	var settlement *Settlement
	switch {
	case s.pay == nil:
	case !definite(result.Verdict):
		result.Payment = "not-charged"
		s.nonces.release(p)
	default:
		// The caller may have gone: the payment is settled all the same, and not
		// more than once.
		x, err := s.pay.Settle(context.WithoutCancel(ctx), paid, terms)
		// Keep transaction data for reconciliation. Provider diagnostics can
		// contain credentials, caller data or arbitrary text on any outcome.
		x.ErrorMessage = ""
		if x.Success {
			x.ErrorReason = ""
		}
		switch {
		case err != nil:
			x = Settlement{ErrorReason: pending, ErrorMessage: "the facilitator did not say whether it settled the payment", Network: terms.Network}
			result.Payment = "pending"
		case !x.Success && x.ErrorReason == pending:
			result.Payment = "pending"
		case !x.Success:
			x.ErrorReason = "settlement_refused"
			s.log.Warn("settlement refused", "operation", logOperation(j.operation), "reason", x.ErrorReason)
			required.Error = x.ErrorReason
			return nil, &x, required, nil
		case s.config.Mode != DryRun:
			result.Payment = "settled"
		}
		settlement = &x
	}
	verdict := result.Verdict
	if !definite(verdict) && verdict != gap.Incomplete && verdict != gap.EnvironmentMissing {
		verdict = "unknown"
	}
	s.log.Info("run", "operation", logOperation(j.operation), "verdict", string(verdict),
		"payment", result.Payment, "seconds", int(s.now().Sub(start)/time.Second))
	return result, settlement, nil, nil
}

func logOperation(op string) string {
	if op == PoC || op == RepoClaim {
		return op
	}
	return "unknown"
}

// work runs a job in a folder of its own and removes the folder. The caller has
// the only copy of the bundle.
func (s *Service) work(ctx context.Context, j job) (result *Result, err error) {
	dir, err := os.MkdirTemp(s.config.Scratch, "argus-gateway-")
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	name := make([]byte, 12)
	_, _ = rand.Read(name)
	c := runner.Config{Repository: s.config.Repository, Root: s.config.Root, Tools: s.config.Tools, Scratch: dir, Output: filepath.Join(dir, "bundle"), RunID: "gw-" + hex.EncodeToString(name), Key: s.key}
	limited, cancel := context.WithTimeout(ctx, time.Duration(s.config.MaxSeconds)*time.Second)
	defer cancel()
	out, err := s.run(limited, j, c)
	if err != nil {
		return nil, err
	}
	result = &Result{Version: ResultVersion, Operation: j.operation, Verdict: out.Assessment.Verdict, Assessment: out.Assessment, Seal: out.Seal}
	files := map[string][]byte{}
	names := []string{seal.FileName}
	for _, a := range out.Seal.Statement.Artifacts {
		names = append(names, a.Path)
	}
	for _, name := range names {
		if files[name], err = localio.Read(filepath.Join(c.Output, name), 16<<20); err != nil {
			return nil, err
		}
	}
	if raw, ok := files["crypto-receipt.json"]; ok {
		result.Receipt = &v1.Envelope{}
		if err := json.Unmarshal(raw, result.Receipt); err != nil {
			return nil, err
		}
	}
	result.SealSHA256 = seal.Digest(files[seal.FileName])
	result.Bundle, err = pack(names, files)
	return result, err
}

func pack(names []string, files map[string][]byte) ([]byte, error) {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	t := tar.NewWriter(z)
	for _, name := range names {
		if err := t.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(files[name])), Typeflag: tar.TypeReg, Format: tar.FormatPAX}); err != nil {
			return nil, err
		}
		if _, err := t.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err := errors.Join(t.Close(), z.Close()); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
