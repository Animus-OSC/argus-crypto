//go:build linux

// Package sandbox runs one reviewed program in a Bubblewrap container.
//
// The container has its own namespaces, no network, no capabilities, a
// read-only root file system and only the folders that the caller lists. It
// limits accidents and reviewed research code. It is not a boundary against
// hostile tenants: the host's kernel is shared.
package sandbox

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Animus-OSC/argus-open/internal/isolate"
)

type Bind struct {
	Host, Guest string
	Write       bool
}

// Overlay shows Lower at Guest and keeps every change in Upper, or in memory if
// Upper and Work are empty.
type Overlay struct {
	Lower, Upper, Work, Guest string
}

type Spec struct {
	Root      string // the system whose /usr is used, "/" for the host's own
	Binds     []Bind
	Overlays  []Overlay
	Env       []string // NAME=VALUE; nothing is inherited
	Dir       string
	Argv      []string
	Stdin     io.Reader
	Wall      time.Duration
	MaxOutput int // of each stream
}

type Execution struct {
	Started    bool      `json:"started"`
	ExitCode   int       `json:"exit_code"`
	TimedOut   bool      `json:"timed_out"`
	Cancelled  bool      `json:"cancelled"`
	Truncated  bool      `json:"truncated"`
	Uncertain  bool      `json:"uncertain"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	Stdout     []byte    `json:"-"`
	Stderr     []byte    `json:"-"`
}

// The container starts empty. From the root file system it gets /usr and the few
// files of /etc that compilers and the loader read, so that with the host's own
// root neither home folders nor its configuration are visible.
var etc = []string{"alternatives", "ld.so.cache", "ld.so.conf", "ld.so.conf.d", "nsswitch.conf", "passwd", "group"}

var envPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]*=[^\x00\n]*$`)

func plain(p string) bool {
	return filepath.IsAbs(p) && filepath.Clean(p) == p && !strings.ContainsAny(p, "\x00\n")
}

// Args builds the command line. It refuses what it does not know instead of
// passing it on.
func Args(s Spec) ([]string, error) {
	if !plain(s.Root) || !plain(s.Dir) || len(s.Argv) == 0 || !plain(s.Argv[0]) {
		return nil, errors.New("sandbox: root, folder and program need absolute paths")
	}
	args := []string{"--unshare-all", "--unshare-user", "--unshare-net", "--disable-userns", "--die-with-parent", "--new-session", "--cap-drop", "ALL",
		"--uid", "1000", "--gid", "1000", "--hostname", "argus", "--ro-bind", filepath.Join(s.Root, "usr"), "/usr",
		"--symlink", "usr/bin", "/bin", "--symlink", "usr/sbin", "/sbin", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64",
		"--proc", "/proc", "--dev", "/dev", "--dir", "/tmp", "--dir", "/etc"}
	for _, name := range etc {
		args = append(args, "--ro-bind-try", filepath.Join(s.Root, "etc", name), "/etc/"+name)
	}
	for _, b := range s.Binds {
		if !plain(b.Host) || !plain(b.Guest) || b.Guest == "/" {
			return nil, errors.New("sandbox: a mount needs absolute paths")
		}
		if b.Write {
			args = append(args, "--bind", b.Host, b.Guest)
		} else {
			args = append(args, "--ro-bind", b.Host, b.Guest)
		}
	}
	for _, o := range s.Overlays {
		memory := o.Upper == "" && o.Work == ""
		if !plain(o.Lower) || !plain(o.Guest) || o.Guest == "/" || !memory && (!plain(o.Upper) || !plain(o.Work)) {
			return nil, errors.New("sandbox: an overlay needs absolute paths")
		}
		args = append(args, "--overlay-src", o.Lower)
		if memory {
			args = append(args, "--tmp-overlay", o.Guest)
		} else {
			args = append(args, "--overlay", o.Upper, o.Work, o.Guest)
		}
	}
	// Tests expect /tmp to be open to all users, as it is on a usual system. Its
	// folder on the host lies in one that only this user can enter.
	args = append(args, "--chmod", "1777", "/tmp", "--remount-ro", "/", "--clearenv")
	for _, v := range s.Env {
		if !envPattern.MatchString(v) {
			return nil, errors.New("sandbox: invalid environment entry")
		}
		name, value, _ := strings.Cut(v, "=")
		args = append(args, "--setenv", name, value)
	}
	args = append(args, "--seccomp", "3", "--chdir", s.Dir, "--", "/usr/bin/prlimit", "--nofile=8192:8192", "--")
	return append(args, s.Argv...), nil
}

