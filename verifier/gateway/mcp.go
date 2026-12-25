//go:build linux

package gateway

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/runner"
)

// The gateway speaks the stateless protocol of 2026-07-28, and to older clients
// the parts of its predecessors that a server without sessions needs.
const (
	modern        = "2026-07-28"
	metaVersion   = "io.modelcontextprotocol/protocolVersion"
	metaClient    = "io.modelcontextprotocol/clientCapabilities"
	metaServer    = "io.modelcontextprotocol/serverInfo"
	metaPayment   = "x402/payment"
	metaSettled   = "x402/payment-response"
	listLifetime  = 3600000 // milliseconds that a client may keep a list
	instructions  = "verify_poc and verify_repo_claim cost money: without a payment they answer with x402 terms. list_profiles and read_ledger are free. " + limits
	schemaDialect = "https://json-schema.org/draft/2020-12/schema"
)

var legacy = []string{"2025-11-25", "2025-06-18", "2025-03-26"}

// Codes of JSON-RPC and of the protocol.
const (
	parseError     = -32700
	invalidRequest = -32600
	unknownMethod  = -32601
	invalidParams  = -32602
	headerMismatch = -32020
	unsupported    = -32022
)

type object = map[string]any

func text(description string) object {
	return object{"type": "string", "description": description}
}

func list(items object, description string) object {
	return object{"type": "array", "items": items, "description": description}
}

var pocSchema = object{"type": "object", "additionalProperties": false, "required": []string{"version", "title", "kind", "tests", "claims", "files"}, "properties": object{
	"version":   object{"type": "string", "const": "argus.poc-request/v1"},
	"title":     text("One line that names the problem"),
	"kind":      object{"type": "string", "enum": []string{"forge", "forge-fork", "cargo", "go"}, "description": "forge-fork needs the file anvil-state.json, as anvil --dump-state writes it, since the sandbox has no network"},
	"toolchain": text("The version of solc, Rust or Go; empty for the default"),
	"chain":     text("The chain ID of a forge-fork; empty otherwise"),
	"tests":     list(object{"type": "string"}, "The names of all tests that will report"),
	"claims": list(object{"type": "object", "additionalProperties": false, "required": []string{"id", "text", "tests"}, "properties": object{
		"id": text("A short name"), "text": text("What the tests show"), "tests": list(object{"type": "string"}, "The tests that this claim relies on")}}, "What the proof of concept is said to show"),
	"files": object{"type": "object", "additionalProperties": object{"type": "string"}, "description": "Path and text of every file"},
}}

var claimSchema = object{"type": "object", "additionalProperties": false, "required": []string{"profile"}, "properties": object{"profile": text("A name from list_profiles with live true")}}

var about = map[string]string{
	RepoClaim: "Runs the reviewed checks of a pinned research repository in a sandbox and compares them with the claims of its text. Returns a verdict and a signed bundle that verifies offline.",
	PoC:       "Runs a proof of concept (Foundry, Foundry on a saved fork, Rust or Go) twice in a sandbox without network and compares its tests with what it claims. Returns a verdict and a signed bundle that verifies offline.",
}

var example = map[string]object{
	RepoClaim: {"profile": "crypto-notes/000010/quick"},
	PoC: {"version": "argus.poc-request/v1", "title": "A withdrawal can be entered again", "kind": "forge", "tests": []string{"test/A.t.sol:ATest/testDrain()"},
		"claims": []object{{"id": "drain", "text": "Anyone can empty the vault.", "tests": []string{"test/A.t.sol:ATest/testDrain()"}}}, "files": object{"foundry.toml": "...", "src/Vault.sol": "...", "test/A.t.sol": "..."}},
}

var toolNames = map[string]string{RepoClaim: "verify_repo_claim", PoC: "verify_poc"}

