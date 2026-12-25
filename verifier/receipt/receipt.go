// Package receipt records one finished check run.
//
// argus.receipt/v1 is frozen to the operation "synthetic-python-unit/v1", so a
// true record of another run cannot use it. A crypto receipt has the same
// fields, limits and digest rule and differs only in version and operation.
// Real argus.receipt/v1 records accompany it as sandbox controls (runner).
package receipt

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"slices"

	v1 "github.com/Animus-OSC/argus-open/api/v1"
	"github.com/Animus-OSC/argus-open/internal/policy"
	"github.com/Animus-OSC/argus-open/internal/wire"
)

const (
	Version       = "argus.crypto-receipt/v1"
	PolicyVersion = "argus-verify-policy/v1"
	Worker        = "linux-bwrap-rootfs/v1"
	// NoModel is the model provider of every crypto receipt: no model decides.
	NoModel = "none"

	maxBytes = 64 << 10
)

// Operations is the closed list of what a crypto receipt can describe.
var Operations = []string{"harness-check/v1", "lean-check/v1", "reviewed-script/v1", "forge-test/v1", "cargo-test/v1", "go-test/v1"}

var (
	digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	commitPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)
	timestamp     = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}([.][0-9]{1,9})?Z$`)
)

// Seal validates a receipt and adds its digest, as evidence.Seal does.
func Seal(r v1.Receipt) (v1.Envelope, error) {
	if err := validate(r); err != nil {
		return v1.Envelope{}, err
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return v1.Envelope{}, err
	}
	sum := sha256.Sum256(raw)
	return v1.Envelope{Receipt: r, SHA256: "sha256:" + hex.EncodeToString(sum[:])}, nil
}

// Decode accepts exactly the fields of the format and checks the digest.
func Decode(raw []byte) (v1.Envelope, error) {
	var e v1.Envelope
	if len(raw) == 0 || len(raw) > maxBytes || !wire.Unique(raw, 8) {
		return e, errors.New("invalid receipt encoding")
	}
	top, err := object(raw, "receipt", "sha256")
	if err != nil {
		return e, err
	}
	fields, err := object(top["receipt"], "version", "task_id", "tenant_id", "project_id", "source_sha", "idempotency_key", "event_sha256", "policy_version", "model", "observation", "state")
	if err != nil {
		return e, err
	}
	if _, err := object(fields["model"], "provider", "digest"); err != nil {
		return e, err
	}
	observation, err := object(fields["observation"], "operation", "worker", "exit_code", "tests_run", "started_at", "finished_at", "output_sha256")
	if err != nil {
		return e, err
	}
	for _, name := range []string{"started_at", "finished_at"} {
		var at string
		if json.Unmarshal(observation[name], &at) != nil || !timestamp.MatchString(at) {
			return e, errors.New("receipt times must be in UTC")
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&e); err != nil {
		return e, errors.New("invalid receipt fields")
	}
	if _, err := d.Token(); err != io.EOF {
		return e, errors.New("trailing data after the receipt")
	}
	again, err := Seal(e.Receipt)
	if err != nil {
		return e, err
	}
	if again.SHA256 != e.SHA256 {
		return e, errors.New("receipt digest mismatch")
	}
	return e, nil
}

func object(raw []byte, names ...string) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || len(fields) != len(names) {
		return nil, errors.New("invalid receipt fields")
	}
	for _, name := range names {
		if value, ok := fields[name]; !ok || bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return nil, errors.New("missing or null receipt field")
		}
	}
	return fields, nil
}

func validate(r v1.Receipt) error {
	o := r.Observation
	for _, id := range []string{r.TaskID, r.TenantID, r.ProjectID, r.IdempotencyKey} {
		if !policy.ValidIdentifier(id) {
			return errors.New("invalid receipt identifier")
		}
	}
	if r.Version != Version || r.PolicyVersion != PolicyVersion || r.Model.Provider != NoModel || !slices.Contains(Operations, o.Operation) || o.Worker != Worker {
		return errors.New("unsupported receipt version, policy or operation")
	}
	for _, digest := range []string{r.EventSHA256, r.Model.Digest, o.OutputSHA256} {
		if !digestPattern.MatchString(digest) {
			return errors.New("invalid receipt digest")
		}
	}
	if !commitPattern.MatchString(r.SourceSHA) || o.TestsRun < 1 || o.TestsRun > 99999 || o.ExitCode < 0 || o.ExitCode > 255 || o.StartedAt.IsZero() || o.FinishedAt.Before(o.StartedAt) {
		return errors.New("incomplete receipt")
	}
	if (r.State != v1.Pass || o.ExitCode != 0) && (r.State != v1.Fail || o.ExitCode <= 0) {
		return errors.New("receipt state contradicts the exit code")
	}
	return nil
}