// Run starts the program and waits for it. An error means that nothing ran.
func Run(parent context.Context, s Spec) (Execution, error) {
	result := Execution{ExitCode: -1}
	if parent == nil || parent.Err() != nil {
		return result, errors.New("sandbox: cancelled before the start")
	}
	if os.Geteuid() == 0 {
		return result, errors.New("sandbox: refuses to run as root")
	}
	if s.Wall <= 0 || s.MaxOutput <= 0 {
		return result, errors.New("sandbox: limits are missing")
	}
	args, err := Args(s)
	if err != nil {
		return result, err
	}
	if err := limitCore(); err != nil {
		return result, err
	}
	rules, err := filterFile()
	if err != nil {
		return result, err
	}
	defer rules.Close()
	ctx, cancel := context.WithTimeout(parent, s.Wall)
	defer cancel()
	cmd := isolate.Command(ctx, args...)
	cmd.ExtraFiles = []*os.File{rules} // the first one gets the number 3
	stdout, stderr := &bounded{limit: s.MaxOutput}, &bounded{limit: s.MaxOutput}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = s.Stdin, stdout, stderr
	if err := cmd.Start(); err != nil {
		return result, errors.New("sandbox: cannot start Bubblewrap")
	}
	result.Started, result.StartedAt = true, time.Now().UTC()
	waitErr := cmd.Wait()
	result.FinishedAt = time.Now().UTC()
	result.Stdout, result.Stderr = stdout.Bytes(), stderr.Bytes()
	result.Truncated = stdout.truncated || stderr.truncated
	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	result.TimedOut = errors.Is(ctx.Err(), context.DeadlineExceeded)
	result.Cancelled = errors.Is(ctx.Err(), context.Canceled)
	var exit *exec.ExitError
	result.Uncertain = result.Truncated || result.TimedOut || result.Cancelled || result.ExitCode < 0 || (waitErr != nil && !errors.As(waitErr, &exit))
	// Bubblewrap reports a program that was killed by signal N as 128+N.
	if result.ExitCode == 128+int(syscall.SIGKILL) || result.ExitCode == 128+int(syscall.SIGTERM) {
		result.Uncertain = true
	}
	return result, nil
}

// Probe the same policy used for execution without exposing any source files.
// Inspect the namespace and routing table locally. No connection is attempted.
const isolationProbe = `set -eu
fail() { echo "$1" >&2; exit 1; }
net=$(readlink /proc/self/ns/net) || fail "cannot inspect network namespace"
[ -n "$net" ] && [ "$net" != "$1" ] || fail "shared network namespace"
[ -r /proc/net/dev ] || fail "cannot inspect network interfaces"
while IFS=: read -r iface rest; do
  case "$iface" in *"|"*) continue;; esac
  [ "${iface//[[:space:]]/}" = lo ] || fail "external network interface"
done < /proc/net/dev
grep -q '^CapEff:.*0000000000000000$' /proc/self/status || fail "effective capabilities"
grep -q '^NoNewPrivs:.*1$' /proc/self/status || fail "privilege changes permitted"
[ ! -e /home ] && [ ! -e /root ] || fail "home visible"
grep -Eq '^[^ ]+ /usr [^ ]+ ro(,| )' /proc/mounts || fail "/usr is not read-only"
[ ! -w / ] || fail "writable root"
printf '%s\n' ARGUS_ISOLATED_V1`

