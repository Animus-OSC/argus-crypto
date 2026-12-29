//go:build linux

package gateway

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

var testToken = strings.Repeat("e7", 32)

const failedFixture = "crypto-notes/000007/quick"

func simConfig(t *testing.T) Config {
	t.Helper()
	c := sample(t, "read-only")
	c.Mode = DryRun
	c.SimulationStore = t.TempDir()
	if err := os.Chmod(c.SimulationStore, 0700); err != nil {
		t.Fatal(err)
	}
	c.PerMinute = 1000
	return c
}

func (d *desk) order(action string, args object, token string) *httptest.ResponseRecorder {
	raw, _ := json.Marshal(args)
	return d.post("/v1/simulated-orders/"+action, string(raw), "", "Authorization", "Bearer "+token)
}

func simArgs(id int, kv ...string) object {
	o := object{"order_id": fmt.Sprintf("%064x", id)}
	if len(kv) == 2 {
		o[kv[0]] = kv[1]
	}
	return o
}

func (d *desk) requestState(t *testing.T, action string, id int, kv ...string) simView {
	t.Helper()
	w := d.order(action, simArgs(id, kv...), testToken)
	var v simView
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Version != simVersion || len(v.History) == 0 {
		t.Fatalf("%s: %d %.200s", action, w.Code, w.Body)
	}
	if strings.Contains(w.Body.String(), testToken) || strings.Contains(w.Body.String(), "owner_sha256") || w.Header().Get("PAYMENT-RESPONSE") != "" {
		t.Fatalf("%s: leaked credentials or payment", action)
	}
	return v
}

func TestSimulationConcurrentAndRestart(t *testing.T) {
	c := simConfig(t)
	d := reader(t, c)
	if d.orders == nil || !strings.Contains(d.getPage("/").Body.String(), `"simulated_orders":true`) {
		t.Fatal("missing simulation service")
	}
	q := d.requestState(t, "quote", 1, "profile", failedFixture)
	again := d.requestState(t, "quote", 1, "profile", failedFixture)
	if q.QuoteHash != again.QuoteHash || q.last().Event != "quoted" || q.SimulatedCharges != 0 {
		t.Fatal("unstable quote")
	}
	if d.order("quote", simArgs(1, "profile", profile), testToken).Code != 409 {
		t.Fatal("conflicting request admitted")
	}
	if d.order("confirm", simArgs(1, "quote_sha256", "different"), testToken).Code != 409 {
		t.Fatal("changed terms admitted")
	}
	if d.order("result", simArgs(1), testToken).Code != 409 {
		t.Fatal("delivered before confirmation")
	}
	for _, action := range []string{"confirm", "status", "result", "cancel"} {
		args := simArgs(1)
		if action == "confirm" {
			args["quote_sha256"] = q.QuoteHash
		}
		if d.order(action, args, strings.Repeat("b", 64)).Code != 404 {
			t.Error("wrong caller", action)
		}
		if d.order(action, args, "").Code != 401 {
			t.Error("missing credential", action)
		}
	}
	if d.post("/v1/verify/repo-claim", claimed, "").Code != 403 {
		t.Error("simulation exposes execution")
	}
	// Distinct services hold distinct in-memory state, but share the same
	// durable store. Concurrent retries must resolve to one record.
	peers := []*desk{d, reader(t, c)}
	args := simArgs(1, "quote_sha256", q.QuoteHash)
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Go(func() {
			w := peers[i%2].order("confirm", args, testToken)
			var v simView
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.SimulatedCharges != 1 || len(v.History) != 4 || v.last().Event != "confirmed" || v.Receipt == "" {
				t.Errorf("retry %d: code %d %.100s", i, w.Code, w.Body)
			}
		})
	}
	wg.Wait()
	prior := d.requestState(t, "status", 1)
	if d.order("cancel", simArgs(1), testToken).Code != 409 {
		t.Fatal("cancellation after completion")
	}
	lost := d.order("result", simArgs(1), testToken)
	after := reader(t, c)
	recovered := after.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash)
	if prior.Receipt != recovered.Receipt || recovered.SimulatedCharges != 1 || len(recovered.History) != 4 {
		t.Fatal("duplicate settlement")
	}
	replay := after.order("result", simArgs(1), testToken)
	if replay.Code != 200 || !bytes.Equal(replay.Body.Bytes(), lost.Body.Bytes()) || seal.Digest(replay.Body.Bytes()) != q.Terms.Archive {
		t.Fatal("replay mismatch")
	}
	raw, err := os.ReadFile(after.orders.path(q.Terms.ID, ".json"))
	if err != nil || bytes.Contains(raw, []byte(testToken)) {
		t.Error("credential in storage", err)
	}
	// The same credential and order identity also work over MCP.
	code, answer := after.ask(t, "tools/call", "sim_order_result", object{"name": "sim_order_result", "arguments": simArgs(1)}, "Authorization", "Bearer "+testToken)
	var tool toolResult
	if code != 200 || json.Unmarshal(answer.Result, &tool) != nil || tool.IsError || len(tool.Content) != 2 || tool.Content[1].Resource.Blob != base64.StdEncoding.EncodeToString(replay.Body.Bytes()) {
		t.Fatal("MCP delivery differs")
	}
}

