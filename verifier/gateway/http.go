//go:build linux

package gateway

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

const maxBody = 4 << 20

// Serve listens until the context ends, and then lets a run in progress finish.
func (s *Service) Serve(ctx context.Context) error {
	if os.Getpid() == 1 {
		return errors.New("the first process of a container has to collect the ends of all others: start the gateway under an init such as tini")
	}
	if err := sandbox.Works(ctx, s.config.Root); err != nil {
		return err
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
	s.log.Info("listening", "address", l.Addr().String(), "mode", s.config.Mode, "signer", seal.KeyID(s.key.Public().(ed25519.PublicKey)))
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

// Handler is the whole service.
func (s *Service) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, s.describe()) })
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/catalog", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, s.profiles()) })
	mux.HandleFunc("GET /v1/ledger", func(w http.ResponseWriter, _ *http.Request) {
		raw, err := s.ledger()
		if err != nil {
			failed(w, err)
			return
		}
		reply(w, http.StatusOK, raw)
	})
	mux.HandleFunc("GET /.well-known/agent-registration.json", func(w http.ResponseWriter, _ *http.Request) { reply(w, http.StatusOK, s.registration()) })
	mux.HandleFunc("POST /v1/verify/{operation}", s.verify)
	mux.HandleFunc("POST /mcp", s.mcp)
	return s.guard(mux)
}

// guard applies what no request may pass by.
func (s *Service) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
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
			h.Set("Access-Control-Allow-Headers", "Content-Type, PAYMENT-SIGNATURE, MCP-Protocol-Version, Mcp-Method, Mcp-Name")
			h.Set("Access-Control-Expose-Headers", "PAYMENT-REQUIRED, PAYMENT-RESPONSE")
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

func failed(w http.ResponseWriter, f *failure) { reply(w, f.status, f) }

// ledger returns the file that argus-verify ledger wrote.
func (s *Service) ledger() (json.RawMessage, *failure) {
	if s.config.Ledger == "" {
		return nil, refuse(http.StatusNotFound, "no_ledger", "this gateway publishes no ledger")
	}
	raw, err := localio.Read(filepath.Join(s.config.Ledger, "ledger.json"), 16<<20)
	if err != nil || !json.Valid(raw) {
		return nil, refuse(http.StatusInternalServerError, "no_ledger", "the ledger is unreadable")
	}
	return raw, nil
}

type listed struct {
	Profile string `json:"profile"`
	Title   string `json:"title"`
	Commit  string `json:"commit"`
	Checks  int    `json:"checks"`
	Live    bool   `json:"live"` // whether this gateway runs it on request
}

func (s *Service) profiles() map[string]any {
	list := []listed{}
	ids, err := catalog.IDs()
	if err == nil {
		for _, id := range ids {
			if p, _, err := catalog.Get(id); err == nil {
				list = append(list, listed{id, p.Title, p.Commit, len(p.Stages), slices.Contains(s.config.Live, id)})
			}
		}
	}
	return map[string]any{"version": "argus.gateway-catalog/v1", "profiles": list, "prices": s.config.Prices, "mode": s.config.Mode, "accept_poc": s.config.AcceptPoC}
}

// describe is for people and crawlers that open the address.
func (s *Service) describe() map[string]any {
	n := s.config.terms()
	return map[string]any{"name": s.config.Name, "description": s.config.Description, "mode": s.config.Mode,
		"payment": map[string]any{"protocol": "x402", "version": 2, "network": n.id, "asset": n.asset, "prices": s.config.Prices},
		"signer":  map[string]string{"algorithm": seal.Algorithm, "public_key": base64.StdEncoding.EncodeToString(s.key.Public().(ed25519.PublicKey)), "key_id": seal.KeyID(s.key.Public().(ed25519.PublicKey))},
		"endpoints": map[string]string{"catalog": "GET /v1/catalog", "ledger": "GET /v1/ledger", RepoClaim: "POST /v1/verify/" + RepoClaim, PoC: "POST /v1/verify/" + PoC,
			"mcp": "POST /mcp", "agent": "GET /.well-known/agent-registration.json"},
		"limits": limits}
}

const limits = "A result covers the listed checks at one commit on one machine. The seal shows who vouches for the files, not that a run took place: read the evidence and run it again. It is no audit and no advice."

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
