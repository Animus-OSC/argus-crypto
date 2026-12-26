//go:build linux

package gateway

import (
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

// Process counters count requests. Store counters below are reconstructed
// separately from committed orders so retries never inflate unique totals.
type simCounters struct {
	requests, rejected, storage, failedWrites, elapsedMicros atomic.Uint64
}

func (s *Service) simulatedOrder(r *http.Request, action string, body []byte) (*simView, []byte, *failure) {
	start := time.Now()
	order, archive, f := s.simulatedOrderRequest(r, action, body)
	if s.orders != nil {
		c := &s.orders.counters
		c.requests.Add(1)
		code := "ok"
		if f != nil {
			code = f.Code
			c.rejected.Add(1)
			if code == "simulation_unavailable" {
				c.storage.Add(1)
			}
		}
		label := "invalid"
		for _, op := range simOperations {
			if op.action == action {
				label = action
				break
			}
		}
		elapsed := uint64(time.Since(start).Microseconds())
		c.elapsedMicros.Add(elapsed)
		s.log.Info("simulation_request", "operation", label, "outcome", code, "elapsed_us", elapsed)
	}
	return order, archive, f
}

// Only registered on the private loopback simulation listener. Values have
// fixed names and no caller-controlled labels or per-order identifiers.
func (s *Service) simulationMetrics(w http.ResponseWriter, r *http.Request) {
	totals, err := s.simTotals(r)
	if err != nil {
		w.Header().Set("Retry-After", "5")
		failed(w, refuse(503, "simulation_unavailable", "cannot read private simulation counters"))
		return
	}
	c := &s.orders.counters
	reply(w, 200, object{
		"version": "argus.simulation-metrics/v1", "store": totals,
		"process": object{"requests": c.requests.Load(), "rejected": c.rejected.Load(),
			"storage_failures": c.storage.Load(), "http_archive_write_failures": c.failedWrites.Load(),
			"request_time_us": c.elapsedMicros.Load()},
	})
}

func (s *Service) simTotals(r *http.Request) (map[string]int64, error) {
	st := s.orders
	lock, err := st.lock(r.Context())
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	entries, err := os.ReadDir(st.dir)
	if err != nil {
		return nil, err
	}
	m := map[string]int64{"orders": 0, "completed_copies": 0, "attempt_claims": 0, "simulated_charges": 0,
		"refused": 0, "pending": 0, "oldest_pending_seconds": 0, "needs_review": 0, "disputes": 0,
		"cancelled": 0, "expired": 0, "lookups": 0}
	now := s.now().Unix()
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || !snapshotPattern.MatchString(id) {
			continue
		}
		rec, err := st.read(id)
		if err != nil {
			return nil, err
		}
		if rec == nil {
			return nil, os.ErrNotExist
		}
		o := &rec.Order
		last := o.last()
		m["orders"]++
		if last.Execution == "complete" {
			m["completed_copies"]++
		}
		if o.Reference != "" {
			m["attempt_claims"]++
		}
		m["simulated_charges"] += int64(o.SimulatedCharges)
		m["lookups"] += int64(o.Lookups)
		if last.Settlement == "refused" {
			m["refused"]++
		}
		if last.Settlement == "pending" {
			m["pending"]++
			for _, step := range o.History {
				if step.Settlement == "pending" {
					m["oldest_pending_seconds"] = max(m["oldest_pending_seconds"], now-step.At)
					break
				}
			}
		}
		switch last.Event {
		case "review_required":
			m["needs_review"]++
		case "disputed":
			m["disputes"]++
		case "cancelled":
			m["cancelled"]++
		case "expired":
			m["expired"]++
		}
	}
	return m, nil
}
