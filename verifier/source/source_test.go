//go:build linux

package source

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Animus-OSC/argus-open/verifier/sandbox"
)

// repository makes a small one with Git itself. The tests need Bubblewrap and
// a user other than root, as the worker does.
func repository(t *testing.T) (Repository, string) {
	t.Helper()
	if err := sandbox.Works(t.Context(), "/"); err != nil {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	dir := filepath.Join(t.TempDir(), "repository")
	for name, body := range map[string]string{"notes/a/README.md": "# A\n\nOne claim.\n", "notes/a/check.sh": "#!/bin/bash\n", "notes/b/x.txt": "b\n", "tools/lib.sh": "lib\n"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(filepath.Join(dir, "notes/a/check.sh"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("README.md", filepath.Join(dir, "notes/a/link")); err != nil {
		t.Fatal(err)
	}
	var head string
	for _, args := range [][]string{{"init", "-q", "--object-format=sha1"}, {"add", "--all"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "-m", "t"}, {"rev-parse", "HEAD"}} {
		cmd := exec.Command("/usr/bin/git", args...)
		cmd.Dir, cmd.Env = dir, []string{"PATH=/usr/bin:/bin", "HOME=/nonexistent", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", args, out)
		}
		head = strings.TrimSpace(string(out))
	}
	return Repository{Root: "/", Dir: dir}, head
}

func TestCopyIsVerified(t *testing.T) {
	r, head := repository(t)
	to := t.TempDir()
	f, err := r.Copy(t.Context(), head, "notes/a", to)
	if err != nil || f.Files != 3 {
		t.Fatalf("%+v %v", f, err)
	}
	raw, err := os.ReadFile(filepath.Join(to, "README.md"))
	if err != nil || string(raw) != "# A\n\nOne claim.\n" {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(to, "check.sh")); err != nil || info.Mode().Perm() != 0700 {
		t.Fatal("the mode was lost")
	}
	in, err := r.Verify(t.Context(), head, "notes/a")
	if err != nil || in != f {
		t.Fatalf("%+v %v", in, err)
	}
	if err := r.Check(t.Context(), head, map[string]string{"notes/a": f.Tree}); err != nil {
		t.Fatal(err)
	}
	if err := r.Check(t.Context(), head, map[string]string{"notes/b": f.Tree}); err == nil {
		t.Fatal("accepted the tree of another folder")
	}
	if err := r.Check(t.Context(), strings.Repeat("0", 40), nil); err == nil {
		t.Fatal("accepted another commit")
	}
}

func TestChangesAreNoticed(t *testing.T) {
	for name, change := range map[string]func(string) error{
		"content": func(d string) error {
			return os.WriteFile(filepath.Join(d, "notes/a/README.md"), []byte("# A\n\nOne claim!\n"), 0600)
		},
		"removed": func(d string) error { return os.Remove(filepath.Join(d, "notes/a/README.md")) },
		"mode":    func(d string) error { return os.Chmod(filepath.Join(d, "notes/a/README.md"), 0700) },
		"link": func(d string) error {
			if err := os.Remove(filepath.Join(d, "notes/a/README.md")); err != nil {
				return err
			}
			return os.Symlink("check.sh", filepath.Join(d, "notes/a/README.md"))
		},
	} {
		r, head := repository(t)
		if _, err := r.Verify(t.Context(), head, "notes/a"); err != nil {
			t.Fatal("before the change:", err)
		}
		if err := r.Check(t.Context(), head, nil); err != nil {
			t.Fatal("before the change:", err)
		}
		if err := change(r.Dir); err != nil {
			t.Fatal(err)
		}
		if err := r.Check(t.Context(), head, nil); err == nil {
			t.Errorf("%s: the check passed", name)
		}
		if _, err := r.Verify(t.Context(), head, "notes/a"); err == nil {
			t.Errorf("%s: the folder was verified", name)
		}
		// A copy gets the pinned mode, whatever the working file has.
		if _, err := r.Copy(t.Context(), head, "notes/a", t.TempDir()); (err == nil) != (name == "mode") {
			t.Errorf("%s: the copy was verified", name)
		}
	}
	r, head := repository(t)
	if err := os.WriteFile(filepath.Join(r.Dir, "notes/a/new.txt"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := r.Check(t.Context(), head, nil); err == nil {
		t.Error("a new file was not noticed")
	}
}

func TestCancelled(t *testing.T) {
	r, head := repository(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := r.Verify(ctx, head, "notes/a"); err == nil {
		t.Fatal("ran after its cancellation")
	}
}

func TestParseRefusesOddTrees(t *testing.T) {
	id := strings.Repeat("a", 40)
	for _, line := range []string{"", "160000 commit " + id + "\tsub", "100644 blob " + id + "\t../x", "100644 blob " + id + "\t/x", "100644 blob " + id + "\ta\nb", "100644 blob xyz\ta", "100664 blob " + id + "\ta", "100644 blob " + id + "\ta//b"} {
		if e, err := parse([]byte(line + "\x00")); err == nil {
			t.Errorf("%q: %+v", line, e)
		}
	}
}

func TestLine(t *testing.T) {
	raw := []byte("one\r\ntwo\nthree")
	for n, want := range map[int]string{1: "one", 2: "two", 3: "three"} {
		if got, ok := Line(raw, n); !ok || got != want {
			t.Errorf("%d: %q", n, got)
		}
	}
	if _, ok := Line(raw, 4); ok {
		t.Error("line 4 exists")
	}
}
