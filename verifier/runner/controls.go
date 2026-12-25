//go:build linux

package runner

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	v1 "github.com/Animus-OSC/argus-open/api/v1"
	syntheticproject "github.com/Animus-OSC/argus-open/examples/synthetic-project"
	"github.com/Animus-OSC/argus-open/internal/synthetic"
	"github.com/Animus-OSC/argus-open/pkg/evidence"
	"github.com/Animus-OSC/argus-open/verifier/receipt"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
	"github.com/Animus-OSC/argus-open/verifier/seal"
)

// Every bundle carries two genuine argus.receipt/v1 records: Argus's synthetic
// unit tests, run in the same sandbox just before the harness. The good fixture
// has to pass and the bad one has to fail. They show that this sandbox can tell
// the two apart, and nothing about the note.
var controlNames = []string{"fixture-passes", "broken-fixture-fails", "isolation"}

const unitDriver = `import sys, unittest
suite = unittest.defaultTestLoader.discover("/work/tests", pattern="test_*.py", top_level_dir="/work")
count = suite.countTestCases()
result = unittest.TextTestRunner(stream=sys.stderr, verbosity=1).run(suite)
if count == 0 or result.skipped or result.expectedFailures or result.unexpectedSuccesses or result.testsRun != count:
    sys.exit(3)
print("ARGUS_DONE_V1:" + str(result.testsRun), flush=True)
sys.exit(0 if result.wasSuccessful() else 1)
`

const isolationProbe = `[ "$(readlink /proc/self/ns/net)" != "$1" ] && grep -q '^CapEff:.*0000000000000000$' /proc/self/status &&
grep -q '^NoNewPrivs:.*1$' /proc/self/status && ! touch /usr/probe 2> /dev/null && ! (exec 3<> /dev/tcp/192.0.2.1/80) 2> /dev/null && [ ! -e /home ] && [ ! -e /root ]`

var unitDone = regexp.MustCompile(`(?m)^ARGUS_DONE_V1:([0-9]{1,5})$`)

func (r run) controls(ctx context.Context, w *writer, plan string) ([]control, bool) {
	list := []control{}
	add := func(name string, err error) {
		c := control{Name: name, Passed: err == nil, Detail: "as expected"}
		if err != nil {
			c.Detail = clip(err.Error())
		}
		list = append(list, c)
	}
	add(controlNames[0], r.fixture(ctx, w, plan, controlPass, v1.Pass))
	add(controlNames[1], r.fixture(ctx, w, plan, controlFail, v1.Fail))
	add(controlNames[2], r.isolation(ctx))
	for _, c := range list {
		if !c.Passed {
			return list, false
		}
	}
	return list, true
}

func (r run) isolation(ctx context.Context) error {
	host, err := os.Readlink("/proc/self/ns/net")
	if err != nil {
		return err
	}
	x, err := sandbox.Run(ctx, sandbox.Spec{Root: r.Root, Dir: "/", Argv: []string{"/usr/bin/bash", "-c", isolationProbe, "probe", host}, Env: []string{"PATH=/usr/bin:/bin"}, Wall: 20 * time.Second, MaxOutput: 4096})
	if err != nil {
		return err
	}
	if x.Uncertain || x.ExitCode != 0 {
		return fmt.Errorf("the isolation probe failed: %s", clip(string(x.Stderr)))
	}
	return nil
}