// bazaar is the discovery extension of x402. Facilitators check info against
// schema before they list a service.
func bazaar(operation string, tool bool) map[string]any {
	output := object{"type": "json", "example": object{"version": ResultVersion, "verdict": "VERIFIED_WITH_EXEMPTIONS", "payment": "settled"}}
	outputSchema := object{"type": "object", "properties": object{"type": object{"type": "string"}, "example": object{"type": "object"}}, "required": []string{"type"}}
	input := object{"type": "http", "method": "POST", "bodyType": "json", "body": example[operation]}
	inputSchema := object{"type": "object", "additionalProperties": false, "required": []string{"type", "method", "bodyType", "body"}, "properties": object{
		"type": object{"type": "string", "const": "http"}, "method": object{"type": "string", "enum": []string{"POST"}}, "bodyType": object{"type": "string", "enum": []string{"json"}}, "body": object{"type": "object"}}}
	if tool {
		input = object{"type": "mcp", "toolName": toolNames[operation], "description": about[operation], "transport": "streamable-http", "inputSchema": claimSchema, "example": example[operation]}
		if operation == PoC {
			input["inputSchema"] = pocSchema
		}
		inputSchema = object{"type": "object", "additionalProperties": false, "required": []string{"type", "toolName", "inputSchema"}, "properties": object{
			"type": object{"type": "string", "const": "mcp"}, "toolName": object{"type": "string"}, "description": object{"type": "string"}, "transport": object{"type": "string", "enum": []string{"streamable-http", "sse"}}, "inputSchema": object{"type": "object"}, "example": object{"type": "object"}}}
	}
	return map[string]any{"bazaar": object{"info": object{"input": input, "output": output},
		"schema": object{"$schema": schemaDialect, "type": "object", "properties": object{"input": inputSchema, "output": outputSchema}, "required": []string{"input"}}}}
}

// tools lists what the server offers, always in this order.
func (s *Service) tools() []object {
	paid := func(operation string) string {
		if s.pay == nil {
			return about[operation]
		}
		return about[operation] + " Paid with x402: a call without payment returns the terms."
	}
	closed := object{"readOnlyHint": true, "openWorldHint": false}
	return []object{
		{"name": "list_profiles", "description": "Lists the reviewed profiles, and which of them this gateway runs on request.", "inputSchema": object{"type": "object", "additionalProperties": false}, "annotations": closed},
		{"name": "read_ledger", "description": "Returns the last sealed results: all verdicts, or one entry with its claims, exemptions and reasons.", "annotations": closed,
			"inputSchema": object{"type": "object", "additionalProperties": false, "properties": object{"profile": text("A name from list_profiles; leave it out for all verdicts")}}},
		{"name": toolNames[PoC], "description": paid(PoC), "inputSchema": pocSchema, "annotations": closed},
		{"name": toolNames[RepoClaim], "description": paid(RepoClaim), "inputSchema": claimSchema, "annotations": closed},
	}
}

type rpc struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcFault struct {
	status int
	Code   int    `json:"code"`
	Text   string `json:"message"`
	Data   any    `json:"data,omitempty"`
}

