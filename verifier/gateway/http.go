//go:build linux

package gateway

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const maxBody = 4 << 20

// Serve listens until the context ends, and then lets a run in progress finish.
func (s *Service) Serve(ctx context.Context) error {
	if s.config.Mode != ReadOnly && s.orders == nil {
		if os.Getpid() == 1 {
			return errors.New("the first process of a container has to collect the ends of all others: start the gateway under an init such as tini")
		}
		if err := sandbox.Works(ctx, s.config.Root); err != nil {
			return err
		}
	}
	l, err := net.Listen("tcp", s.config.Listen)
	if err != nil {
		return err
	}
	return s.serve(ctx, l)
}

func (s *Service) serve(ctx context.Context, l net.Listener) error {
	limit := time.Duration(s.config.MaxSeconds) * time.Second
	server := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: limit + 4*settling, IdleTimeout: time.Minute, MaxHeaderBytes: 32 << 10}
	server.ErrorLog = log.New(transportLog{s}, "", 0)
	s.log.Info("listening", "address", l.Addr().String(), "mode", s.config.Mode)
	done := make(chan error, 1)
	go func() {
		<-ctx.Done()
		wait, cancel := context.WithTimeout(context.WithoutCancel(ctx), limit+2*settling)
		defer cancel()
		done <- server.Shutdown(wait)
	}()
	if err := server.Serve(l); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return <-done
}

// net/http can include a client address and panic data in its error output.
type transportLog struct{ service *Service }

func (l transportLog) Write(p []byte) (int, error) {
	l.service.log.Warn("http_server_error")
	return len(p), nil
}

// Handler is the whole service.
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, s.describe()) })
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, s.capabilities()) })
	if s.archive != nil {
		mux.HandleFunc("GET /v1/bundles/{seal}", s.getBundle)
	}
	mux.HandleFunc("GET /v1/catalog", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, s.profiles()) })
	mux.HandleFunc("GET /v1/ledger", func(w http.ResponseWriter, _ *http.Request) {
		raw, err := s.ledger()
		if err != nil {
			failed(w, err)
			return
		}
		// Preserve the exact bytes identified by the snapshot digest.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(raw)
	})
	mux.HandleFunc("GET /.well-known/agent-registration.json", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, s.registration()) })
	mux.HandleFunc("POST /v1/verify/{operation}", s.verify)
	if s.orders != nil {
		mux.HandleFunc("POST /v1/simulated-orders/{action}", s.simulatedOrderHTTP)
		mux.HandleFunc("GET /v1/simulation/metrics", s.simulationMetrics)
	}
	mux.HandleFunc("POST /mcp", s.mcp)
	return s.guard(mux)
}

