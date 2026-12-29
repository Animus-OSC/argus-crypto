//go:build linux

package gateway

// This is a rehearsal of order state transitions using a verified archived
// bundle. No worker, wallet, facilitator, or signing key participates. The
// provider decision is a local file, never a network request.

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const (
	simVersion    = "argus.simulated-order/v1"
	maxSimRecords = 1024
	maxSimStorage = 128 << 20
	maxSimRequest = 4096
)

type simulationStore struct {
	dir      string
	counters simCounters
}

type simQuote struct {
	ID          string `json:"order_id"`
	Operation   string `json:"operation"`
	Profile     string `json:"profile"`
	Revision    string `json:"revision"`
	Snapshot    string `json:"snapshot"`
	Seal        string `json:"seal_sha256"`
	Archive     string `json:"archive_sha256"`
	Amount      int    `json:"simulated_units"`
	Policy      string `json:"policy"`
	ConfirmBy   int64  `json:"confirm_by"`
	RetainUntil int64  `json:"retain_until"`
	Scenario    string `json:"simulation_outcome,omitempty"`
}

type simTransition struct {
	At         int64  `json:"at"`
	Event      string `json:"event"`
	Execution  string `json:"execution"`
	Delivery   string `json:"delivery"`
	Settlement string `json:"settlement"`
}

type simView struct {
	Version          string          `json:"version"`
	Terms            simQuote        `json:"terms"`
	QuoteHash        string          `json:"quote_sha256"`
	Verdict          gap.Verdict     `json:"archived_verdict"`
	History          []simTransition `json:"history"`
	SimulatedCharges int             `json:"simulated_charges"`
	DeliveryUntil    int64           `json:"delivery_until,omitempty"`
	Receipt          string          `json:"simulated_receipt,omitempty"`
	Reference        string          `json:"attempt_reference,omitempty"`
	ClaimedAt        int64           `json:"attempt_claimed_at,omitempty"`
	Lookups          int             `json:"lookup_count,omitempty"`
	ReviewDigest     string          `json:"review_evidence_sha256,omitempty"`
	Support          string          `json:"support_reference,omitempty"`
}

// Only the inner order is returned to clients. The high-entropy credential
// itself is never stored. Its digest binds the order to one authorized holder.
type simRecord struct {
	Checksum string  `json:"record_sha256"`
	Owner    string  `json:"owner_sha256"`
	Order    simView `json:"order"`
}

// This detects torn or corrupted storage. The private directory itself
// remains an operator trust boundary.
func (rec simRecord) digest() string {
	rec.Checksum = ""
	data, _ := json.Marshal(rec)
	return seal.Digest(data)
}

func (q simQuote) digest() string {
	raw, _ := json.Marshal(q) // fixed scalar fields
	return seal.Digest(raw)
}

func (o *simView) last() simTransition { return o.History[len(o.History)-1] }

func (o *simView) transition(now time.Time, event, work, delivery, settlement string) {
	o.History = append(o.History, simTransition{now.Unix(), event, work, delivery, settlement})
}

// With one dedicated directory on a local filesystem, one advisory lock
// serializes changes across gateway processes, including the storage quota.
// Long-running client writes and network I/O stay outside this lock.
func (st *simulationStore) lock(ctx context.Context) (*os.File, error) {
	info, err := os.Lstat(st.dir)
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) || !localio.PlainDir(st.dir) {
		return nil, errors.New("simulation_store must be a private, owned directory with mode 0700")
	}
	dir, err := os.Open(st.dir)
	if err != nil {
		return nil, err
	}
	timeout, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	for {
		err = syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return dir, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) {
			dir.Close()
			return nil, err
		}
		select {
		case <-timeout.Done():
			dir.Close()
			return nil, timeout.Err()
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func openSimulationStore(path, archive string, now time.Time) (*simulationStore, error) {
	if !filepath.IsAbs(path) || path == archive || strings.HasPrefix(path, archive+"/") || strings.HasPrefix(archive, path+"/") {
		return nil, errors.New("simulation_store requires a separate absolute directory outside the archive")
	}
	st := &simulationStore{dir: path}
	dir, err := st.lock(context.Background())
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if err := st.cleanStaging(dir, e); err != nil {
			return nil, err
		}
		if id, ok := strings.CutSuffix(e.Name(), ".json"); ok && snapshotPattern.MatchString(id) {
			rec, err := st.read(id)
			if err != nil || rec == nil {
				return nil, errors.New("invalid simulated order in store")
			}
			if err := st.expire(dir, rec, now); err != nil {
				return nil, err
			}
		}
	}
	return st, nil
}