// Works checks the actual worker, instead of inferring readiness from a version.
func Works(ctx context.Context, root string) error {
	host, err := os.Readlink("/proc/self/ns/net")
	if err != nil {
		return errors.New("sandbox: cannot identify host network namespace")
	}
	x, err := Run(ctx, Spec{Root: root, Dir: "/", Argv: []string{"/usr/bin/bash", "-c", isolationProbe, "probe", host},
		Env: []string{"PATH=/usr/bin:/bin"}, Wall: 10 * time.Second, MaxOutput: 4096})
	if err != nil {
		return err
	}
	return probeResult(x)
}

func probeResult(x Execution) error {
	if x.Started && !x.Uncertain && !x.TimedOut && !x.Cancelled && !x.Truncated && x.ExitCode == 0 && string(x.Stdout) == "ARGUS_ISOLATED_V1\n" {
		return nil
	}
	reason := Brief(x.Stderr)
	switch {
	case x.TimedOut:
		reason = "probe timed out"
	case x.Cancelled:
		reason = "probe cancelled"
	case reason == "":
		reason = "missing or incomplete isolation acknowledgement"
	}
	return errors.New("sandbox: isolation unavailable: " + reason)
}

// Brief makes one short line of what a program printed.
func Brief(raw []byte) string {
	text := strings.Join(strings.Fields(strings.ToValidUTF8(string(raw), "?")), " ")
	return text[:min(len(text), 200)]
}

type bounded struct {
	bytes.Buffer
	limit     int
	truncated bool
}

func (b *bounded) Write(p []byte) (int, error) {
	n := len(p)
	if room := b.limit - b.Len(); n > room {
		p, b.truncated = p[:room], true
	}
	_, _ = b.Buffer.Write(p)
	return n, nil
}

// ReadFrom would bypass the limit, so that io.Copy must not find it.
func (b *bounded) ReadFrom(r io.Reader) (int64, error) {
	return io.Copy(struct{ io.Writer }{b}, r)
}

// Limits are those of the control group that this process runs in, and for
// processes also that of its account. Zero means that no limit was found.
type Limits struct {
	MemoryBytes int64   `json:"memory_bytes"`
	CPUs        float64 `json:"cpus"`
	Tasks       int64   `json:"tasks"`
}

func group() []string {
	raw, err := os.ReadFile("/proc/self/cgroup")
	if err != nil {
		return nil
	}
	return groupDirs(string(raw))
}

// A delegated cgroup mount can itself have a quota, even for 0::/.
func groupDirs(raw string) []string {
	name, ok := strings.CutPrefix(strings.TrimSuffix(raw, "\n"), "0::/")
	if !ok || strings.Contains(name, "\n") || (name != "" && (!filepath.IsLocal(name) || filepath.Clean(name) != name || name == ".")) {
		return nil
	}
	var dirs []string
	for name != "." && name != "" {
		dirs = append(dirs, filepath.Join("/sys/fs/cgroup", name))
		name = filepath.Dir(name)
	}
	return append(dirs, "/sys/fs/cgroup")
}

func field(dir, file string) []string {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil
	}
	defer root.Close()
	raw, err := root.ReadFile(file)
	if err != nil {
		return nil
	}
	return strings.Fields(string(raw))
}

// rlimitNProc is RLIMIT_NPROC, which package syscall leaves out. It is 6 on the
// two architectures of this package.
const rlimitNProc = 6

// within lowers a limit on processes to that of the account, which does not bind
// root. The kernel does not count what it refuses because of the account, so
// that a run which needs many processes has to compare them before it begins.
func within(tasks int64, account uint64, root bool) int64 {
	if root || account > math.MaxInt64 || tasks > 0 && uint64(tasks) <= account {
		return tasks
	}
	return max(int64(account), 1)
}