func (s *Service) mcp(w http.ResponseWriter, r *http.Request) {
	answer := func(status int, id json.RawMessage, key string, value any) {
		if id == nil {
			id = json.RawMessage("null")
		}
		reply(w, status, object{"jsonrpc": "2.0", "id": id, key: value})
	}
	fail := func(id json.RawMessage, f rpcFault) { answer(f.status, id, "error", f) }
	raw, err := io.ReadAll(r.Body)
	if err != nil || !wire.Unique(raw, 32) {
		fail(nil, rpcFault{http.StatusBadRequest, parseError, "the body is not one JSON value within the limit", nil})
		return
	}
	var m rpc
	if json.Unmarshal(raw, &m) != nil || m.Version != "2.0" || m.Method == "" || len(m.ID) > 0 && (m.ID[0] == '{' || m.ID[0] == '[' || len(m.ID) > 200) {
		fail(nil, rpcFault{http.StatusBadRequest, invalidRequest, "not a JSON-RPC 2.0 request", nil})
		return
	}
	if len(m.ID) == 0 || bytes.Equal(m.ID, []byte("null")) {
		w.WriteHeader(http.StatusAccepted) // a notification
		return
	}
	var params struct {
		Name      string                     `json:"name"`
		Arguments json.RawMessage            `json:"arguments"`
		Version   string                     `json:"protocolVersion"`
		Meta      map[string]json.RawMessage `json:"_meta"`
	}
	if len(m.Params) > 0 && json.Unmarshal(m.Params, &params) != nil {
		fail(m.ID, rpcFault{http.StatusBadRequest, invalidParams, "invalid params", nil})
		return
	}
	current, fault := era(r.Header, m.Method, params.Name, params.Meta)
	if fault != nil {
		fail(m.ID, *fault)
		return
	}
	info := object{"name": "argus-verify", "title": s.config.Name, "version": runner.ToolVersion}
	send := func(result object) {
		if current {
			result["resultType"] = "complete"
			meta, _ := result["_meta"].(object)
			if meta == nil {
				meta = object{}
			}
			meta[metaServer] = info
			result["_meta"] = meta
		}
		answer(http.StatusOK, m.ID, "result", result)
	}
	switch {
	case current && m.Method == "server/discover":
		send(object{"supportedVersions": append([]string{modern}, legacy...), "capabilities": object{"tools": object{}}, "instructions": instructions, "ttlMs": listLifetime, "cacheScope": "public"})
	case !current && m.Method == "initialize":
		version := legacy[0]
		if slices.Contains(legacy, params.Version) {
			version = params.Version
		}
		send(object{"protocolVersion": version, "capabilities": object{"tools": object{}}, "serverInfo": info, "instructions": instructions})
	case !current && m.Method == "ping":
		send(object{})
	case m.Method == "tools/list":
		result := object{"tools": s.tools()}
		if current {
			result["ttlMs"], result["cacheScope"] = listLifetime, "public"
		}
		send(result)
	case m.Method == "tools/call":
		if !slices.ContainsFunc(s.tools(), func(t object) bool { return t["name"] == params.Name }) {
			fail(m.ID, rpcFault{http.StatusBadRequest, invalidParams, "unknown tool", nil})
			return
		}
		send(s.call(r, params.Name, params.Arguments, params.Meta[metaPayment]))
	default:
		status := http.StatusOK
		if current {
			status = http.StatusNotFound
		}
		fail(m.ID, rpcFault{status, unknownMethod, "unknown method", nil})
	}
}

// era tells the current protocol from the older ones, whose clients send no
// _meta, and checks what the current one demands of headers.
func era(h http.Header, method, name string, meta map[string]json.RawMessage) (bool, *rpcFault) {
	version := h.Get("MCP-Protocol-Version")
	var stated string
	_ = json.Unmarshal(meta[metaVersion], &stated)
	bad := func(code int, text string, data any) (bool, *rpcFault) {
		return false, &rpcFault{http.StatusBadRequest, code, text, data}
	}
	if stated == "" && (method == "initialize" || version == "" || slices.Contains(legacy, version)) {
		return false, nil
	}
	switch {
	case version == "":
		return bad(headerMismatch, "the header MCP-Protocol-Version is missing", nil)
	case version != modern:
		return bad(unsupported, "unsupported protocol version", object{"supported": append([]string{modern}, legacy...), "requested": clip(version)})
	case stated == "" || meta[metaClient] == nil:
		return bad(invalidParams, "_meta needs "+metaVersion+" and "+metaClient, nil)
	case stated != version:
		return bad(headerMismatch, "MCP-Protocol-Version differs from the body", nil)
	case h.Get("Mcp-Method") != method:
		return bad(headerMismatch, "Mcp-Method is missing or differs from the body", nil)
	case method == "tools/call" && h.Get("Mcp-Name") != name:
		return bad(headerMismatch, "Mcp-Name is missing or differs from the body", nil)
	}
	return true, nil
}