// fixture runs one of Argus's two synthetic projects and records it under the
// unchanged argus.receipt/v1 schema.
func (r run) fixture(ctx context.Context, w *writer, plan, name string, want v1.State) error {
	id := map[v1.State]string{v1.Pass: "good", v1.Fail: "bad"}[want]
	dir := r.in("control/" + id)
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	project, _, err := synthetic.CreateFixture(ctx, dir, "local", "synthetic-project")
	if err != nil {
		return err
	}
	tree, commit := project.SourceRef, project.SourceSHA
	if want == v1.Fail {
		if err := os.WriteFile(filepath.Join(tree, "calculator.py"), []byte(syntheticproject.FailingCalculator), 0600); err != nil {
			return err
		}
		if commit, err = r.commit(ctx, tree); err != nil {
			return err
		}
	} else if err := unchanged(tree); err != nil {
		return err
	}
	driver := filepath.Join(dir, "driver.py")
	if err := os.WriteFile(driver, []byte(unitDriver), 0600); err != nil {
		return err
	}
	x, err := sandbox.Run(ctx, sandbox.Spec{Root: r.Root, Dir: "/work", Argv: []string{"/usr/bin/python3", "-I", "-S", "-B", "/runner/driver.py"},
		Binds: []sandbox.Bind{{Host: tree, Guest: "/work"}, {Host: driver, Guest: "/runner/driver.py"}}, Env: []string{"PATH=/usr/bin", "HOME=/tmp"}, Wall: 30 * time.Second, MaxOutput: 64 << 10})
	if err != nil {
		return err
	}
	done := unitDone.FindSubmatch(x.Stdout)
	if x.Uncertain || done == nil {
		return fmt.Errorf("the synthetic tests did not finish: %s", clip(string(x.Stderr)))
	}
	count, err := strconv.Atoi(string(done[1]))
	if err != nil {
		return err
	}
	state := v1.Pass
	if x.ExitCode != 0 {
		state = v1.Fail
	}
	output := append(append([]byte{}, x.Stdout...), 0)
	output = append(output, x.Stderr...)
	e, err := evidence.Seal(v1.Receipt{Version: v1.ReceiptVersion, TaskID: r.RunID + "-" + id, TenantID: "local", ProjectID: "synthetic-project", SourceSHA: commit,
		IdempotencyKey: r.RunID + "-" + id, EventSHA256: plan, PolicyVersion: receipt.PolicyVersion, Model: v1.ModelIdentity{Provider: receipt.NoModel, Digest: seal.Digest([]byte(unitDriver))},
		Observation: v1.Observation{Operation: v1.UnitOperation, Worker: receipt.Worker, ExitCode: x.ExitCode, TestsRun: count, StartedAt: x.StartedAt, FinishedAt: x.FinishedAt, OutputSHA256: seal.Digest(output)},
		State:       state})
	if err != nil {
		return err
	}
	w.json(name, e)
	if state != want {
		return fmt.Errorf("the fixture ended with %s instead of %s", state, want)
	}
	return nil
}

// commit records the broken fixture, so that its receipt names what ran.
func (r run) commit(ctx context.Context, tree string) (string, error) {
	x, err := sandbox.Run(ctx, sandbox.Spec{Root: r.Root, Dir: "/work", Binds: []sandbox.Bind{{Host: tree, Guest: "/work", Write: true}}, Wall: 30 * time.Second, MaxOutput: 4096,
		Argv: []string{"/usr/bin/bash", "-c", `git -c commit.gpgSign=false -c core.hooksPath=/dev/null commit -q -a -m "broken fixture" && git rev-parse HEAD`},
		Env: []string{"PATH=/usr/bin:/bin", "HOME=/nonexistent", "LC_ALL=C.UTF-8", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_AUTHOR_NAME=Argus Synthetic", "GIT_AUTHOR_EMAIL=synthetic@example.invalid",
			"GIT_COMMITTER_NAME=Argus Synthetic", "GIT_COMMITTER_EMAIL=synthetic@example.invalid", "GIT_AUTHOR_DATE=2026-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2026-01-01T00:00:00Z"}})
	if err != nil {
		return "", err
	}
	if x.Uncertain || x.ExitCode != 0 {
		return "", fmt.Errorf("the broken fixture could not be recorded: %s", clip(string(x.Stderr)))
	}
	return strings.TrimSpace(string(x.Stdout)), nil
}

func unchanged(tree string) error {
	root, err := os.OpenRoot(tree)
	if err != nil {
		return err
	}
	defer root.Close()
	return fs.WalkDir(syntheticproject.Files, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		want, err := syntheticproject.Files.ReadFile(name)
		if err != nil {
			return err
		}
		got, err := root.ReadFile(name)
		if err != nil || string(got) != string(want) {
			return fmt.Errorf("the synthetic fixture changed")
		}
		return nil
	})
}
