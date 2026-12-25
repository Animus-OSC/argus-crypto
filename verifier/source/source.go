//go:build linux

// Package source takes a pinned part of a Git repository.
//
// Git runs inside the sandbox, since a repository is untrusted input. Every
// file is hashed again and compared with the tree of the pinned commit, so that
// neither a changed working file nor a stale index can enter a run. A manifest
// adds SHA-256, because Git's object names are SHA-1.
package source

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/Animus-OSC/argus-open/verifier/sandbox"
)

type Folder struct {
	Path           string `json:"path"`
	Tree           string `json:"tree"`
	Files          int    `json:"files"`
	Bytes          int64  `json:"bytes"`
	ManifestSHA256 string `json:"manifest_sha256"`
}

// Repository is a working copy at Dir, read with the Git of the root file system.
type Repository struct {
	Root string
	Dir  string
}

type entry struct {
	mode, object, name string
}

var objectPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

const (
	maxFiles  = 400000
	maxOutput = 128 << 20
	guest     = "/src"
	copied    = "/copy"
)

// git runs one read-only operation. work, if set, is a folder of copied files.
func (r Repository) git(ctx context.Context, work string, stdin io.Reader, args ...string) ([]byte, error) {
	s := sandbox.Spec{Root: r.Root, Binds: []sandbox.Bind{{Host: r.Dir, Guest: guest}}, Dir: "/", Stdin: stdin, Wall: 5 * time.Minute, MaxOutput: maxOutput,
		Env:  []string{"PATH=/usr/bin:/bin", "HOME=/nonexistent", "LANG=C", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0"},
		Argv: append([]string{"/usr/bin/git", "-c", "safe.directory=" + guest, "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null", "-C", guest}, args...)}
	if work != "" {
		s.Binds = append(s.Binds, sandbox.Bind{Host: work, Guest: copied})
	}
	e, err := sandbox.Run(ctx, s)
	if err != nil {
		return nil, err
	}
	if e.Uncertain || e.ExitCode != 0 {
		return nil, fmt.Errorf("git %s failed: %s", args[0], sandbox.Brief(e.Stderr))
	}
	return e.Stdout, nil
}

// tree resolves a folder of a commit. ls-tree lists nothing else than trees.
func (r Repository) tree(ctx context.Context, commit, folder string) (string, error) {
	id, err := r.object(ctx, commit+":"+folder)
	if err != nil {
		return "", err
	}
	kind, err := r.git(ctx, "", nil, "cat-file", "-t", id)
	if err == nil && strings.TrimSpace(string(kind)) != "tree" {
		err = errors.New("not a folder")
	}
	return id, err
}

func (r Repository) object(ctx context.Context, name string) (string, error) {
	out, err := r.git(ctx, "", nil, "rev-parse", "--verify", name)
	id := strings.TrimSpace(string(out))
	if err == nil && !objectPattern.MatchString(id) {
		err = errors.New("git gave no object name")
	}
	return id, err
}

// Check requires that HEAD is the pinned commit, that no file of the working
// tree differs from it or is new, and that each folder has the pinned tree.
func (r Repository) Check(ctx context.Context, commit string, trees map[string]string) error {
	head, err := r.object(ctx, "HEAD^{commit}")
	if err != nil {
		return err
	}
	if head != commit {
		return fmt.Errorf("the repository is at %s, not at the pinned commit", head)
	}
	status, err := r.git(ctx, "", nil, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return err
	}
	if len(status) != 0 {
		return errors.New("the working tree differs from the pinned commit")
	}
	for folder, tree := range trees {
		got, err := r.tree(ctx, commit, folder)
		if err != nil {
			return err
		}
		if got != tree {
			return fmt.Errorf("%s has another tree than the pinned one", folder)
		}
	}
	return nil
}

// Verify hashes every file of a folder in its place.
func (r Repository) Verify(ctx context.Context, commit, folder string) (Folder, error) {
	return r.take(ctx, commit, folder, "")
}

// Copy writes a folder to an empty destination and hashes the copy.
func (r Repository) Copy(ctx context.Context, commit, folder, destination string) (Folder, error) {
	if destination == "" {
		return Folder{}, errors.New("no destination")
	}
	return r.take(ctx, commit, folder, destination)
}

func (r Repository) take(ctx context.Context, commit, folder, destination string) (Folder, error) {
	f := Folder{Path: folder}
	var err error
	if f.Tree, err = r.tree(ctx, commit, folder); err != nil {
		return f, err
	}
	list, err := r.git(ctx, "", nil, "ls-tree", "-r", "-z", "--full-tree", f.Tree)
	if err != nil {
		return f, err
	}
	entries, err := parse(list)
	if err != nil {
		return f, err
	}
	from, err := os.OpenRoot(filepath.Join(r.Dir, filepath.FromSlash(folder)))
	if err != nil {
		return f, errors.New("the folder is not in the working tree")
	}
	defer from.Close()
	at, prefix := from, path.Join(guest, folder)
	if destination != "" {
		if at, err = os.OpenRoot(destination); err != nil {
			return f, err
		}
		defer at.Close()
		prefix = copied
		if err := duplicate(ctx, from, at, entries); err != nil {
			return f, err
		}
	}
	manifest := sha256.New()
	var names bytes.Buffer
	var objects []string
	for i, e := range entries {
		if i%512 == 0 && ctx.Err() != nil {
			return f, ctx.Err()
		}
		size, sum, err := digest(at, e)
		if err != nil {
			return f, fmt.Errorf("%s: %w", e.name, err)
		}
		f.Files++
		f.Bytes += size
		fmt.Fprintf(manifest, "%s %s %s\n", e.mode, sum, strconv.Quote(e.name))
		if e.mode != "120000" {
			names.WriteString(path.Join(prefix, e.name) + "\n")
			objects = append(objects, e.object)
		}
	}
	f.ManifestSHA256 = "sha256:" + hex.EncodeToString(manifest.Sum(nil))
	if len(objects) == 0 {
		return f, errors.New("the folder holds no files")
	}
	out, err := r.git(ctx, destination, &names, "hash-object", "--no-filters", "--stdin-paths")
	if err != nil {
		return f, err
	}
	if !slices.Equal(strings.Fields(string(out)), objects) {
		return f, errors.New("a file differs from the pinned commit")
	}
	return f, nil
}

func parse(list []byte) ([]entry, error) {
	var entries []entry
	for _, line := range strings.Split(strings.TrimSuffix(string(list), "\x00"), "\x00") {
		head, name, ok := strings.Cut(line, "\t")
		fields := strings.Fields(head)
		if !ok || len(fields) != 3 || !slices.Contains([]string{"100644", "100755", "120000"}, fields[0]) || fields[1] != "blob" || !objectPattern.MatchString(fields[2]) ||
			!filepath.IsLocal(name) || path.Clean(name) != name || strings.ContainsFunc(name, unicode.IsControl) {
			return nil, errors.New("unexpected entry in the tree")
		}
		entries = append(entries, entry{fields[0], fields[2], name})
	}
	if len(entries) == 0 || len(entries) > maxFiles {
		return nil, errors.New("too few or too many files")
	}
	return entries, nil
}

func duplicate(ctx context.Context, from, to *os.Root, entries []entry) error {
	for i, e := range entries {
		if i%512 == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		if err := to.MkdirAll(filepath.FromSlash(path.Dir(e.name)), 0700); err != nil {
			return err
		}
		if e.mode == "120000" {
			target, err := from.Readlink(e.name)
			if err != nil {
				return err
			}
			if err := to.Symlink(target, e.name); err != nil {
				return err
			}
			continue
		}
		mode := os.FileMode(0600)
		if e.mode == "100755" {
			mode = 0700
		}
		if err := file(from, to, e.name, mode); err != nil {
			return fmt.Errorf("%s: %w", e.name, err)
		}
	}
	return nil
}

func file(from, to *os.Root, name string, mode os.FileMode) error {
	info, err := from.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("missing or not a regular file")
	}
	in, err := from.Open(name)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := to.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// digest checks the kind of an entry and returns its size and SHA-256.
func digest(root *os.Root, e entry) (int64, string, error) {
	if e.mode == "120000" {
		target, err := root.Readlink(e.name)
		if err != nil {
			return 0, "", err
		}
		if !filepath.IsLocal(filepath.Join(filepath.Dir(e.name), target)) {
			return 0, "", errors.New("the link leaves the folder")
		}
		sum := sha256.Sum256([]byte(target))
		return int64(len(target)), hex.EncodeToString(sum[:]), nil
	}
	info, err := root.Lstat(e.name)
	if err != nil {
		return 0, "", errors.New("missing")
	}
	if !info.Mode().IsRegular() || (info.Mode().Perm()&0100 != 0) != (e.mode == "100755") {
		return 0, "", errors.New("the kind or mode differs from the pinned one")
	}
	in, err := root.Open(e.name)
	if err != nil {
		return 0, "", err
	}
	defer in.Close()
	sum := sha256.New()
	n, err := io.Copy(sum, in)
	return n, hex.EncodeToString(sum.Sum(nil)), err
}

// Line returns one line of a file, for the check of a quote.
func Line(raw []byte, n int) (string, bool) {
	for i := 1; ; i++ {
		line, rest, more := bytes.Cut(raw, []byte("\n"))
		if i == n {
			return strings.TrimRight(string(line), "\r"), true
		}
		if !more {
			return "", false
		}
		raw = rest
	}
}