func (st *simulationStore) path(id, suffix string) string { return filepath.Join(st.dir, id+suffix) }

func (st *simulationStore) read(id string) (*simRecord, error) {
	if !snapshotPattern.MatchString(id) {
		return nil, errors.New("invalid simulation identifier")
	}
	path := st.path(id, ".json")
	fi, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm() != 0600 || fi.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return nil, errors.New("invalid simulation record permissions")
	}
	raw, err := localio.Read(path, 64<<10)
	if err != nil {
		return nil, err
	}
	var rec simRecord
	o := &rec.Order
	if !wire.Unique(raw, 8) || json.Unmarshal(raw, &rec) != nil || rec.Checksum != rec.digest() || o.Version != simVersion || o.Terms.ID != id ||
		o.QuoteHash != o.Terms.digest() || len(o.History) == 0 || o.SimulatedCharges < 0 || o.SimulatedCharges > 1 ||
		!validScenario(o.Terms.Scenario) || o.Lookups < 0 || o.Lookups > maxSimLookups ||
		o.Reference != "" && (o.Reference != o.reference() || o.ClaimedAt <= 0) ||
		o.Reference == "" && (o.ClaimedAt != 0 || o.Lookups != 0) ||
		o.SimulatedCharges == 1 && o.Receipt != o.receipt() || o.SimulatedCharges == 0 && o.Receipt != "" ||
		(o.SimulatedCharges == 1) != (o.last().Settlement == "settled") {
		return nil, errors.New("invalid simulated order")
	}
	return &rec, nil
}

// Commit each transition separately. On restart either the whole old state
// or the whole new one is visible. A failure after rename is safe to replay.
func (st *simulationStore) save(dir *os.File, rec *simRecord) error {
	rec.Checksum = rec.digest()
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(st.dir, ".sim-order-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = writeSimRecord(f, raw); err == nil {
		err = f.Sync()
	}
	err = errors.Join(err, f.Close())
	if err != nil {
		return err
	}
	if err = os.Rename(f.Name(), st.path(rec.Order.Terms.ID, ".json")); err != nil {
		return err
	}
	return dir.Sync()
}

func writeSimRecord(w io.Writer, raw []byte) error {
	n, err := w.Write(raw)
	if err == nil && n != len(raw) {
		return io.ErrShortWrite
	}
	return err
}

func (st *simulationStore) spaceFor(extra int, creating bool) bool {
	files, err := os.ReadDir(st.dir)
	if err != nil {
		return false
	}
	records, total := 0, int64(extra)
	for _, e := range files {
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			return false
		}
		total += info.Size()
		if strings.HasSuffix(e.Name(), ".json") {
			records++
		}
	}
	return (!creating || records < maxSimRecords) && total <= maxSimStorage
}

func (st *simulationStore) expire(dir *os.File, rec *simRecord, now time.Time) error {
	o := &rec.Order
	last := o.last()
	// A pending authorization already has durable bytes. It can be reconciled
	// after the retention boundary and must not lose its artifact meanwhile.
	if last.Settlement == "pending" || last.Event == "cancelled" || last.Event == "disputed" {
		return nil
	}
	if last.Event == "expired" || now.Unix() >= max(o.Terms.RetainUntil, o.DeliveryUntil) || (last.Event == "quoted" && now.Unix() >= o.Terms.ConfirmBy) {
		if last.Event != "expired" {
			o.transition(now, "expired", last.Execution, "expired", last.Settlement)
			if err := st.save(dir, rec); err != nil {
				return err
			}
		}
		if err := os.Remove(st.path(o.Terms.ID, ".tar.gz")); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return dir.Sync()
	}
	return nil
}

func (st *simulationStore) artifact(o *simView) ([]byte, error) {
	raw, err := localio.Read(st.path(o.Terms.ID, ".tar.gz"), 67<<20)
	if err != nil || seal.Digest(raw) != o.Terms.Archive {
		return nil, errors.New("unavailable simulated artifact")
	}
	return raw, nil
}

