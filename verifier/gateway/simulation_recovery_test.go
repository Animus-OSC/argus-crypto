//go:build linux

package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

func reopenSimulator(t *testing.T, d *desk) {
	t.Helper()
	st, err := openSimulationStore(d.config.SimulationStore, d.config.Ledger, d.now())
	if err != nil {
		t.Fatal(err)
	}
	d.orders = st
}

func TestSimulationProviderOutcomes(t *testing.T) {
	c := simConfig(t)
	d := reader(t, c)
	for i, tc := range []struct {
		scenario, end string
		cost          int
	}{
		{"timeout-accepted", "settled", 1}, {"timeout-refused", "refused", 0},
		{"refuse", "refused", 0}, {"inconsistent", "settled", 1},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			d.config.SimulationOutcome = tc.scenario
			q := d.requestState(t, "quote", i, "profile", failedFixture)
			d.config.SimulationOutcome = "" // A new config cannot silently change the offer.
			v := d.requestState(t, "confirm", i, "quote_sha256", q.QuoteHash)
			if v.Reference != q.reference() || v.Terms.Scenario != tc.scenario || v.Lookups != 0 {
				t.Fatal("unbound attempt")
			}
			if tc.scenario != "refuse" {
				if v.last().Settlement != "pending" || v.SimulatedCharges != 0 || v.Receipt != "" {
					t.Fatal("inferred success")
				}
			}
			path := d.orders.path(q.Terms.ID, ".outcome")
			before, err := os.Stat(path)
			if err != nil {
				t.Fatal(err)
			}
			archive := d.order("result", simArgs(i), testToken)
			if archive.Code != 200 || seal.Digest(archive.Body.Bytes()) != q.Terms.Archive {
				t.Fatal("lost archive")
			}
			reopenSimulator(t, d)
			v = d.requestState(t, "confirm", i, "quote_sha256", q.QuoteHash)
			if v.last().Settlement != tc.end || v.SimulatedCharges != tc.cost {
				t.Fatalf("decision %s", v.last().Settlement)
			}
			again := d.requestState(t, "confirm", i, "quote_sha256", q.QuoteHash)
			after, err := os.Stat(path)
			if err != nil || !os.SameFile(before, after) || again.Lookups != v.Lookups || len(again.History) != len(v.History) {
				t.Fatal("non-idempotent outcome")
			}
		})
	}
	c.SimulationOutcome = "unknown"
	if c.check() == nil {
		t.Fatal("unknown outcome")
	}
	c = sample(t, "read-only")
	c.SimulationOutcome = "timeout-accepted"
	if c.check() == nil {
		t.Fatal("scenario outside simulation")
	}
}

func TestSimulationOperatorReview(t *testing.T) {
	c := simConfig(t)
	c.SimulationOutcome = "timeout-unknown"
	d := reader(t, c)
	q := d.requestState(t, "quote", 1, "profile", failedFixture)
	confirm := func() simView { return d.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash) }
	v := confirm()
	for n := 1; n <= maxSimLookups; n++ {
		reopenSimulator(t, d)
		v = confirm()
		if v.Lookups != n || v.SimulatedCharges != 0 || v.last().Settlement != "pending" {
			t.Fatal("pending decision changed")
		}
	}
	if v.last().Event != "review_required" || confirm().Lookups != maxSimLookups {
		t.Fatal("unbounded lookup")
	}
	if d.order("result", simArgs(1), testToken).Code != 200 {
		t.Fatal("lost access during review")
	}
	path := d.orders.path(v.Terms.ID, ".review")
	evidence := strings.Repeat("a", 64)
	save := func(ref, result string) {
		raw, _ := json.Marshal(map[string]string{"reference": ref, "decision": result, "evidence_sha256": evidence})
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	save("other", "accepted")
	if d.order("confirm", simArgs(1, "quote_sha256", q.QuoteHash), testToken).Code != 503 {
		t.Fatal("unbound review accepted")
	}
	save(v.Reference, "refused")
	v = confirm()
	if v.last().Settlement != "refused" || v.ReviewDigest != evidence || v.SimulatedCharges != 0 {
		t.Fatal("manual refusal lost")
	}
	save(v.Reference, "accepted")
	reopenSimulator(t, d)
	if result := confirm(); result.last().Settlement != "refused" {
		t.Fatal("replaced immutable decision")
	}
	if _, err := os.Stat(d.orders.path(q.Terms.ID, ".outcome")); !os.IsNotExist(err) {
		t.Fatal("unexpected second submission")
	}
}

