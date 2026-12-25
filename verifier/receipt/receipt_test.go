package receipt

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	v1 "github.com/Animus-OSC/argus-open/api/v1"
	"github.com/Animus-OSC/argus-open/pkg/evidence"
)

func sample() v1.Receipt {
	digest := "sha256:" + strings.Repeat("0", 64)
	return v1.Receipt{Version: Version, TaskID: "run-1", TenantID: "local", ProjectID: "crypto-notes", SourceSHA: strings.Repeat("a", 40),
		IdempotencyKey: "run-1", EventSHA256: digest, PolicyVersion: PolicyVersion, Model: v1.ModelIdentity{Provider: NoModel, Digest: digest},
		Observation: v1.Observation{Operation: Operations[0], Worker: Worker, ExitCode: 0, TestsRun: 6, StartedAt: time.Unix(1, 0).UTC(), FinishedAt: time.Unix(2, 0).UTC(), OutputSHA256: digest},
		State:       v1.Pass}
}

func TestRoundTrip(t *testing.T) {
	e, err := Seal(sample())
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(e)
	if back, err := Decode(raw); err != nil || back.SHA256 != e.SHA256 {
		t.Fatal(err)
	}
	// The two formats must never be taken for each other.
	if _, err := evidence.Seal(e.Receipt); err == nil {
		t.Fatal("argus.receipt/v1 accepted a crypto receipt")
	}
}

func TestStateFollowsTheExitCode(t *testing.T) {
	for name, change := range map[string]func(*v1.Receipt){
		"pass with exit 1":     func(r *v1.Receipt) { r.Observation.ExitCode = 1 },
		"fail with exit 0":     func(r *v1.Receipt) { r.State = v1.Fail },
		"blocked":              func(r *v1.Receipt) { r.State = v1.Blocked },
		"uncertain":            func(r *v1.Receipt) { r.State = v1.Uncertain },
		"nothing ran":          func(r *v1.Receipt) { r.Observation.TestsRun = 0 },
		"synthetic operation":  func(r *v1.Receipt) { r.Observation.Operation = v1.UnitOperation },
		"unknown operation":    func(r *v1.Receipt) { r.Observation.Operation = "shell/v1" },
		"a model as the judge": func(r *v1.Receipt) { r.Model.Provider = "some-model" },
		"the other version":    func(r *v1.Receipt) { r.Version = v1.ReceiptVersion },
		"times reversed":       func(r *v1.Receipt) { r.Observation.FinishedAt = time.Unix(0, 0) },
		"short commit":         func(r *v1.Receipt) { r.SourceSHA = "abc" },
	} {
		r := sample()
		change(&r)
		if _, err := Seal(r); err == nil {
			t.Errorf("%s: sealed", name)
		}
	}
}

func TestDecodeRefuses(t *testing.T) {
	e, _ := Seal(sample())
	raw, _ := json.Marshal(e)
	good := string(raw)
	for name, bad := range map[string]string{
		"changed state":  strings.Replace(good, `"PASS"`, `"FAIL"`, 1),
		"changed count":  strings.Replace(good, `"tests_run":6`, `"tests_run":7`, 1),
		"null":           strings.Replace(good, `"exit_code":0`, `"exit_code":null`, 1),
		"extra":          strings.Replace(good, `"state"`, `"note":"x","state"`, 1),
		"local time":     strings.Replace(good, `00:00:01Z`, `01:00:01+01:00`, 1),
		"duplicate":      strings.Replace(good, `"exit_code":0`, `"exit_code":0,"exit_code":0`, 1),
		"trailing":       good + " {}",
		"synthetic name": strings.Replace(good, Version, v1.ReceiptVersion, 1),
	} {
		if bad == good {
			t.Fatalf("%s: the change did not apply", name)
		}
		if _, err := Decode([]byte(bad)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
