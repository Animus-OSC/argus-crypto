//go:build linux

package sandbox

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func need(t *testing.T) {
	t.Helper()
	if err := Works(t.Context(), "/"); err != nil {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
}

func shell(script string, change ...func(*Spec)) Spec {
	s := Spec{Root: "/", Dir: "/", Argv: []string{"/bin/bash", "-c", script}, Env: []string{"PATH=/usr/bin:/bin"}, Wall: 10 * time.Second, MaxOutput: 1 << 16}
	for _, c := range change {
		c(&s)
	}
	return s
}

func TestIsolation(t *testing.T) {
	need(t)
	t.Setenv("ARGUS_PROBE", "leaked")
	host, err := os.Readlink("/proc/self/ns/net")
	if err != nil {
		t.Fatal(err)
	}
	for name, script := range map[string]string{
		"own network":              `[ "$(readlink /proc/self/ns/net)" != "` + host + `" ]`,
		"no interface but lo":      `[ "$(ls /sys/class/net 2>/dev/null | grep -vcx lo)" = 0 ] || [ "$(wc -l < /proc/net/route)" -le 1 ]`,
		"no connection":            `! (exec 3<>/dev/tcp/192.0.2.1/80) 2>/dev/null`,
		"no home folders":          `[ ! -e /home ] && [ ! -e /root ] && [ ! -e /var ] && [ "$(ls /etc | wc -l)" -le 7 ]`,
		"read-only top":            `! touch /probe 2>/dev/null && ! mkdir /new 2>/dev/null`,
		"read-only root":           `! touch /usr/probe 2>/dev/null`,
		"empty environment":        `[ -z "$ARGUS_PROBE" ]`,
		"no capabilities":          `grep -q '^CapEff:.*0000000000000000$' /proc/self/status`,
		"no new privileges":        `grep -q '^NoNewPrivs:.*1$' /proc/self/status`,
		"few processes":            `[ "$(ls -d /proc/[0-9]* | wc -l)" -lt 10 ]`,
		"another host name":        `[ "$(cat /proc/sys/kernel/hostname)" = argus ]`,
		"no nested user namespace": `! unshare --user true 2>/dev/null`,
		"a usual /tmp":             `[ "$(stat -c %a /tmp)" = 1777 ]`,
		"no core dumps":            `grep -qE '^Max core file size +1 +1 ' /proc/self/limits`,
		"no open file but its own": `[ "$(ls /proc/self/fd | wc -l)" = 4 ]`,
	} {
		e, err := Run(t.Context(), shell(script))
		if err != nil || !e.Started || e.Uncertain || e.ExitCode != 0 {
			t.Errorf("%s: %+v %v %s", name, e, err, e.Stderr)
		}
	}
}

// A crash must not reach the crash handler of the host, whatever limits the
// program sets and however it calls the kernel.
func TestCrashesStayInside(t *testing.T) {
	need(t)
	for name, script := range map[string]string{
		"the usual call":     `resource.setrlimit(core, (0, 0)); assert resource.getrlimit(core) == (1, 1)`,
		"both calls":         `[check(libc.syscall(*c), 0) for c in calls(address(zero))]`,
		"a low half of zero": `[check(libc.syscall(*c), 0) for c in calls(high)]`,
		"reading":            `check(libc.syscall(prlimit64, 0, core, None, address(old)), 0); assert list(old) == [1, 1]`,
		"other limits":       `resource.setrlimit(resource.RLIMIT_NOFILE, (99, 100)); assert resource.getrlimit(resource.RLIMIT_NOFILE) == (99, 100)`,
		"32-bit calls":       `assert native(b"\xb8\x14\0\0\0\xcd\x80\xc3") == -38`,
		"x32 calls":          `assert native(b"\xb8\x27\0\0\x40\x0f\x05\xc3") == -38`,
		"no handler ran": `
child = os.fork()
if not child:
    resource.setrlimit(core, (0, 0))
    os.kill(os.getpid(), signal.SIGSEGV)
status = os.waitpid(child, 0)[1]
assert os.WIFSIGNALED(status) and not os.WCOREDUMP(status)`,
	} {
		if strings.Contains(name, "32") && runtime.GOARCH != "amd64" {
			continue
		}
		e, err := Run(t.Context(), shell("exec python3 -", func(s *Spec) {
			s.Stdin = strings.NewReader(fmt.Sprintf(`
import ctypes, mmap, os, resource, signal
libc = ctypes.CDLL(None, use_errno=True)
libc.mmap.restype, libc.syscall.restype = ctypes.c_void_p, ctypes.c_long
core, setrlimit, prlimit64 = resource.RLIMIT_CORE, %d, %d
zero, old = (ctypes.c_ulong * 2)(0, 0), (ctypes.c_ulong * 2)(7, 7)
address = lambda x: ctypes.c_void_p(ctypes.addressof(x))
place = ctypes.c_void_p(1 << 32)
high = ctypes.c_void_p(libc.mmap(place, 4096, 3, 0x100022, -1, 0)) # fixed, of zeros
assert high.value == 1 << 32
def calls(new): return (setrlimit, core, new), (prlimit64, 0, core, new, None), (prlimit64, os.getpid(), core, new, address(old))
def check(got, want):
    assert got == want, (got, ctypes.get_errno())
    assert resource.getrlimit(core) == (1, 1), resource.getrlimit(core)
def native(code):
    page = mmap.mmap(-1, 4096, prot=7)
    page.write(code)
    return ctypes.CFUNCTYPE(ctypes.c_int)(ctypes.addressof(ctypes.c_char.from_buffer(page)))()
`, known[runtime.GOARCH].setrlimit, known[runtime.GOARCH].prlimit64) + script)
		}))
		if err != nil || !e.Started || e.Uncertain || e.ExitCode != 0 {
			t.Errorf("%s: %+v %v %s", name, e, err, e.Stderr)
		}
	}
}

func TestOutcomes(t *testing.T) {
	need(t)
	e, err := Run(t.Context(), shell("echo out; echo err >&2; exit 7"))
	if err != nil || e.ExitCode != 7 || e.Uncertain || string(e.Stdout) != "out\n" || string(e.Stderr) != "err\n" || e.FinishedAt.Before(e.StartedAt) {
		t.Fatalf("%+v %v", e, err)
	}
	if e, err = Run(t.Context(), shell("yes", func(s *Spec) { s.MaxOutput, s.Wall = 1000, 2*time.Second })); err != nil || !e.Truncated || !e.Uncertain || len(e.Stdout) != 1000 {
		t.Fatalf("%+v %v", e, err)
	}
	start := time.Now()
	if e, err = Run(t.Context(), shell("sleep 60 & sleep 60", func(s *Spec) { s.Wall = time.Second })); err != nil || !e.TimedOut || !e.Uncertain || time.Since(start) > 8*time.Second {
		t.Fatalf("%+v %v", e, err)
	}
	if e, err = Run(t.Context(), shell("kill -KILL $$")); err != nil || !e.Uncertain {
		t.Fatalf("a killed program counts as finished: %+v %v", e, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	time.AfterFunc(300*time.Millisecond, cancel)
	if e, err = Run(ctx, shell("sleep 60")); err != nil || !e.Cancelled || !e.Uncertain {
		t.Fatalf("%+v %v", e, err)
	}
	if e, err = Run(ctx, shell("true")); err == nil || e.Started {
		t.Fatal("ran after its cancellation")
	}
	if e, err = Run(t.Context(), shell("cat", func(s *Spec) { s.Stdin = strings.NewReader("text") })); err != nil || string(e.Stdout) != "text" {
		t.Fatalf("%+v %v", e, err)
	}
}

func TestMounts(t *testing.T) {
	need(t)
	dir := t.TempDir()
	for _, name := range []string{"read", "write", "lower", "upper", "work"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "lower/file"), []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	e, err := Run(t.Context(), shell("! touch /mnt/x 2>/dev/null && touch /tmp/x", func(s *Spec) {
		s.Binds = []Bind{{Host: filepath.Join(dir, "read"), Guest: "/mnt"}, {Host: filepath.Join(dir, "write"), Guest: "/tmp", Write: true}}
	}))
	if _, statErr := os.Stat(filepath.Join(dir, "write/x")); err != nil || e.ExitCode != 0 || statErr != nil {
		t.Fatalf("%+v %v %v %s", e, err, statErr, e.Stderr)
	}
	if !CanOverlay(t.Context()) {
		t.Log("this Bubblewrap has no overlays; the runner copies instead")
		return
	}
	e, err = Run(t.Context(), shell("echo new > /mnt/file && echo new > /opt/x/file", func(s *Spec) {
		s.Overlays = []Overlay{{filepath.Join(dir, "lower"), filepath.Join(dir, "upper"), filepath.Join(dir, "work"), "/mnt"}, {Lower: filepath.Join(dir, "lower"), Guest: "/opt/x"}}
	}))
	raw, _ := os.ReadFile(filepath.Join(dir, "lower/file"))
	if err != nil || e.ExitCode != 0 || string(raw) != "old" {
		t.Fatalf("%+v %v %q %s", e, err, raw, e.Stderr)
	}
}

func TestArgsRefuse(t *testing.T) {
	for name, change := range map[string]func(*Spec){
		"relative root":     func(s *Spec) { s.Root = "x" },
		"relative program":  func(s *Spec) { s.Argv = []string{"bash"} },
		"no program":        func(s *Spec) { s.Argv = nil },
		"option as a mount": func(s *Spec) { s.Binds = []Bind{{Host: "--share-net", Guest: "/x"}} },
		"path upwards":      func(s *Spec) { s.Binds = []Bind{{Host: "/a/../etc", Guest: "/x"}} },
		"mount over root":   func(s *Spec) { s.Binds = []Bind{{Host: "/a", Guest: "/"}} },
		"environment":       func(s *Spec) { s.Env = []string{"PATH"} },
		"line in a value":   func(s *Spec) { s.Env = []string{"A=b\nc"} },
		"overlay":           func(s *Spec) { s.Overlays = []Overlay{{"/a", "b", "/c", "/d"}} },
	} {
		if args, err := Args(shell("true", change)); err == nil {
			t.Errorf("%s: %v", name, args)
		}
	}
	args, err := Args(shell("true"))
	if err != nil || !slices.Contains(args, "--unshare-net") || !slices.Contains(args, "--disable-userns") || slices.Contains(args, "--share-net") {
		t.Fatalf("%v %v", args, err)
	}
}

func TestWorks(t *testing.T) {
	need(t)
	if err := Works(t.Context(), "/"); err != nil {
		t.Fatal(err)
	}
	empty := t.TempDir()
	if err := os.Mkdir(filepath.Join(empty, "usr"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := Works(t.Context(), empty); err == nil || !strings.Contains(err.Error(), "bwrap") {
		t.Errorf("an empty root passes, or gives no cause: %v", err)
	}
}

// A program that meets the limit on processes is told apart from one that fails.
func TestRefusedTasks(t *testing.T) {
	need(t)
	limit := Measure().Tasks
	if limit < 1 || limit > 1000 {
		if os.Getenv("ARGUS_REQUIRE_SANDBOX") == "1" {
			t.Fatal("needs a control group with a limit of up to 1,000 processes")
		}
		t.Skip("needs a control group with a limit of up to 1,000 processes")
	}
	before := RefusedTasks()
	if e, err := Run(t.Context(), shell("exit 1")); err != nil || e.ExitCode != 1 || RefusedTasks() != before {
		t.Fatalf("%+v %v, %d refused", e, err, RefusedTasks()-before)
	}
	forks := fmt.Sprintf("import os, time\nfor _ in range(%d):\n    os.fork() or time.sleep(9)\n", limit)
	e, err := Run(t.Context(), shell("", func(s *Spec) { s.Argv = []string{"/usr/bin/python3", "-c", forks} }))
	if err != nil || e.ExitCode != 1 || !strings.Contains(string(e.Stderr), "BlockingIOError") || RefusedTasks() <= before {
		t.Fatalf("exit %d, %d refused, %v: %.300s", e.ExitCode, RefusedTasks()-before, err, e.Stderr)
	}
}

// The tighter of two limits on processes counts, and root has only one.
func TestLimitOfTheAccount(t *testing.T) {
	const none = math.MaxUint64
	for _, c := range []struct {
		group   int64
		account uint64
		root    bool
		want    int64
	}{{768, none, false, 768}, {768, 300, false, 300}, {768, 768, false, 768}, {768, 4096, false, 768}, {0, 4096, false, 4096}, {0, none, false, 0}, {0, 0, false, 1}, {768, 300, true, 768}, {0, 300, true, 0}} {
		if got := within(c.group, c.account, c.root); got != c.want {
			t.Errorf("group %d, account %d, root %t: %d, want %d", c.group, c.account, c.root, got, c.want)
		}
	}
	var account syscall.Rlimit
	if err := syscall.Getrlimit(rlimitNProc, &account); err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile("/proc/self/limits"); err != nil || account.Cur < math.MaxInt64 && !regexp.MustCompile(fmt.Sprintf(`(?m)^Max processes +%d `, account.Cur)).Match(raw) {
		t.Errorf("%d is not the limit on processes: %v", account.Cur, err)
	}
	if l := Measure().Tasks; os.Getuid() != 0 && account.Cur < math.MaxInt64 && (l < 1 || uint64(l) > account.Cur) {
		t.Errorf("measured %d, the account has %d", l, account.Cur)
	}
}

func TestLimitsAndMachine(t *testing.T) {
	if l := Measure(); l.MemoryBytes < 0 || l.CPUs < 0 {
		t.Fatalf("%+v", l)
	}
	if m := Inspect("amd64"); m.MemoryBytes <= 0 || m.Processor == "" {
		t.Fatalf("%+v", m)
	}
	if OutOfMemoryKills() < 0 {
		t.Fatal("negative count")
	}
}

func TestReadinessRequiresAcknowledgement(t *testing.T) {
	x := Execution{Started: true, Stdout: []byte("ARGUS_ISOLATED_V1\n")}
	if err := probeResult(x); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Execution){
		func(e *Execution) { e.Started = false },
		func(e *Execution) { e.Stdout = nil },
		func(e *Execution) { e.TimedOut = true },
		func(e *Execution) { e.Cancelled = true },
		func(e *Execution) { e.Truncated = true },
		func(e *Execution) { e.Uncertain = true },
		func(e *Execution) { e.ExitCode = 1; e.Stderr = []byte("no namespace") },
	} {
		invalid := x
		change(&invalid)
		if err := probeResult(invalid); err == nil {
			t.Fatal("accepted an incomplete probe")
		}
	}
}

func TestDelegatedCgroupRoot(t *testing.T) {
	for name, want := range map[string][]string{
		"0::/\n":         {"/sys/fs/cgroup"},
		"0::/team/job\n": {"/sys/fs/cgroup/team/job", "/sys/fs/cgroup/team", "/sys/fs/cgroup"},
		"0::/../../x":    nil, "0:://tmp": nil, "1:cpu:/": nil, "0::/a/../b": nil, "0::/a\n0::/b": nil,
	} {
		if got := groupDirs(name); !slices.Equal(got, want) {
			t.Errorf("%q returned %v, want %v", name, got, want)
		}
	}
}