// Stop at each durable boundary using the same primitive as the request
// handler. Reopen the store from disk with no in-memory order state.
func TestSimulationInterruptedConfirmation(t *testing.T) {
	c := simConfig(t)
	d := reader(t, c)
	for id, cut := range []string{"quoted", "authorized", "bundle", "intent", "confirmed"} {
		t.Run(cut, func(t *testing.T) {
			q := d.requestState(t, "quote", id, "profile", failedFixture)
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
			for rec.Order.last().Event != cut {
				if cut == "bundle" && rec.Order.last().Event == "authorized" {
					if err := localio.Publish(st.path(q.Terms.ID, ".tar.gz"), d.archive.byProfile[q.Terms.Profile].data); err != nil {
						t.Fatal(err)
					}
					break
				}
				if err := st.advance(f, rec, d.archive, d.now()); err != nil {
					t.Fatal(err)
				}
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
			restarted := reader(t, c)
			recovered := restarted.requestState(t, "confirm", id, "quote_sha256", q.QuoteHash)
			if recovered.SimulatedCharges != 1 || len(recovered.History) != 4 || recovered.Receipt == "" {
				t.Fatal("incorrect recovery", recovered)
			}
			if b := restarted.order("result", simArgs(id), testToken); b.Code != 200 || seal.Digest(b.Body.Bytes()) != q.Terms.Archive {
				t.Fatal("wrong restored result")
			}
		})
	}
}

func TestSimulationNoChargeOrLostArtifact(t *testing.T) {
	c := simConfig(t)
	d := reader(t, c)
	for i, p := range []string{"crypto-notes/000001/quick", "crypto-notes/000013/quick"} {
		q := d.requestState(t, "quote", i, "profile", p)
		v := d.requestState(t, "confirm", i, "quote_sha256", q.QuoteHash)
		if v.SimulatedCharges != 0 || v.last().Settlement != "not-charged" || d.order("result", simArgs(i), testToken).Code != 200 {
			t.Errorf("incorrect no-charge handling for %s", p)
		}
	}
	q := d.requestState(t, "quote", 3, "profile", failedFixture)
	if err := os.WriteFile(d.orders.path(q.Terms.ID, ".tar.gz"), []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	invalid := d.order("confirm", simArgs(3, "quote_sha256", q.QuoteHash), testToken)
	if invalid.Code != 503 || invalid.Header().Get("Retry-After") == "" || d.requestState(t, "status", 3).SimulatedCharges != 0 {
		t.Fatal("settlement after interrupted upload")
	}
	q4 := d.requestState(t, "quote", 4, "profile", failedFixture)
	if v := d.requestState(t, "cancel", 4); v.last().Event != "cancelled" {
		t.Error("cancel refused")
	}
	if d.order("confirm", simArgs(4, "quote_sha256", q4.QuoteHash), testToken).Code != 409 {
		t.Error("cancelled order settled")
	}
	quota := c.SimulationStore + "/quota"
	if err := os.WriteFile(quota, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(quota, maxSimStorage); err != nil {
		t.Fatal(err)
	}
	if w := d.order("quote", simArgs(5, "profile", failedFixture), testToken); w.Code != 503 {
		t.Error("accepted at capacity")
	}
	now := d.now()
	d.now = func() time.Time { return now.Add(25 * time.Hour) }
	if expired := d.requestState(t, "status", 0); expired.last().Event != "expired" {
		t.Error("expired order still available")
	}
	if w := d.order("result", simArgs(0), testToken); w.Code != 410 {
		t.Error("expired result", w.Code)
	}
	if _, err := os.Stat(d.orders.path(fmt.Sprintf("%064x", 0), ".tar.gz")); !os.IsNotExist(err) {
		t.Error("private artifact retained after expiry")
	}
}

func TestSimulationConfiguration(t *testing.T) {
	for name, change := range map[string]func(*Config){
		"provider":       func(c *Config) { c.Facilitator = "https://example.org" },
		"payment":        func(c *Config) { c.AllowSettlement = true },
		"worker":         func(c *Config) { c.Live = []string{profile} },
		"private key":    func(c *Config) { c.Key = "key" },
		"public address": func(c *Config) { c.Listen = "0.0.0.0:1000" },
		"proxy":          func(c *Config) { c.BehindProxy = true },
		"another mode":   func(c *Config) { c.Mode = ReadOnly },
		"web pages":      func(c *Config) { c.Origins = []string{"https://example.org"} },
	} {
		c := simConfig(t)
		change(&c)
		if c.check() == nil {
			t.Error("accepted", name)
		}
	}
	c := simConfig(t)
	if err := os.Chmod(c.SimulationStore, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := openSimulationStore(c.SimulationStore, c.Ledger, time.Now()); err == nil {
		t.Error("world-readable store")
	}
}

func TestSimulationPendingAndExpiredQuote(t *testing.T) {
	c := simConfig(t)
	c.SimulationOutcome = "timeout-accepted"
	d := reader(t, c)
	q := d.requestState(t, "quote", 1, "profile", failedFixture)
	other := d.requestState(t, "quote", 2, "profile", failedFixture)
	st := d.orders
	dir, err := st.lock(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	rec, err := st.read(q.Terms.ID)
	if err != nil || rec == nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := st.advance(dir, rec, d.archive, d.now()); err != nil {
			t.Fatal(err)
		}
	}
	if err := dir.Close(); err != nil {
		t.Fatal(err)
	}
	now := d.now()
	d.now = func() time.Time { return now.Add(25 * time.Hour) }
	if d.order("confirm", simArgs(2, "quote_sha256", other.QuoteHash), testToken).Code != 410 {
		t.Fatal("unconfirmed quote survived expiry")
	}
	v := d.requestState(t, "status", 1)
	if v.last().Settlement != "pending" || v.SimulatedCharges != 0 || d.order("result", simArgs(1), testToken).Code != 200 {
		t.Fatal("lost pending result")
	}
	v = d.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash)
	if v.SimulatedCharges != 1 || v.DeliveryUntil <= d.now().Unix() || d.order("result", simArgs(1), testToken).Code != 200 {
		t.Fatal("settled without recovery interval")
	}
}

func TestSimulationStorageAndProtocolRefusals(t *testing.T) {
	c := simConfig(t)
	d := reader(t, c)
	if d.post("/v1/simulated-orders/quote", strings.Repeat(" ", maxSimRequest+1), "", "Authorization", "Bearer "+testToken).Code != 413 {
		t.Fatal("oversized request accepted")
	}
	if d.order("quote", object{"order_id": "x", "profile": profile}, testToken).Code != 400 {
		t.Fatal("invalid identifier")
	}
	args := simArgs(1, "profile", failedFixture)
	raw, _ := json.Marshal(args)
	if d.post("/v1/simulated-orders/quote", string(raw), "not-a-payment", "Authorization", "Bearer "+testToken).Code != 400 {
		t.Fatal("external payment accepted")
	}
	if d.order("quote", args, args["order_id"].(string)).Code != 400 {
		t.Fatal("ID reused as credential")
	}
	q := d.requestState(t, "quote", 1, "profile", failedFixture)
	v := d.requestState(t, "confirm", 1, "quote_sha256", q.QuoteHash)
	if err := os.WriteFile(d.orders.path(v.Terms.ID, ".json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if d.order("quote", args, testToken).Code != 503 {
		t.Fatal("overwrote broken state")
	}
	if err := os.Remove(d.orders.path(v.Terms.ID, ".json")); err != nil {
		t.Fatal(err)
	}
	if d.order("quote", args, testToken).Code != 503 {
		t.Fatal("rebound orphan")
	}
}