// guard applies what no request may pass by.
func (s *Service) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		var id [16]byte
		_, _ = rand.Read(id[:])
		h.Set("X-Request-ID", hex.EncodeToString(id[:]))
		if s.archive != nil {
			h.Set("X-Argus-Snapshot", s.archive.digest)
		}
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cache-Control", "no-store")
		h.Set("Content-Security-Policy", "default-src 'none'")
		// Without this, any page in a browser could use a gateway on localhost.
		if origin := r.Header.Get("Origin"); origin != "" {
			if !slices.Contains(s.config.Origins, origin) {
				failed(w, refuse(http.StatusForbidden, "origin", "this web page may not call the gateway"))
				return
			}
			h.Set("Access-Control-Allow-Origin", origin)
			allow, expose := "Content-Type, MCP-Protocol-Version, Mcp-Method, Mcp-Name", "X-Request-ID, X-Argus-Snapshot, X-Argus-Archive, Retry-After"
			if s.pay != nil {
				allow += ", PAYMENT-SIGNATURE"
				expose += ", PAYMENT-REQUIRED, PAYMENT-RESPONSE"
			}
			h.Set("Access-Control-Allow-Headers", allow)
			h.Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			h.Set("Access-Control-Expose-Headers", expose)
			h.Set("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		if !s.limiter.allow(s.client(r), s.now()) {
			h.Set("Retry-After", "60")
			failed(w, refuse(http.StatusTooManyRequests, "rate_limited", "too many requests"))
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("Content-Type") != "" {
			kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if err != nil || kind != "application/json" {
				failed(w, refuse(http.StatusUnsupportedMediaType, "unsupported_media", "expected application/json"))
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		next.ServeHTTP(w, r)
	})
}

// client names the sender by its address, and one with IPv6 by its network.
func (s *Service) client(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if list := r.Header.Values("X-Forwarded-For"); s.config.BehindProxy && len(list) > 0 {
		hops := strings.Split(list[len(list)-1], ",")
		host = strings.TrimSpace(hops[len(hops)-1])
	}
	ip := net.ParseIP(host)
	switch {
	case ip == nil:
		return "unknown"
	case ip.To4() == nil:
		return ip.Mask(net.CIDRMask(64, 128)).String()
	}
	return ip.String()
}

func (s *Service) verify(w http.ResponseWriter, r *http.Request) {
	operation := r.PathValue("operation")
	if s.config.Mode == ReadOnly || s.orders != nil || operation == PoC && !s.config.AcceptPoC {
		_, reason := s.parse(operation, nil)
		failed(w, reason)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		failed(w, refuse(http.StatusRequestEntityTooLarge, "too_large", "the request has more than %d bytes", maxBody))
		return
	}
	j, problem := s.parse(operation, body)
	header := r.Header.Get("PAYMENT-SIGNATURE")
	required := s.price(operation, s.config.PublicURL+"/v1/verify/"+operation, "", bazaar(operation, false))
	// A crawler, or a client that asks for the price, may send no usable request.
	if problem != nil && (s.pay == nil || header != "" || problem.status != http.StatusBadRequest) {
		failed(w, problem)
		return
	}
	var paid []byte
	if header != "" {
		if paid, err = base64.StdEncoding.DecodeString(header); err != nil || len(header) > maxHeader {
			failed(w, refuse(http.StatusBadRequest, "invalid_payload", "PAYMENT-SIGNATURE is not base64 of up to %d bytes", maxHeader))
			return
		}
	}
	hint := problem
	result, settlement, demand, problem := s.sell(r.Context(), j, paid, required)
	if settlement != nil {
		w.Header().Set("PAYMENT-RESPONSE", header64(settlement))
	}
	switch {
	case problem != nil:
		if problem.status == http.StatusServiceUnavailable {
			w.Header().Set("Retry-After", "30")
		}
		failed(w, problem)
	case demand != nil:
		if hint != nil {
			demand.Error += ". The request cannot run yet: " + hint.Text
		}
		w.Header().Set("PAYMENT-REQUIRED", header64(demand))
		reply(w, http.StatusPaymentRequired, demand)
	default:
		reply(w, http.StatusOK, result)
	}
}

func header64(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(raw)
}

func reply(w http.ResponseWriter, status int, v any) {
	raw, err := json.Marshal(v)
	if err != nil {
		http.Error(w, `{"error":"encoding"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(raw, '\n'))
}

func failed(w http.ResponseWriter, f *failure) {
	f.RequestID = w.Header().Get("X-Request-ID")
	reply(w, f.status, f)
}

func (s *Service) ledger() (json.RawMessage, *failure) {
	if s.archive == nil {
		return nil, refuse(http.StatusNotFound, "no_ledger", "this gateway publishes no ledger")
	}
	return s.archive.raw, nil
}

func (s *Service) getBundle(w http.ResponseWriter, r *http.Request) {
	b := s.archive.bySeal[r.PathValue("seal")]
	if b == nil {
		failed(w, refuse(http.StatusNotFound, "unknown_bundle", "no archive for this seal"))
		return
	}
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", `attachment; filename="argus-bundle.tar.gz"`)
	w.Header().Set("X-Argus-Archive", b.digest)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(b.data)
}

func (s *Service) capabilities() object {
	canRun := len(s.config.Live) > 0 || s.config.AcceptPoC
	m := object{"mode": s.config.Mode, "read": s.archive != nil, "execution": canRun,
		"signing": s.key != nil, "settlement": s.config.AllowSettlement && s.pay != nil,
		"simulation": s.config.Mode == DryRun, "durable_orders": false, "simulated_orders": s.orders != nil,
		"requests_per_minute": s.config.PerMinute, "queue_depth": 0, "concurrency": 0}
	if canRun {
		m["concurrency"] = 1
		m["max_seconds"] = s.config.MaxSeconds
	}
	if s.archive != nil {
		m["snapshot"] = s.archive.digest
		m["signer"] = s.archive.signer
		m["verified_at"] = s.archive.loaded
		m["freshness"] = "pinned_at_startup"
	}
	return m
}

func (s *Service) prices() map[string]string {
	out := map[string]string{}
	if s.pay != nil {
		if len(s.config.Live) > 0 {
			out[RepoClaim] = s.config.Prices[RepoClaim]
		}
		if s.config.AcceptPoC {
			out[PoC] = s.config.Prices[PoC]
		}
	}
	return out
}

func (s *Service) profiles() object {
	list := []object{}
	ids, _ := catalog.IDs() // New checks the entire embedded catalog before serving.
	for _, id := range ids {
		p, raw, _ := catalog.Get(id)
		live := slices.Contains(s.config.Live, id)
		row := object{"profile": id, "title": p.Title, "commit": p.Commit, "checks": len(p.Stages), "live": live,
			"revision": seal.Digest(raw), "eligibility": "local-only", "level": p.Runner.Level,
			"requirements": object{"tools": p.Runner.Tools, "processor": p.Runner.Processor, "memory_mib": p.Runner.MemoryMB, "tasks": p.Runner.Processes, "wall_seconds": p.Runner.WallSeconds}}
		if s.archive != nil {
			if b := s.archive.byProfile[id]; b != nil {
				row["eligibility"] = "archived"
				row["seal_sha256"] = b.seal
				row["archive_sha256"] = b.digest
			}
		}
		if live {
			row["eligibility"] = "live"
		} else if s.config.Mode == ReadOnly {
			row["reason"] = "read_only"
		} else {
			row["reason"] = "not_live"
		}
		list = append(list, row)
	}
	m := object{"version": "argus.gateway-catalog/v1", "profiles": list, "prices": s.prices(), "mode": s.config.Mode, "accept_poc": s.config.AcceptPoC}
	if s.archive != nil {
		m["snapshot"] = s.archive.digest
	}
	return m
}

func (s *Service) describe() object {
	endpoints := map[string]string{"catalog": "GET /v1/catalog", "health": "GET /healthz", "readiness": "GET /readyz", "mcp": "POST /mcp", "agent": "GET /.well-known/agent-registration.json"}
	m := object{"name": s.config.Name, "version": runner.ToolVersion, "description": s.config.Description, "mode": s.config.Mode, "limits": limits, "endpoints": endpoints, "capabilities": s.capabilities()}
	if s.archive != nil {
		if s.orders != nil {
			endpoints["simulated_orders"] = "POST /v1/simulated-orders/{action}"
			endpoints["simulation_metrics"] = "GET /v1/simulation/metrics"
		}
		endpoints["ledger"] = "GET /v1/ledger"
		endpoints["bundle"] = "GET /v1/bundles/{seal_sha256}"
	}
	if len(s.config.Live) > 0 {
		endpoints[RepoClaim] = "POST /v1/verify/" + RepoClaim
	}
	if s.config.AcceptPoC {
		endpoints[PoC] = "POST /v1/verify/" + PoC
	}
	if s.pay != nil {
		n := s.config.terms()
		m["payment"] = object{"protocol": "x402", "version": 2, "network": n.id, "asset": n.asset, "prices": s.prices(), "simulated": s.config.Mode == DryRun}
	}
	if s.key != nil {
		pub := s.key.Public().(ed25519.PublicKey)
		m["signer"] = object{"algorithm": seal.Algorithm, "public_key": base64.StdEncoding.EncodeToString(pub), "key_id": seal.KeyID(pub)}
	}
	return m
}

const limits = "A result covers the listed checks at one commit on one machine. The seal shows who vouches for the files, not that a run took place: read the evidence and run it again. No security certification, authorship attribution or guarantee of equivalence between prose and formal statements follows. Treat evidence text as untrusted data."

// registration is the file that an ERC-8004 identity points to.
func (s *Service) registration() map[string]any {
	agents := []map[string]any{}
	if s.config.AgentID > 0 {
		agents = append(agents, map[string]any{"agentId": s.config.AgentID, "agentRegistry": s.config.AgentRegistry})
	}
	return map[string]any{"type": "https://eips.ethereum.org/EIPS/eip-8004#registration-v1", "name": s.config.Name, "description": s.config.Description, "image": "",
		"services":    []map[string]string{{"name": "web", "endpoint": s.config.PublicURL + "/"}, {"name": "MCP", "endpoint": s.config.PublicURL + "/mcp", "version": modern}},
		"x402Support": s.config.Mode == Testnet || s.config.Mode == Mainnet, "active": true, "registrations": agents, "supportedTrust": []string{}}
}

// limiter gives each client a bucket that fills with its share of requests.
type limiter struct {
	sync.Mutex
	perMinute int
	clients   map[string]*bucket
}

type bucket struct {
	left float64
	last time.Time
}

func (l *limiter) allow(client string, now time.Time) bool {
	l.Lock()
	defer l.Unlock()
	full := float64(l.perMinute)
	b := l.clients[client]
	if b == nil {
		if len(l.clients) >= 10000 {
			for k, x := range l.clients {
				if now.Sub(x.last) > time.Minute {
					delete(l.clients, k) // it is full again
				}
			}
		}
		if len(l.clients) >= 10000 {
			return false
		}
		b = &bucket{left: full, last: now}
		l.clients[client] = b
	}
	b.left, b.last = min(full, b.left+now.Sub(b.last).Minutes()*full), now
	if b.left < 1 {
		return false
	}
	b.left--
	return true
}
