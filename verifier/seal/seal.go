// Package seal signs and checks a statement about a finished run.
//
// A seal is an Ed25519 signature over the RFC 8785 form of a statement that
// lists the SHA-256 of every file of a bundle. It shows which key vouches for
// which bytes. It does not show that the run happened, and the time in it is
// the signer's own claim.
package seal

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/internal/wire"
	"github.com/Animus-OSC/argus-open/verifier/jcs"
)

const (
	Version          = "argus.seal/v1"
	StatementVersion = "argus.seal-statement/v1"
	Algorithm        = "Ed25519"
	Canonicalization = "RFC8785"
	// FileName is the one file of a bundle that the statement cannot list.
	FileName = "seal.json"

	maxSealBytes     = 256 << 10
	maxArtifactBytes = 16 << 20
	maxArtifacts     = 256
	maxBundleBytes   = 64 << 20
	maxPathBytes     = 512
)

type Subject struct {
	Profile    string `json:"profile"`
	RunID      string `json:"run_id"`
	Repository string `json:"repository"`
	Commit     string `json:"commit"`
}

type Artifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
	Bytes  int64  `json:"bytes"`
}

type Statement struct {
	Version   string     `json:"version"`
	Subject   Subject    `json:"subject"`
	Verdict   string     `json:"verdict"`
	SealedAt  string     `json:"sealed_at"`
	Tool      string     `json:"tool"`
	Artifacts []Artifact `json:"artifacts"`
}

type Signature struct {
	Algorithm        string `json:"algorithm"`
	Canonicalization string `json:"canonicalization"`
	PublicKey        string `json:"public_key"`
	KeyID            string `json:"key_id"`
	Value            string `json:"value"`
}

type Envelope struct {
	Version   string    `json:"version"`
	Statement Statement `json:"statement"`
	Signature Signature `json:"signature"`
}

var (
	digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	timePattern   = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`)
	pathPattern   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(/[A-Za-z0-9][A-Za-z0-9._-]*)*$`)
)

func Digest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// KeyID names a public key by the SHA-256 of its 32 bytes.
func KeyID(pub ed25519.PublicKey) string { return Digest(pub) }

// Inventory lists every file of a bundle except the seal. Links, devices and
// unexpected names are refused, so that a file cannot stay outside the seal.
func Inventory(dir string) ([]Artifact, error) {
	if !localio.PlainDir(dir) {
		return nil, errors.New("bundle is not a plain directory")
	}
	list := []Artifact{}
	total, entries := 0, 0
	err := filepath.WalkDir(dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, name)
		if err != nil || rel == "." || rel == FileName {
			return err
		}
		rel = filepath.ToSlash(rel)
		entries++
		if entries > 2*maxArtifacts || len(rel) > maxPathBytes || !pathPattern.MatchString(rel) || (!entry.IsDir() && !entry.Type().IsRegular()) {
			return fmt.Errorf("unexpected entry %q in the bundle", rel)
		}
		if entry.IsDir() {
			return nil
		}
		raw, err := localio.Read(name, int64(min(maxArtifactBytes, maxBundleBytes-total)))
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		if len(list) == maxArtifacts {
			return errors.New("too many files in the bundle")
		}
		total += len(raw)
		list = append(list, Artifact{Path: rel, SHA256: Digest(raw), Bytes: int64(len(raw))})
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(list, func(a, b Artifact) int { return strings.Compare(a.Path, b.Path) })
	return list, nil
}

// Sign seals a statement. The caller fills in everything but the version.
func Sign(key ed25519.PrivateKey, s Statement) (Envelope, error) {
	s.Version = StatementVersion
	if len(key) != ed25519.PrivateKeySize {
		return Envelope{}, errors.New("invalid signing key")
	}
	if err := check(s); err != nil {
		return Envelope{}, err
	}
	message, err := jcs.Marshal(s)
	if err != nil {
		return Envelope{}, err
	}
	pub := key.Public().(ed25519.PublicKey)
	return Envelope{Version: Version, Statement: s, Signature: Signature{
		Algorithm: Algorithm, Canonicalization: Canonicalization, KeyID: KeyID(pub),
		PublicKey: base64.StdEncoding.EncodeToString(pub),
		Value:     base64.StdEncoding.EncodeToString(ed25519.Sign(key, message)),
	}}, nil
}