// One call performs at most one submission. Re-entering after any persisted
// boundary resumes that transition without scheduling a second archive job.
func (st *simulationStore) advance(dir *os.File, rec *simRecord, a *snapshot, now time.Time) error {
	o := &rec.Order
	q := o.Terms
	switch o.last().Event {
	case "quoted":
		if now.Unix() >= q.ConfirmBy {
			return errors.New("expired quote")
		}
		o.transition(now, "authorized", "preparing", "absent", "not-started")
	case "authorized":
		path := st.path(q.ID, ".tar.gz")
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			b := a.byProfile[q.Profile]
			if b == nil || a.digest != q.Snapshot || b.seal != q.Seal || b.digest != q.Archive || seal.Digest(b.data) != q.Archive || !st.spaceFor(len(b.data), false) {
				return errors.New("archive changed or storage quota exhausted")
			}
			if err := localio.Publish(path, b.data); err != nil {
				return err
			}
		}
		if _, err := st.artifact(o); err != nil {
			return err
		}
		if definite(o.Verdict) {
			o.transition(now, "intent", "complete", "available", "pending")
		} else {
			o.DeliveryUntil = now.Add(24 * time.Hour).Unix()
			o.transition(now, "delivered", "complete", "available", "not-charged")
		}
	case "intent", "unresolved", "review_required":
		return st.settle(dir, rec, now)
	default:
		return errors.New("order cannot advance")
	}
	return st.save(dir, rec)
}

func (s *Service) simulatedOrderRequest(r *http.Request, action string, body []byte) (*simView, []byte, *failure) {
	st := s.orders
	if st == nil || s.config.Mode != DryRun || s.pay != nil || s.run != nil || s.archive == nil {
		return nil, nil, refuse(403, "disabled", "simulation disabled")
	}
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || len(r.Header.Values("Authorization")) != 1 || !snapshotPattern.MatchString(token) {
		return nil, nil, refuse(401, "unauthorized", "a private simulation credential is required")
	}
	if len(body) > maxSimRequest {
		return nil, nil, refuse(413, "too_large", "order request too large")
	}
	var fields map[string]string
	if !wire.Unique(body, 3) || json.Unmarshal(body, &fields) != nil || !validSimulationFields(action, fields) || len(r.Header.Values("PAYMENT-SIGNATURE")) > 0 {
		return nil, nil, refuse(400, "invalid_request", "invalid simulation request")
	}
	id := fields["order_id"]
	if id == token {
		return nil, nil, refuse(400, "invalid_request", "use an independent credential")
	}
	owner := seal.Digest([]byte(token))
	storage := func() (*simView, []byte, *failure) {
		return nil, nil, refuse(503, "simulation_unavailable", "retry the same order after checking the private store")
	}
	dir, err := st.lock(r.Context())
	if err != nil {
		return storage()
	}
	defer dir.Close()
	now := s.now()
	rec, err := st.read(id)
	if err != nil {
		return storage()
	}
	if rec == nil && action == "quote" {
		// Never silently rebind an orphaned payload to a new requester.
		for _, suffix := range []string{".tar.gz", ".outcome", ".review"} {
			if _, err := os.Lstat(st.path(id, suffix)); !errors.Is(err, os.ErrNotExist) {
				return storage()
			}
		}
		b := s.archive.byProfile[fields["profile"]]
		if b == nil {
			return nil, nil, refuse(404, "unknown_profile", "no archived fixture for this profile")
		}
		_, raw, err := catalog.Get(b.profile)
		if err != nil || !st.spaceFor(4096, true) {
			return storage()
		}
		terms := simQuote{ID: id, Scenario: s.config.SimulationOutcome, Operation: "archive-rehearsal", Profile: b.profile, Revision: seal.Digest(raw), Snapshot: s.archive.digest, Seal: b.seal, Archive: b.digest,
			Amount: 1, Policy: "One simulated unit for a definite archived verdict. No money moves.", ConfirmBy: now.Add(10 * time.Minute).Unix(), RetainUntil: now.Add(24 * time.Hour).Unix()}
		rec = &simRecord{Owner: owner, Order: simView{Version: simVersion, Terms: terms, QuoteHash: terms.digest(), Verdict: gap.Verdict(b.verdict)}}
		rec.Order.transition(now, "quoted", "waiting", "absent", "not-started")
		if err := st.save(dir, rec); err != nil {
			return storage()
		}
	}
	if rec == nil || subtle.ConstantTimeCompare([]byte(owner), []byte(rec.Owner)) != 1 {
		return nil, nil, refuse(404, "unknown_order", "no matching order")
	}
	o := &rec.Order
	if action == "quote" && o.Terms.Profile != fields["profile"] || action == "confirm" && o.QuoteHash != fields["quote_sha256"] {
		return nil, nil, refuse(409, "order_conflict", "order already bound to different inputs or terms")
	}
	if err := st.expire(dir, rec, now); err != nil {
		return storage()
	}
	if err := st.checkDelivery(dir, rec, now); err != nil {
		return storage()
	}
	event := o.last().Event
	if event == "disputed" && action != "status" {
		return nil, nil, refuse(503, "delivery_disputed", "read status for your private support reference")
	}
	if event == "expired" && action != "status" {
		return nil, nil, refuse(410, "expired", "the simulation has expired")
	}
	switch action {
	case "cancel":
		if event == "cancelled" {
			break
		}
		if event != "quoted" {
			return nil, nil, refuse(409, "order_conflict", "only an unconfirmed quote may be cancelled")
		}
		o.transition(now, "cancelled", "cancelled", "absent", "not-charged")
		if err := st.save(dir, rec); err != nil {
			return storage()
		}
	case "confirm":
		if event == "quoted" && o.Terms.Snapshot != s.archive.digest {
			return nil, nil, refuse(409, "snapshot_changed", "cancel this quote before requesting a new snapshot")
		}
		if event == "cancelled" {
			return nil, nil, refuse(409, "order_conflict", "order was cancelled")
		}
		for o.last().Event == "quoted" || o.last().Event == "authorized" || o.last().Settlement == "pending" {
			if r.Context().Err() != nil {
				return storage()
			}
			if err := st.advance(dir, rec, s.archive, s.now()); err != nil {
				return storage()
			}
			if o.last().Event == "unresolved" || o.last().Event == "review_required" {
				break
			}
		}
		if _, err := st.artifact(o); err != nil {
			return storage()
		}
	case "result":
		if o.last().Delivery != "available" {
			return nil, nil, refuse(409, "not_ready", "no result available")
		}
		raw, err := st.artifact(o)
		if err != nil {
			return storage()
		}
		return o, raw, nil
	}
	return o, nil, nil
}