func TestSimulationDisputeAndExpiry(t *testing.T) {
	d := reader(t, simConfig(t))
	q := d.requestState(t, "quote", 1, "profile", failedFixture)
	ok := d.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash)
	path := d.orders.path(q.Terms.ID, ".tar.gz")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if w := d.order("result", simArgs(1), testToken); w.Code != 503 || !strings.Contains(w.Body.String(), "delivery_disputed") {
		t.Fatal("missing delivery not reported")
	}
	dispute := d.requestState(t, "status", 1)
	if dispute.last().Event != "disputed" || dispute.Support == "" || dispute.Support == ok.Receipt || dispute.Receipt != ok.Receipt {
		t.Fatal("no support record")
	}
	now := d.now()
	d.now = func() time.Time { return now.Add(26 * time.Hour) }
	reopenSimulator(t, d)
	if again := d.requestState(t, "status", 1); again.Support != dispute.Support || len(again.History) != len(dispute.History) {
		t.Fatal("duplicate case or premature expiry")
	}
	if err := localio.Publish(path, d.archive.byProfile[failedFixture].data); err != nil {
		t.Fatal(err)
	}
	recovered := d.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash)
	if recovered.last().Event != "restored" || recovered.Receipt != ok.Receipt || recovered.DeliveryUntil <= d.now().Unix() {
		t.Fatal("lost recovery window")
	}
	d.now = func() time.Time { return now.Add(51 * time.Hour) }
	reopenSimulator(t, d)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("expired bytes retained")
	}
	if err := localio.Publish(path, d.archive.byProfile[failedFixture].data); err != nil {
		t.Fatal(err)
	}
	reopenSimulator(t, d)
	if _, err := os.Stat(path); !os.IsNotExist(err) || d.order("result", simArgs(1), testToken).Code != 410 {
		t.Fatal("restored bytes exposed despite expiry marker")
	}
}