// Directory seals all files of a bundle and stores the seal beside them.
func Directory(dir string, key ed25519.PrivateKey, s Statement) (Envelope, error) {
	list, err := Inventory(dir)
	if err != nil {
		return Envelope{}, err
	}
	s.Artifacts, s.SealedAt = list, time.Now().UTC().Format(time.RFC3339)
	e, err := Sign(key, s)
	if err != nil {
		return Envelope{}, err
	}
	raw, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return Envelope{}, err
	}
	return e, localio.Publish(filepath.Join(dir, FileName), append(raw, '\n'))
}

// Decode accepts exactly the fields of the format, each present and not null.
func Decode(raw []byte) (Envelope, error) {
	var e Envelope
	if len(raw) == 0 || len(raw) > maxSealBytes || !wire.Unique(raw, 8) {
		return e, errors.New("invalid seal encoding")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(&e); err != nil {
		return e, errors.New("invalid seal fields")
	}
	if _, err := d.Token(); err != io.EOF {
		return e, errors.New("trailing data after the seal")
	}
	// A missing, null or differently spelled field would vanish in the typed
	// value. Comparing canonical forms makes the text and the value agree.
	want, err := jcs.Marshal(e)
	if err != nil {
		return e, err
	}
	if got, err := jcs.Canonical(raw); err != nil || !bytes.Equal(got, want) {
		return e, errors.New("missing, null or misspelled seal field")
	}
	return e, nil
}

// Verify checks the statement and its signature under the key that the caller
// trusts. A key taken from the seal itself proves integrity only.
func Verify(e Envelope, trusted ed25519.PublicKey) error {
	if e.Version != Version || e.Signature.Algorithm != Algorithm || e.Signature.Canonicalization != Canonicalization {
		return errors.New("unsupported seal version or algorithm")
	}
	if err := check(e.Statement); err != nil {
		return err
	}
	if len(trusted) != ed25519.PublicKeySize {
		return errors.New("invalid trusted key")
	}
	if e.Signature.PublicKey != base64.StdEncoding.EncodeToString(trusted) || e.Signature.KeyID != KeyID(trusted) {
		return errors.New("the seal was made with another key")
	}
	signature, err := base64.StdEncoding.Strict().DecodeString(e.Signature.Value)
	if err != nil || len(signature) != ed25519.SignatureSize {
		return errors.New("invalid signature encoding")
	}
	message, err := jcs.Marshal(e.Statement)
	if err != nil {
		return err
	}
	if !ed25519.Verify(trusted, message, signature) {
		return errors.New("signature does not match the statement")
	}
	return nil
}

// VerifyDirectory checks the seal and that the bundle holds exactly the files
// that it lists, with their sizes and digests.
func VerifyDirectory(dir string, trusted ed25519.PublicKey) (Envelope, error) {
	raw, err := localio.Read(filepath.Join(dir, FileName), maxSealBytes)
	if err != nil {
		return Envelope{}, errors.New("no readable seal in the bundle")
	}
	e, err := Decode(raw)
	if err != nil {
		return e, err
	}
	if trusted == nil {
		if trusted, err = ParsePublicKey([]byte(e.Signature.PublicKey)); err != nil {
			return e, err
		}
	}
	if err := Verify(e, trusted); err != nil {
		return e, err
	}
	found, err := Inventory(dir)
	if err != nil {
		return e, err
	}
	if !slices.Equal(found, e.Statement.Artifacts) {
		return e, errors.New("files differ from the seal: " + difference(found, e.Statement.Artifacts))
	}
	return e, nil
}

func difference(found, sealed []Artifact) string {
	have := map[string]Artifact{}
	for _, a := range found {
		have[a.Path] = a
	}
	for _, a := range sealed {
		b, ok := have[a.Path]
		if !ok {
			return a.Path + " is missing"
		}
		if a != b {
			return a.Path + " was changed"
		}
		delete(have, a.Path)
	}
	for name := range have {
		return name + " is not in the seal"
	}
	return "another order"
}

func check(s Statement) error {
	at, err := time.Parse(time.RFC3339, s.SealedAt)
	if s.Version != StatementVersion || err != nil || at.IsZero() || !timePattern.MatchString(s.SealedAt) {
		return errors.New("invalid statement version or time")
	}
	for _, text := range []string{s.Subject.Profile, s.Subject.RunID, s.Subject.Repository, s.Subject.Commit, s.Verdict, s.Tool} {
		if !wire.Text(text, 256) {
			return errors.New("incomplete statement")
		}
	}
	if len(s.Artifacts) == 0 || len(s.Artifacts) > maxArtifacts {
		return errors.New("a statement needs between 1 and 256 artifacts")
	}
	var total int64
	for i, a := range s.Artifacts {
		if len(a.Path) > maxPathBytes || !pathPattern.MatchString(a.Path) || path.Clean(a.Path) != a.Path || a.Path == FileName || !digestPattern.MatchString(a.SHA256) || a.Bytes < 0 || a.Bytes > maxArtifactBytes {
			return errors.New("invalid artifact in the statement")
		}
		total += a.Bytes
		if total > maxBundleBytes {
			return errors.New("aggregate size exceeds the bundle limit")
		}
		if i > 0 && s.Artifacts[i-1].Path >= a.Path {
			return errors.New("artifacts are not in order")
		}
	}
	return nil
}

// GenerateKey requires stable operator-controlled directories. Stage both
// files before linking either one. Link the public file first so a failed
// publication never leaves an orphaned private key at its requested path.
func GenerateKey(private, public string) (ed25519.PublicKey, error) {
	pub, key, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	return publishPair(private, public, pub, key, os.Link)
}

func publishPair(private, public string, pub ed25519.PublicKey, key ed25519.PrivateKey,
	link func(string, string) error) (out ed25519.PublicKey, err error) {
	var targets, stage [2]string
	for i, name := range []string{public, private} {
		targets[i], err = filepath.Abs(name)
		if err != nil || name == "" || filepath.Clean(name) != name || !localio.PlainDir(filepath.Dir(targets[i])) {
			return nil, errors.New("key output needs a plain parent directory")
		}
		if _, e := os.Lstat(targets[i]); !errors.Is(e, os.ErrNotExist) {
			return nil, errors.New("key output must be a new file")
		}
	}
	if targets[0] == targets[1] {
		return nil, errors.New("key outputs must be distinct")
	}
	for i, raw := range [][]byte{pub, key[:ed25519.SeedSize]} {
		f, e := os.CreateTemp(filepath.Dir(targets[i]), ".argus-key-*")
		if e != nil {
			return nil, e
		}
		stage[i] = f.Name()
		defer os.Remove(stage[i])
		body := base64.StdEncoding.AppendEncode(nil, raw)
		if e = f.Chmod(0600); e == nil {
			_, e = f.Write(append(body, '\n'))
		}
		clear(body)
		if e == nil {
			e = f.Sync()
		}
		if e = errors.Join(e, f.Close()); e != nil {
			return nil, e
		}
	}
	for i, name := range targets {
		if e := link(stage[i], name); e != nil {
			return nil, fmt.Errorf("publish key: %w", e)
		}
		defer func() {
			if err == nil {
				return
			}
			a, e1 := os.Lstat(stage[i])
			b, e2 := os.Lstat(name)
			if e1 == nil && e2 == nil && os.SameFile(a, b) {
				err = errors.Join(err, os.Remove(name))
			} else {
				err = errors.Join(err, errors.New("key output changed during rollback"))
			}
		}()
	}
	for _, name := range targets {
		d, e := os.Open(filepath.Dir(name))
		if e != nil {
			return nil, e
		}
		if e = errors.Join(d.Sync(), d.Close()); e != nil {
			return nil, e
		}
	}
	return pub, nil
}

// LoadKey reads a private key and refuses one that others can read.
func LoadKey(name string) (ed25519.PrivateKey, error) {
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || (info.Mode().Perm() != 0600 && info.Mode().Perm() != 0400) {
		return nil, errors.New("the signing key must be a regular file with mode 0600 or 0400")
	}
	raw, err := localio.Read(name, 128)
	if err != nil {
		return nil, err
	}
	seed, err := base64.StdEncoding.Strict().DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("invalid signing key")
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// ParsePublicKey reads the base64 form of a public key.
func ParsePublicKey(raw []byte) (ed25519.PublicKey, error) {
	pub, err := base64.StdEncoding.Strict().DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("invalid public key")
	}
	return pub, nil
}