var simOperations = []struct{ action, argument, description string }{
	{"quote", "profile", "Create or repeat a quote for an archived fixture."},
	{"confirm", "quote_sha256", "Confirm the stated quote in simulation only."},
	{"status", "", "Read the order and its transitions."},
	{"cancel", "", "Cancel an unconfirmed quote."},
	{"result", "", "Recover the same stored archive."},
}

func validSimulationFields(action string, fields map[string]string) bool {
	if !snapshotPattern.MatchString(fields["order_id"]) {
		return false
	}
	for _, op := range simOperations {
		if op.action == action {
			if op.argument == "" {
				return len(fields) == 1
			}
			return len(fields) == 2 && fields[op.argument] != ""
		}
	}
	return false
}

func simulationTools() []object {
	tools := []object{}
	for _, op := range simOperations {
		props := object{"order_id": text("32 random bytes as lowercase hex")}
		required := []string{"order_id"}
		if op.argument != "" {
			props[op.argument] = text(op.argument)
			required = append(required, op.argument)
		}
		tools = append(tools, object{"name": "sim_order_" + op.action, "description": op.description + " Requires bearer authentication in the HTTP header. No payment or execution.",
			"inputSchema": object{"type": "object", "properties": props, "required": required, "additionalProperties": false},
			"annotations": object{"readOnlyHint": false, "openWorldHint": false}})
	}
	return tools
}

func (s *Service) simulatedOrderHTTP(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxSimRequest+1))
	if err != nil {
		failed(w, refuse(400, "invalid_request", "cannot read body"))
		return
	}
	data, archive, f := s.simulatedOrder(r, r.PathValue("action"), raw)
	if f != nil {
		if f.Retryable {
			w.Header().Set("Retry-After", "5")
		}
		failed(w, f)
		return
	}
	w.Header().Set("X-Argus-Snapshot", data.Terms.Snapshot)
	if archive != nil {
		w.Header().Set("Content-Type", "application/gzip")
		w.Header().Set("X-Argus-Archive", data.Terms.Archive)
		w.Header().Set("X-Argus-Order", data.Terms.ID)

		w.WriteHeader(http.StatusOK)
		if n, err := w.Write(archive); err != nil || n != len(archive) {
			s.orders.counters.failedWrites.Add(1)
		}
		return
	}
	reply(w, http.StatusOK, data)
}
