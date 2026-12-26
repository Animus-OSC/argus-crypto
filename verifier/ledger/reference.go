//go:build linux

package ledger

import (
	_ "embed"
	"fmt"
	"path/filepath"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/runner"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

// The archive identifies data we can still read. It never authorizes execution.
//
//go:embed reference-v1.json
var archiveJSON []byte

type archive struct {
	Producer string `json:"producer"`
	Renderer string `json:"renderer"`
	Signer   string `json:"signer"`
	Profiles map[string]struct {
		Profile string `json:"profile_sha256"`
		Seal    string `json:"seal_sha256"`
	} `json:"profiles"`
}

const currentProducer = runner.ToolName + "/" + runner.ToolVersion

// A v1 ledger has a single producer field. Never replace a producer with the
// checking process, or silently collapse multiple producers into one string.
func (r archive) compatible(producer string) bool {
	return (producer == r.Producer && r.Renderer == Version) || producer == currentProducer
}

// The live catalog may have moved on. Only accept an unknown revision for an
// exact, previously verified reference bundle under the pinned archive signer.
func (r archive) historicalProfile(dir, id, producer, signer, digest string) (catalog.Profile, error) {
	pin, ok := r.Profiles[id]
	if !ok || signer != r.Signer || producer != r.Producer || digest != pin.Seal || r.Renderer != Version {
		return catalog.Profile{}, fmt.Errorf("unsupported profile revision for %q", id)
	}
	raw, err := localio.Read(filepath.Join(dir, "profile.json"), 256<<10)
	if err != nil || seal.Digest(raw) != pin.Profile {
		return catalog.Profile{}, fmt.Errorf("archived profile mismatch for %q", id)
	}
	return catalog.Decode(raw)
}
