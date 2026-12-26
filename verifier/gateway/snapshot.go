//go:build linux

package gateway

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/verifier/ledger"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

// All public reads use this immutable startup snapshot, including both ways
// of retrieving an archive. No request can name a path on the server.
type snapshot struct {
	raw                    json.RawMessage
	digest, signer, loaded string
	byProfile              map[string]*publicBundle
	bySeal                 map[string]*publicBundle
}

type publicBundle struct {
	profile, seal, digest string
	verdict               string
	data                  []byte
}

func loadSnapshot(c Config) (*snapshot, error) {
	if !filepath.IsAbs(c.Trust) {
		return nil, errors.New("trust requires an absolute path")
	}
	key, err := localio.Read(c.Trust, 4096)
	if err != nil {
		return nil, errors.New("unreadable public key")
	}
	pub, err := seal.ParsePublicKey(key)
	if err != nil {
		return nil, err
	}
	raw, err := localio.Read(filepath.Join(c.Ledger, ledger.JSONFile), 16<<20)
	expected := "sha256:" + c.SnapshotSHA256
	if err != nil || seal.Digest(raw) != expected {
		return nil, errors.New("missing ledger or different snapshot digest")
	}
	l, err := ledger.Build(filepath.Join(c.Ledger, "bundles"), pub)
	if err != nil {
		return nil, err
	}
	if err := l.Check(c.Ledger); err != nil {
		return nil, err
	}
	rendered, err := json.MarshalIndent(l, "", "  ")
	if err != nil || seal.Digest(append(rendered, '\n')) != expected {
		return nil, errors.New("snapshot does not match the verified ledger")
	}
	a := &snapshot{raw: raw, digest: expected, signer: l.Signer, byProfile: map[string]*publicBundle{}, bySeal: map[string]*publicBundle{}}
	remaining := 64 << 20
	for _, entry := range l.Entries {
		bundle, err := readPublicBundle(c.Ledger, entry, pub)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Profile, err)
		}
		remaining -= len(bundle.data)
		if remaining < 0 {
			return nil, errors.New("public archives exceed 64 MiB")
		}
		a.byProfile[entry.Profile] = bundle
		a.bySeal[entry.SealSHA256] = bundle
	}
	a.loaded = time.Now().UTC().Format(time.RFC3339)
	return a, nil
}

// Recheck exactly the bytes that enter the transport archive. A file replaced
// after ledger.Build must never be served under its old identity.
func readPublicBundle(dir string, e ledger.Entry, pub ed25519.PublicKey) (*publicBundle, error) {
	base := filepath.Join(dir, e.Bundle)
	raw, err := localio.Read(filepath.Join(base, seal.FileName), 256<<10)
	if err != nil || seal.Digest(raw) != e.SealSHA256 {
		return nil, errors.New("seal changed during publication")
	}
	env, err := seal.Decode(raw)
	if err != nil || seal.Verify(env, pub) != nil {
		return nil, errors.New("invalid seal")
	}
	files := map[string][]byte{seal.FileName: raw}
	names := []string{seal.FileName}
	remaining := int64(64 << 20)
	for _, file := range env.Statement.Artifacts {
		if file.Bytes > remaining {
			return nil, errors.New("unpacked archive exceeds 64 MiB")
		}
		remaining -= file.Bytes
		data, err := localio.Read(filepath.Join(base, file.Path), min(file.Bytes, 16<<20))
		if err != nil || int64(len(data)) != file.Bytes || seal.Digest(data) != file.SHA256 {
			return nil, errors.New("artifact changed during publication")
		}
		names = append(names, file.Path)
		files[file.Path] = data
	}
	data, err := pack(names, files)
	if err != nil {
		return nil, err
	}
	return &publicBundle{profile: e.Profile, verdict: string(e.Verdict), seal: e.SealSHA256, digest: seal.Digest(data), data: data}, nil
}
