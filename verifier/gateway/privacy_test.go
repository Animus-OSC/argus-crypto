//go:build linux

package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/verifier/gap"
	"github.com/Animus-OSC/argus-open/verifier/runner"
)

const privacyMarker = "SYNTHETIC-PRIVATE-CANARY"

func TestPrivacyDiagnostics(t *testing.T) {
	d := open(t, Free, gap.Verified, nil)
	d.run = func(context.Context, job, runner.Config) (runner.Outcome, error) {
		return runner.Outcome{}, errors.New("/private/" + privacyMarker)
	}
	w := d.post("/v1/verify/repo-claim", claimed, "")
	if w.Code != 500 || !strings.Contains(w.Body.String(), "no_result") || strings.Contains(w.Body.String(), privacyMarker) {
		t.Fatal("unexpected failure diagnostic")
	}
	w = d.post("/v1/verify/poc", `{"`+privacyMarker+`":1}`, "")
	if w.Code != 400 || strings.Contains(w.Body.String(), privacyMarker) {
		t.Fatal("invalid input reflected")
	}
	code, reply := d.ask(t, "tools/list", "", nil, "MCP-Protocol-Version", privacyMarker)
	if code != 400 || reply.Error == nil || strings.Contains(string(reply.Error.Data), privacyMarker) {
		t.Fatal("invalid protocol header reflected")
	}
	_, _ = (transportLog{d.Service}).Write([]byte(privacyMarker))
	logs := d.log.String()
	if strings.Contains(logs, privacyMarker) || !strings.Contains(logs, "no_result") || !strings.Contains(logs, "http_server_error") {
		t.Fatal("unsafe or missing service diagnostics")
	}
}

func TestPrivacyProvider(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		reason string
	}{
		{"verify", 402, "authorization_refused"},
		{"refused", 402, "settlement_refused"},
		{"pending", 200, pending},
		{"success", 200, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// open installs an in-memory HTTP pipe and a stub runner.
			d := open(t, Testnet, gap.Verified, nil)
			const tx = "SYNTHETIC-TRANSACTION"
			if tc.name == "verify" {
				d.facilitator.verify = func() (int, string) {
					return 400, `{"isValid":false,"invalidReason":"` + privacyMarker + `"}`
				}
			}
			d.facilitator.settle = func() (int, string) {
				x := Settlement{Success: tc.name == "success", Network: "eip155:84532", Transaction: tx, Payer: payer, ErrorMessage: privacyMarker, ErrorReason: privacyMarker}
				if tc.name == "pending" {
					x.ErrorReason = pending
				}
				raw, _ := json.Marshal(x)
				return 200, string(raw)
			}
			w := d.post("/v1/verify/repo-claim", claimed, pay(t, d.terms(RepoClaim), 1, nil))
			if w.Code != tc.status || strings.Contains(w.Body.String(), privacyMarker) {
				t.Fatal("unsafe or incorrect HTTP response")
			}
			if tc.status == 402 && decode64[Required](t, w.Header().Get("PAYMENT-REQUIRED")).Error != tc.reason {
				t.Fatal("unexpected challenge reason")
			}
			check := func(x Settlement) {
				t.Helper()
				if x.Transaction != tx || x.Payer != payer || x.Network != "eip155:84532" || x.ErrorReason != tc.reason || x.ErrorMessage != "" || x.Success != (tc.name == "success") {
					t.Fatal("unsafe diagnostic or missing protocol data")
				}
			}
			if tc.name != "verify" {
				check(decode64[Settlement](t, w.Header().Get("PAYMENT-RESPONSE")))
			}
			paid := decode64[json.RawMessage](t, pay(t, d.terms(RepoClaim), 2, nil))
			result := d.tool(t, "verify_repo_claim", object{"profile": profile}, object{metaPayment: paid})
			raw, err := json.Marshal(result)
			if err != nil || strings.Contains(string(raw), privacyMarker) || result.IsError != (tc.status == 402) {
				t.Fatal("unsafe or incorrect MCP response")
			}
			if tc.name != "verify" {
				var x Settlement
				if json.Unmarshal(result.Meta[metaSettled], &x) != nil {
					t.Fatal("missing settlement metadata")
				}
				check(x)
			}
			logs := d.log.String()
			for _, s := range []string{privacyMarker, tx, payer, payee, profile, `"seal"`, `"profile"`, `"transaction"`, "gw-"} {
				if strings.Contains(logs, s) {
					t.Fatal("private data in logs")
				}
			}
			if tc.name != "verify" && !strings.Contains(logs, RepoClaim) {
				t.Fatal("missing operation diagnostic")
			}
		})
	}
}
