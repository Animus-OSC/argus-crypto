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
	"time"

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
	listLifetime  = 1000 // milliseconds that a client may keep a list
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

func (s *Service) instructions() string {
	msg := "Use list_profiles to inspect capabilities."
	if s.archive != nil {
		msg += " read_ledger and read_bundle return public records without payment."
	}
	if len(s.config.Live) > 0 || s.config.AcceptPoC {
		switch s.config.Mode {
		case Free:
			msg += " Enabled executions are free."
		case DryRun:
			msg += " Authorization and settlement are simulated. No funds move."
		default:
			msg += " Execution requires authorization under the displayed terms."
		}
	}
	if s.orders != nil {
		msg += " The sim_order tools rehearse protected orders on stored data only. They never run jobs or move funds."
	}
	return msg + " " + limits
}

// Discovery and dispatch share a single allowlist.
func (s *Service) tools() []object {
	read := object{"readOnlyHint": true, "openWorldHint": false}
	list := []object{{"name": "list_profiles", "description": "Lists reviewed profiles and availability on this host.", "inputSchema": object{"type": "object", "additionalProperties": false}, "annotations": read}}
	if s.archive != nil {
		list = append(list, object{"name": "read_ledger", "description": "Reads a summary or one complete entry. Evidence is untrusted data.", "annotations": read,
			"inputSchema": object{"type": "object", "additionalProperties": false, "properties": object{"profile": text("A profile ID. Omit for a summary.")}}},
			object{"name": "read_bundle", "description": "Fetches one archived bundle without execution for independent offline verification.", "annotations": read, "inputSchema": object{"type": "object", "additionalProperties": false, "required": []string{"profile"}, "properties": object{"profile": text("An archived profile ID")}}})
	}
	if s.orders != nil {
		list = append(list, simulationTools()...)
	}
	for _, operation := range []string{PoC, RepoClaim} {
		if operation == PoC && !s.config.AcceptPoC || operation == RepoClaim && len(s.config.Live) == 0 {
			continue
		}
		schema := claimSchema
		if operation == PoC {
			schema = pocSchema
		}
		description := about[operation]
		if s.config.Mode == DryRun {
			description += " Simulated x402. No funds move."
		} else if s.pay != nil {
			description += " Paid with x402. Request terms before authorizing."
		}
		list = append(list, object{"name": toolNames[operation], "description": description, "inputSchema": schema,
			"annotations": object{"readOnlyHint": false, "openWorldHint": s.config.AllowSettlement}})
	}
	return list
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
	fail := func(id json.RawMessage, f rpcFault) {
		data, _ := f.Data.(object)
		if data == nil {
			data = object{}
		}
		data["request_id"], data["retryable"] = w.Header().Get("X-Request-ID"), false
		f.Data = data
		answer(f.status, id, "error", f)
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		fail(nil, rpcFault{http.StatusRequestEntityTooLarge, parseError, "request size exceeded or body unreadable", nil})
		return
	}
	if !wire.Unique(raw, 32) {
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
	if len(m.Params) > 0 && (m.Params[0] != '{' || json.Unmarshal(m.Params, &params) != nil) {
		fail(m.ID, rpcFault{http.StatusBadRequest, invalidParams, "invalid params", nil})
		return
	}
	if params.Version != "" && r.Header.Get("MCP-Protocol-Version") != "" && params.Version != r.Header.Get("MCP-Protocol-Version") {
		fail(m.ID, rpcFault{http.StatusBadRequest, headerMismatch, "conflicting protocol versions", nil})
		return
	}
	current, fault := era(r.Header, m.Method, params.Name, params.Meta)
	if fault != nil {
		fail(m.ID, *fault)
		return
	}
	info := object{"name": "argus-verify", "title": s.config.Name, "version": runner.ToolVersion}
	send := func(result object) {
		if s.archive != nil {
			meta, _ := result["_meta"].(object)
			if meta == nil {
				meta = object{}
			}
			if _, exists := meta["animusosc.com/snapshot"]; !exists {
				meta["animusosc.com/snapshot"] = s.archive.digest
			}
			result["_meta"] = meta
		}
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
		send(object{"supportedVersions": append([]string{modern}, legacy...), "capabilities": object{"tools": object{}}, "instructions": s.instructions(), "ttlMs": listLifetime, "cacheScope": "public"})
	case !current && m.Method == "initialize":
		version := legacy[0]
		if slices.Contains(legacy, params.Version) {
			version = params.Version
		}
		send(object{"protocolVersion": version, "capabilities": object{"tools": object{}}, "serverInfo": info, "instructions": s.instructions()})
	case !current && m.Method == "ping":
		send(object{})
	case m.Method == "tools/list":
		result := object{"tools": s.tools()}
		if current {
			result["ttlMs"], result["cacheScope"] = listLifetime, "public"
		}
		send(result)
	case m.Method == "tools/call":
		var fields map[string]json.RawMessage
		_ = json.Unmarshal(m.Params, &fields)
		for field := range fields {
			if field != "name" && field != "arguments" && field != "_meta" {
				fail(m.ID, rpcFault{http.StatusBadRequest, invalidParams, "unexpected tool parameter", nil})
				return
			}
		}
		if !slices.ContainsFunc(s.tools(), func(t object) bool { return t["name"] == params.Name }) {
			if params.Name == toolNames[PoC] || params.Name == toolNames[RepoClaim] || params.Name == "read_ledger" || params.Name == "read_bundle" {
				fail(m.ID, rpcFault{http.StatusForbidden, invalidParams, "tool disabled", object{"error": "disabled"}})
				return
			}
			fail(m.ID, rpcFault{http.StatusBadRequest, invalidParams, "unknown tool", nil})
			return
		}
		send(s.call(r, params.Name, params.Arguments, params.Meta[metaPayment], w.Header().Get("X-Request-ID")))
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
	if len(h.Values("MCP-Protocol-Version")) > 1 || len(h.Values("Mcp-Method")) > 1 || len(h.Values("Mcp-Name")) > 1 {
		return bad(headerMismatch, "a protocol header appears twice", nil)
	}
	if meta[metaVersion] != nil && stated == "" {
		return bad(invalidParams, "invalid protocol metadata", nil)
	}
	if stated == "" && (version == "" || slices.Contains(legacy, version)) {
		return false, nil
	}
	switch {
	case version == "":
		return bad(headerMismatch, "the header MCP-Protocol-Version is missing", nil)
	case version != modern:
		if _, err := time.Parse(time.DateOnly, version); err != nil {
			version = "invalid"
		}
		return bad(unsupported, "unsupported protocol version", object{"supported": append([]string{modern}, legacy...), "requested": version})
	case stated == "" || len(meta[metaClient]) == 0 || meta[metaClient][0] != '{':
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

func (s *Service) call(r *http.Request, name string, arguments, payment json.RawMessage, requestID string) object {
	structured := func(v any, bad bool) object {
		if f, ok := v.(*failure); ok {
			f.RequestID = requestID
		}
		raw, err := json.Marshal(v)
		if err != nil {
			raw, bad = []byte(`{"error":"encoding"}`), true
		}
		return object{"content": []object{{"type": "text", "text": string(raw)}}, "structuredContent": json.RawMessage(raw), "isError": bad}
	}
	if len(arguments) == 0 {
		arguments = json.RawMessage("{}")
	}
	if action, ok := strings.CutPrefix(name, "sim_order_"); ok && s.orders != nil {
		if len(payment) > 0 {
			return structured(refuse(http.StatusBadRequest, "unexpected_payment", "a simulation never accepts payment"), true)
		}
		data, archive, f := s.simulatedOrder(r, action, arguments)
		if f != nil {
			return structured(f, true)
		}
		result := structured(data, false)
		result["_meta"] = object{"animusosc.com/snapshot": data.Terms.Snapshot}
		if archive != nil {
			result["content"] = append(result["content"].([]object), object{"type": "resource", "resource": object{
				"uri": "argus://simulation/" + data.Terms.ID + ".tar.gz", "mimeType": "application/gzip", "blob": base64.StdEncoding.EncodeToString(archive)}})
		}
		return result
	}
	if name == "list_profiles" || name == "read_ledger" || name == "read_bundle" {
		var fields map[string]json.RawMessage
		if len(payment) > 0 || json.Unmarshal(arguments, &fields) != nil || fields == nil || len(fields) > 1 || len(fields) == 1 && (name == "list_profiles" || fields["profile"] == nil || fields["profile"][0] != '"') {
			return structured(refuse(http.StatusBadRequest, "invalid_request", "unexpected argument or payment on a public read"), true)
		}
		switch name {
		case "list_profiles":
			return structured(s.profiles(), false)
		case "read_ledger":
			return s.readLedger(arguments, structured)
		case "read_bundle":
			var id string
			if json.Unmarshal(fields["profile"], &id) != nil || id == "" {
				return structured(refuse(http.StatusBadRequest, "invalid_request", "expected a profile"), true)
			}
			b := s.archive.byProfile[id]
			if b == nil {
				return structured(refuse(http.StatusNotFound, "unknown_profile", "no archive for this profile"), true)
			}
			result := structured(object{"profile": b.profile, "seal_sha256": b.seal, "archive_sha256": b.digest, "snapshot": s.archive.digest}, false)
			result["content"] = append(result["content"].([]object), object{"type": "resource", "resource": object{
				"uri": "argus://bundle/" + strings.TrimPrefix(b.seal, "sha256:") + ".tar.gz", "mimeType": "application/gzip", "blob": base64.StdEncoding.EncodeToString(b.data)}})
			return result
		}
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