func (s *Service) call(r *http.Request, name string, arguments, payment json.RawMessage) object {
	structured := func(v any, bad bool) object {
		raw, err := json.Marshal(v)
		if err != nil {
			raw, bad = []byte(`{"error":"encoding"}`), true
		}
		return object{"content": []object{{"type": "text", "text": string(raw)}}, "structuredContent": json.RawMessage(raw), "isError": bad}
	}
	if len(arguments) == 0 {
		arguments = json.RawMessage("{}")
	}
	switch name {
	case "list_profiles":
		return structured(s.profiles(), false)
	case "read_ledger":
		return s.readLedger(arguments, structured)
	}
	operation := PoC
	if name == toolNames[RepoClaim] {
		operation = RepoClaim
	}
	j, problem := s.parse(operation, arguments)
	if problem != nil && (s.pay == nil || len(payment) > 0 || problem.status != http.StatusBadRequest) {
		return structured(problem, true)
	}
	result, settlement, demand, problem := s.sell(r.Context(), j, payment, s.price(operation, s.config.PublicURL+"/mcp", "", bazaar(operation, true)))
	var out object
	switch {
	case problem != nil:
		out = structured(problem, true)
	case demand != nil:
		out = structured(demand, true)
	default:
		// The bundle travels as a file, so that it does not fill a model's context.
		bundle := result.Bundle
		result.Bundle = nil
		out = structured(result, false)
		out["content"] = []object{{"type": "text", "text": summary(result)}, {"type": "resource", "resource": object{"uri": "argus://bundle/" + result.Assessment.RunID + ".tar.gz", "mimeType": "application/gzip", "blob": base64.StdEncoding.EncodeToString(bundle)}}}
	}
	if settlement != nil {
		out["_meta"] = object{metaSettled: settlement}
	}
	return out
}

func summary(r *Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s, commit %s\n", r.Verdict, r.Assessment.Profile, r.Assessment.Commit)
	for _, reason := range r.Assessment.Reasons {
		fmt.Fprintf(&b, "- %s\n", reason)
	}
	for _, e := range r.Assessment.Exemptions {
		fmt.Fprintf(&b, "- exemption %s x%d in %s: %s\n", e.Kind, e.Count, e.Where, e.Detail)
	}
	fmt.Fprintf(&b, "Sealed by %s. The attached tar.gz holds the evidence; argus-verify verify-seal checks it.\n%s", r.Seal.Signature.KeyID, limits)
	return b.String()
}

func (s *Service) readLedger(arguments json.RawMessage, structured func(any, bool) object) object {
	var a struct {
		Profile string `json:"profile"`
	}
	if json.Unmarshal(arguments, &a) != nil {
		return structured(refuse(http.StatusBadRequest, "invalid_request", "the argument is a profile, or nothing"), true)
	}
	raw, problem := s.ledger()
	if problem != nil {
		return structured(problem, true)
	}
	var l struct {
		Commit  string            `json:"commit"`
		Signer  string            `json:"signer"`
		Entries []json.RawMessage `json:"entries"`
	}
	if json.Unmarshal(raw, &l) != nil {
		return structured(refuse(http.StatusInternalServerError, "no_ledger", "the ledger is unreadable"), true)
	}
	type row struct {
		Profile  string      `json:"profile"`
		Verdict  gap.Verdict `json:"verdict"`
		SealedAt string      `json:"sealed_at"`
	}
	rows := []row{}
	for _, e := range l.Entries {
		var x row
		if json.Unmarshal(e, &x) != nil {
			continue
		}
		if a.Profile != "" && x.Profile == a.Profile {
			return structured(e, false)
		}
		rows = append(rows, x)
	}
	if a.Profile != "" {
		return structured(refuse(http.StatusNotFound, "unknown_profile", "the ledger has no such entry"), true)
	}
	return structured(object{"commit": l.Commit, "signer": l.Signer, "entries": rows}, false)
}