func TestSimulationMetricsAndTemporaryFiles(t *testing.T) {
	c := simConfig(t)
	c.SimulationOutcome = "timeout-accepted"
	d := reader(t, c)
	var logs bytes.Buffer
	d.Service.log = slog.New(slog.NewJSONHandler(&logs, nil))
	now := d.now()
	d.now = func() time.Time { return now }
	q := d.requestState(t, "quote", 1, "profile", failedFixture)
	v := d.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash)
	now = now.Add(10 * time.Second)
	d.order("PRIVATE-MARKER", simArgs(1), testToken)
	d.order("result", simArgs(1), strings.Repeat("3", 64))
	metrics := func() (map[string]int64, string) {
		w := d.getPage("/v1/simulation/metrics")
		var m struct {
			Store   map[string]int64
			Process map[string]int64
		}
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &m) != nil || m.Process["rejected"] != 2 {
			t.Fatal("bad metrics")
		}
		return m.Store, w.Body.String()
	}
	store, body := metrics()
	if store["oldest_pending_seconds"] != 10 || store["pending"] != 1 || store["simulated_charges"] != 0 {
		t.Fatal("bad pending gauges")
	}
	for range 3 {
		d.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash)
	}
	store, after := metrics()
	if store["pending"] != 0 || store["lookups"] != 1 || store["orders"] != 1 || store["attempt_claims"] != 1 || store["completed_copies"] != 1 || store["simulated_charges"] != 1 {
		t.Fatal("replay inflated counters")
	}
	for _, private := range []string{testToken, "PRIVATE-MARKER", q.Terms.ID, q.QuoteHash, v.Reference, failedFixture, c.SimulationStore} {
		if strings.Contains(body+after+logs.String(), private) {
			t.Fatal("private marker in counters or logs")
		}
	}
	for _, n := range []string{".argus-1234", ".sim-order-567", ".argus-other"} {
		if err := os.WriteFile(filepath.Join(c.SimulationStore, n), []byte("partial"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	reopenSimulator(t, d)
	for _, n := range []string{".argus-1234", ".sim-order-567", ".argus-other"} {
		if _, err := os.Stat(filepath.Join(c.SimulationStore, n)); os.IsNotExist(err) != (n != ".argus-other") {
			t.Fatal("staging cleanup", n)
		}
	}
	if reader(t, sample(t, "read-only")).getPage("/v1/simulation/metrics").Code != 404 {
		t.Fatal("metrics exposed on archive")
	}
}

// Run a disposable subprocess with ordinary saved requests. Terminate it at
// durable boundaries, including immediately after the outcome has committed
// but before it reaches the order journal. No client bearer goes to the child.
func TestSimulationCrashJournal(t *testing.T) {
	if cut := os.Getenv("ARGUS_SIM_TEST_CUT"); cut != "" {
		st := simulationStore{dir: os.Getenv("ARGUS_SIM_TEST_DIR")}
		f, err := st.lock(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		rec, err := st.read(os.Getenv("ARGUS_SIM_TEST_ID"))
		if err != nil || rec == nil {
			t.Fatal("read intent")
		}
		now := time.Now()
		if rec.Order.last().Event != "intent" || rec.Order.Reference != "" {
			t.Fatal("invalid test state")
		}
		if err := st.claim(f, rec, now); err != nil {
			t.Fatal(err)
		}
		if cut != "claimed" {
			if err := st.submit(&rec.Order); err != nil {
				t.Fatal(err)
			}
		}
		if cut == "answer" {
			if err := st.settle(f, rec, now); err != nil {
				t.Fatal(err)
			}
		}
		if err := syscall.Kill(os.Getpid(), syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		t.Fatal("process survived")
	}

	d := reader(t, simConfig(t))
	for i, cut := range []string{"expired", "claimed", "outcome", "answer"} {
		t.Run(cut, func(t *testing.T) {
			q := d.requestState(t, "quote", i, "profile", failedFixture)
			st := d.orders
			f, err := st.lock(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			rec, err := st.read(q.Terms.ID)
			if err != nil || rec == nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := st.advance(f, rec, d.archive, d.now()); err != nil {
					t.Fatal(err)
				}
			}
			if cut == "expired" {
				if err := st.settle(f, rec, time.Unix(q.Terms.ConfirmBy, 0)); err != nil {
					t.Fatal(err)
				}
				if rec.Order.Reference != "" || rec.Order.last().Settlement != "not-charged" {
					t.Fatal("late claim")
				}
				return
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestSimulationCrashJournal$")
			cmd.Env = []string{"ARGUS_SIM_TEST_CUT=" + cut, "ARGUS_SIM_TEST_DIR=" + st.dir, "ARGUS_SIM_TEST_ID=" + q.Terms.ID}
			err = cmd.Run()
			var failure *exec.ExitError
			if !errors.As(err, &failure) || failure.ProcessState.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("interruption missing: %v", err)
			}
			reopenSimulator(t, d)
			replay := d.requestState(t, "confirm", i, "quote_sha256", q.QuoteHash)
			if replay.Reference != q.reference() {
				t.Fatal("missing attempt")
			}
			if cut == "claimed" {
				if replay.SimulatedCharges != 0 || replay.last().Settlement != "pending" {
					t.Fatal("inferred charge")
				}
				if _, err := os.Stat(st.path(q.Terms.ID, ".outcome")); !os.IsNotExist(err) {
					t.Fatal("resubmission after interruption")
				}
			} else if replay.SimulatedCharges != 1 || replay.last().Settlement != "settled" {
				t.Fatal("lost confirmed outcome")
			}
			result := d.order("result", simArgs(i), testToken)
			if result.Code != 200 || seal.Digest(result.Body.Bytes()) != q.Terms.Archive {
				t.Fatal("lost archive")
			}
		})
	}
}

type simInterruptedWriter struct{ *httptest.ResponseRecorder }

func (w simInterruptedWriter) Write(b []byte) (int, error) { return len(b) / 2, syscall.EPIPE }

func TestSimulationLostTransfer(t *testing.T) {
	d := reader(t, simConfig(t))
	q := d.requestState(t, "quote", 1, "profile", failedFixture)
	v := d.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash)
	raw, _ := json.Marshal(simArgs(1))
	r := httptest.NewRequest("POST", "/v1/simulated-orders/result", bytes.NewReader(raw))
	r.Header.Set("Authorization", "Bearer "+testToken)
	d.handler.ServeHTTP(simInterruptedWriter{httptest.NewRecorder()}, r)
	if d.orders.counters.failedWrites.Load() != 1 {
		t.Fatal("missing write failure")
	}
	reopenSimulator(t, d)
	if d.requestState(t, "status", 1).Receipt != v.Receipt || d.order("result", simArgs(1), testToken).Code != 200 {
		t.Fatal("failed recovery")
	}
}

type simDiskFailure struct{ err error }

func (w simDiskFailure) Write(b []byte) (int, error) { return len(b) / 2, w.err }

func TestSimulationStorageBoundaries(t *testing.T) {
	for _, err := range []error{nil, syscall.ENOSPC} {
		if e := writeSimRecord(simDiskFailure{err}, []byte("short record")); e == nil || err != nil && !errors.Is(e, err) {
			t.Fatal("write error lost")
		}
	}
	d := reader(t, simConfig(t))
	q := d.requestState(t, "quote", 1, "profile", failedFixture)
	st := d.orders
	f, err := st.lock(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rec, err := st.read(q.Terms.ID)
	if err != nil || rec == nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := st.advance(f, rec, d.archive, d.now()); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.claim(f, rec, d.now()); err != nil {
		t.Fatal(err)
	}
	if err := st.submit(&rec.Order); err != nil {
		t.Fatal(err)
	}
	// Simulate loss of the post-rename directory sync acknowledgment. The
	// caller cannot safely infer whether the terminal record was committed.
	bad, err := os.Open(st.dir)
	if err != nil {
		t.Fatal(err)
	}
	bad.Close()
	if err := st.settle(bad, rec, d.now()); err == nil {
		t.Fatal("missing sync failure")
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	reopenSimulator(t, d)
	if order := d.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash); order.SimulatedCharges != 1 || order.Receipt != rec.Order.Receipt {
		t.Fatal("incorrect recovery")
	}
	// A malformed local record is never served as account metadata.
	if err := os.Chmod(st.path(q.Terms.ID, ".json"), 0644); err != nil {
		t.Fatal(err)
	}
	if w := d.order("status", simArgs(1), testToken); w.Code != 503 {
		t.Fatal("accepted non-private metadata")
	}
}