// Measure reads the tightest limits on the way up to the root group.
func Measure() Limits {
	var l Limits
	for _, dir := range group() {
		if f := field(dir, "memory.max"); len(f) == 1 {
			if n, err := strconv.ParseInt(f[0], 10, 64); err == nil && (l.MemoryBytes == 0 || n < l.MemoryBytes) {
				l.MemoryBytes = n
			}
		}
		if f := field(dir, "pids.max"); len(f) == 1 {
			if n, err := strconv.ParseInt(f[0], 10, 64); err == nil && (l.Tasks == 0 || n < l.Tasks) {
				l.Tasks = n
			}
		}
		if f := field(dir, "cpu.max"); len(f) == 2 {
			quota, err1 := strconv.ParseFloat(f[0], 64)
			period, err2 := strconv.ParseFloat(f[1], 64)
			if err1 == nil && err2 == nil && period > 0 && (l.CPUs == 0 || quota/period < l.CPUs) {
				l.CPUs = quota / period
			}
		}
	}
	var account syscall.Rlimit
	if syscall.Getrlimit(rlimitNProc, &account) == nil {
		l.Tasks = within(l.Tasks, account.Cur, os.Getuid() == 0)
	}
	return l
}

// OutOfMemoryKills counts the processes that the kernel has killed in this
// control group for want of memory.
func OutOfMemoryKills() int64 {
	dirs := group()
	if len(dirs) == 0 {
		return 0
	}
	return counter(field(dirs[0], "memory.events"), "oom_kill")
}

// RefusedTasks counts the processes and threads that the kernel did not start
// because of the limit of this control group or of one above it.
func RefusedTasks() int64 {
	var n int64
	for i, dir := range group() {
		if f := field(dir, "pids.events.local"); f != nil {
			n += counter(f, "max")
		} else if i == 0 { // Before Linux 6.11 the group of the process counts them.
			n += counter(field(dir, "pids.events"), "max")
		}
	}
	return n
}

func counter(fields []string, name string) int64 {
	if i := slices.Index(fields, name); i >= 0 && i+1 < len(fields) {
		if n, err := strconv.ParseInt(fields[i+1], 10, 64); err == nil {
			return n
		}
	}
	return 0
}

// Machine describes what a check can depend on. It names no host.
type Machine struct {
	Architecture string   `json:"architecture"`
	Processor    string   `json:"processor"`
	Features     []string `json:"features"`
	MemoryBytes  int64    `json:"memory_bytes"`
}

// Features of interest to the harnesses of the pinned repository.
var features = []string{"adx", "aes", "avx2", "avx512bw", "avx512f", "avx512ifma", "avx512vbmi", "avx512vl", "bmi1", "bmi2", "gfni", "sha_ni", "vaes", "vpclmulqdq", "user_shstk", "ibt"}

func Inspect(architecture string) Machine {
	m := Machine{Architecture: architecture, Processor: "unknown", Features: []string{}}
	raw, _ := os.ReadFile("/proc/cpuinfo")
	first, _, _ := strings.Cut(string(raw), "\n\n") // one processor stands for all
	for _, line := range strings.Split(first, "\n") {
		name, value, _ := strings.Cut(line, ":")
		switch strings.TrimSpace(name) {
		case "model name":
			m.Processor = strings.Join(strings.Fields(value), " ")
		case "flags", "Features":
			have := strings.Fields(value)
			for _, f := range features {
				if slices.Contains(have, f) {
					m.Features = append(m.Features, f)
				}
			}
		}
	}
	raw, _ = os.ReadFile("/proc/meminfo")
	if f := strings.Fields(string(raw)); len(f) > 2 && f[0] == "MemTotal:" {
		if n, err := strconv.ParseInt(f[1], 10, 64); err == nil {
			m.MemoryBytes = n * 1024
		}
	}
	return m
}

// CanOverlay reports whether the installed Bubblewrap can mount overlays (0.11).
func CanOverlay(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := isolate.Command(ctx, "--version").Output()
	if err != nil {
		return false
	}
	f := strings.Fields(string(out))
	if len(f) != 2 {
		return false
	}
	v := strings.Split(f[1], ".")
	if len(v) < 2 {
		return false
	}
	major, err1 := strconv.Atoi(v[0])
	minor, err2 := strconv.Atoi(v[1])
	return err1 == nil && err2 == nil && (major > 0 || minor >= 11)
}
