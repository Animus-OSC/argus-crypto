//go:build linux

package gateway

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

// The local double owns a write-once outcome file separate from the order
// journal. A crash between those commits requires a lookup, never another
// submission. It deliberately has no network or payment interface.
const maxSimLookups = 3

func validScenario(s string) bool {
	switch s {
	case "", "refuse", "timeout-accepted", "timeout-refused", "timeout-unknown", "inconsistent":
		return true
	}
	return false
}

func (o *simView) reference() string {
	return seal.Digest([]byte("simulation-attempt/v1\n" + o.QuoteHash))
}

func (o *simView) receipt() string {
	return seal.Digest([]byte(simVersion + "\n" + o.QuoteHash))
}

// These exact bytes encode the original binding and one of two outcomes.
// Nothing in a client request can supply a decision or select a scenario.
func (o *simView) response(decision string) []byte {
	return []byte(o.reference() + "\n" + decision + "\n")
}

func (st *simulationStore) submit(o *simView) error {
	decision := "accepted"
	switch o.Terms.Scenario {
	case "timeout-unknown":
		return nil
	case "refuse", "timeout-refused":
		decision = "refused"
	}
	return localio.Publish(st.path(o.Terms.ID, ".outcome"), o.response(decision))
}

func (st *simulationStore) lookup(o *simView, first bool) string {
	path := st.path(o.Terms.ID, ".outcome")
	raw, err := localio.Read(path, 256)
	if err == nil {
		// Alter the immediate response only. The committed outcome belongs
		// to the original attempt and remains available on the next lookup.
		if first && o.Terms.Scenario == "inconsistent" {
			raw = []byte("another-attempt\naccepted\n")
		}
		for _, decision := range []string{"accepted", "refused"} {
			if bytes.Equal(raw, o.response(decision)) {
				return decision
			}
		}
	}
	return ""
}

// Operator evidence is offline-only. The store owner is the trust boundary.
// The application never accepts a support decision over HTTP or MCP.
func (st *simulationStore) review(o *simView) (string, error) {
	path := st.path(o.Terms.ID, ".review")
	fi, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm() != 0600 || fi.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return "", errors.New("invalid review permissions")
	}
	raw, err := localio.Read(path, 1024)
	var m map[string]string
	if err != nil || !wire.Unique(raw, 2) || json.Unmarshal(raw, &m) != nil || len(m) != 3 ||
		m["reference"] != o.Reference || (m["decision"] != "accepted" && m["decision"] != "refused") ||
		!snapshotPattern.MatchString(m["evidence_sha256"]) {
		return "", errors.New("invalid operator review")
	}
	o.ReviewDigest = m["evidence_sha256"]
	return m["decision"], nil
}

func (st *simulationStore) claim(dir *os.File, rec *simRecord, now time.Time) error {
	o := &rec.Order
	if o.Reference != "" || o.last().Event != "intent" || now.Unix() >= o.Terms.ConfirmBy {
		return errors.New("attempt claim not allowed")
	}
	o.Reference, o.ClaimedAt = o.reference(), now.Unix()
	return st.save(dir, rec)
}

func (st *simulationStore) settle(dir *os.File, rec *simRecord, now time.Time) error {
	o := &rec.Order
	if _, err := st.artifact(o); err != nil {
		return err
	}
	var decision string
	if o.Reference == "" {
		// No claim has ever been persisted. Even a previously admitted copy
		// cannot start a new attempt after its authorization has expired.
		if now.Unix() >= o.Terms.ConfirmBy {
			o.DeliveryUntil = now.Add(24 * time.Hour).Unix()
			o.transition(now, "authorization_expired", "complete", "available", "not-charged")
			return st.save(dir, rec)
		}
		if err := st.claim(dir, rec, now); err != nil {
			return err
		}
		// From this point, a restart cannot prove whether dispatch occurred.
		if err := st.submit(o); err != nil {
			return err
		}
		if !strings.HasPrefix(o.Terms.Scenario, "timeout-") {
			decision = st.lookup(o, true)
		}
	} else if o.last().Event == "review_required" {
		// A known outcome takes precedence over a conflicting local note.
		manual, err := st.review(o)
		if err != nil {
			return err
		}
		if manual == "" {
			return nil
		}
		decision = st.lookup(o, false)
		if decision != "" && decision != manual {
			return errors.New("review conflicts with outcome")
		}
		decision = manual
	} else {
		o.Lookups++
		decision = st.lookup(o, false)
	}
	switch decision {
	case "accepted":
		o.SimulatedCharges = 1
		o.Receipt = o.receipt()
		o.Support = seal.Digest([]byte("simulation-support/v1\n" + o.Receipt))
		o.DeliveryUntil = now.Add(24 * time.Hour).Unix()
		o.transition(now, "confirmed", "complete", "available", "settled")
	case "refused":
		o.DeliveryUntil = now.Add(24 * time.Hour).Unix()
		o.transition(now, "refused", "complete", "available", "refused")
	default:
		event := "unresolved"
		if o.Lookups >= maxSimLookups {
			event = "review_required"
		}
		o.transition(now, event, "complete", "available", "pending")
	}
	return st.save(dir, rec)
}

// A missing charged copy opens one support case. The original receipt remains
// intact. A matching restored archive gets a fresh recovery interval.
func (st *simulationStore) checkDelivery(dir *os.File, rec *simRecord, now time.Time) error {
	o := &rec.Order
	if o.SimulatedCharges != 1 || o.last().Event == "expired" {
		return nil
	}
	_, err := st.artifact(o)
	if err != nil && o.last().Event != "disputed" {
		o.Support = seal.Digest([]byte("simulation-support/v1\n" + o.Receipt))
		o.transition(now, "disputed", "complete", "unavailable", "settled")
	} else if err == nil && o.last().Event == "disputed" {
		o.DeliveryUntil = now.Add(24 * time.Hour).Unix()
		o.transition(now, "restored", "complete", "available", "settled")
	} else {
		return nil
	}
	return st.save(dir, rec)
}

// Reap only private numbered staging names created under the same directory
// lock by save and localio.Publish. Never remove an unrelated entry.
func (st *simulationStore) cleanStaging(dir *os.File, entry os.DirEntry) error {
	for _, prefix := range []string{".argus-", ".sim-order-"} {
		number, ok := strings.CutPrefix(entry.Name(), prefix)
		if !ok || len(number) == 0 || len(number) > 10 || strings.Trim(number, "0123456789") != "" {
			continue
		}
		fi, err := entry.Info()
		if err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm() != 0600 || fi.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
			return errors.New("invalid simulation staging entry")
		}
		if err := os.Remove(filepath.Join(st.dir, entry.Name())); err != nil {
			return err
		}
		return dir.Sync()
	}
	return nil
}
