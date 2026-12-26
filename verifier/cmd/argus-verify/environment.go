//go:build linux

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/Animus-OSC/argus-open/internal/localio"
	"github.com/Animus-OSC/argus-open/verifier/catalog"
	"github.com/Animus-OSC/argus-open/verifier/sandbox"
)

// A preflight can reject insufficient capacity. It cannot reserve that
// capacity or certify the contents of the source tree or tool cache.
type environment struct {
	Profile      catalog.Metadata `json:"required"`
	Machine      sandbox.Machine  `json:"machine"`
	Limits       sandbox.Limits   `json:"limits"`
	EffectiveMiB int64            `json:"effective_memory_mib"`
	Probe        string           `json:"sandbox"`
	MissingTools []string         `json:"missing_tools"`
	Blockers     []string         `json:"blockers"`
}

func checkEnv(ctx context.Context, f *flag.FlagSet, args []string, out *report) (int, error) {
	id, tools := f.String("profile", "", ""), f.String("tools", "", "")
	if err := parse(f, args, "profile"); err != nil {
		return 2, err
	}
	m, err := catalog.Inventory()
	if err != nil {
		return 2, err
	}
	i := slices.IndexFunc(m.Profiles, func(p catalog.Metadata) bool { return p.ID == *id })
	if i < 0 {
		return 2, usageError("unknown profile. See argus-verify list")
	}
	if *tools != "" {
		*tools, err = filepath.Abs(*tools)
		if err != nil {
			return 2, err
		}
	}
	e := environment{Profile: m.Profiles[i], Machine: sandbox.Inspect(runtime.GOARCH), Limits: sandbox.Measure()}
	return e.assess(ctx, out, *tools, os.Geteuid(), sandbox.Works)
}

func (e *environment) assess(ctx context.Context, out *report, tools string, uid int, probe func(context.Context, string) error) (int, error) {
	p := e.Profile
	e.MissingTools = []string{}
	e.Blockers = []string{}
	add := func(code, detail string) {
		if !slices.Contains(out.Reasons, code) {
			out.Reasons = append(out.Reasons, code)
		}
		e.Blockers = append(e.Blockers, detail)
	}
	e.Probe = "not_run"
	out.Outcome = "ready"
	switch {
	case e.Machine.Architecture != "amd64":
		out.Outcome = "unsupported"
		add("unsupported_target", "the native executor requires Linux x86-64")
	case uid == 0:
		add("privileged_user", "use an unprivileged account")
	default:
		if err := probe(ctx, "/"); err != nil {
			e.Probe = "failed"
			add("sandbox_unavailable", err.Error())
		} else {
			e.Probe = "passed"
		}
	}
	if err := ctx.Err(); err != nil {
		out.Outcome = "ok"
		return 2, err
	}
	limit := e.Machine.MemoryBytes
	if n := e.Limits.MemoryBytes; n > 0 {
		limit = min(limit, n)
	} else {
		add("memory_limit_unknown", "no enforced memory ceiling detected")
	}
	e.EffectiveMiB = limit >> 20
	if e.EffectiveMiB < int64(p.MemoryMiB) {
		add("memory_insufficient", "effective memory is below the profile minimum")
	}
	if p.Tasks > 0 && e.Limits.Tasks < int64(p.Tasks) {
		add("tasks_insufficient", "task limit is unknown or below the profile minimum")
	}
	for _, feature := range p.CPU {
		if !slices.Contains(e.Machine.Features, feature) {
			add("missing_cpu_feature", "CPU feature "+feature+" is unavailable")
		}
	}
	for _, name := range p.Tools {
		if !toolPresent(tools, name) {
			e.MissingTools = append(e.MissingTools, name)
			add("tool_missing", "tool store missing or incomplete for "+name)
		}
	}
	if len(e.Blockers) > 0 && out.Outcome == "ready" {
		out.Outcome = "blocked"
	}
	out.Data = e
	const note = "Preflight inspects capacity limits and tool markers only. Versions, cache completeness, source identity and admission require separate checks."
	out.Warnings = append(out.Warnings, note)
	fmt.Fprintf(out, "%s  %s\nRequired  %d MiB, tasks %d, CPU %v, tools %v, %d seconds\n", out.Outcome, p.ID, p.MemoryMiB, p.Tasks, p.CPU, p.Tools, p.WallSeconds)
	fmt.Fprintf(out, "Detected  %s, %d MiB, CPU %v, sandbox %s\n", e.Machine.Architecture, e.Machine.MemoryBytes>>20, e.Machine.Features, e.Probe)
	fmt.Fprintf(out, "Effective %d MiB, task ceiling %d (zero means unknown)\nMissing tool inputs %v\n", e.EffectiveMiB, e.Limits.Tasks, e.MissingTools)
	fmt.Fprintln(out, note)
	if len(e.Blockers) > 0 {
		out.Retry = "correct_environment"
		return 2, errors.New(strings.Join(e.Blockers, ". "))
	}
	return 0, nil
}

// Inspect preparation markers without invoking binaries from the tool store.
func toolPresent(tools, name string) bool {
	if tools == "" {
		return false
	}
	dir := filepath.Join(tools, name)
	if !localio.PlainDir(dir) {
		return false
	}
	if name == "crates" {
		entries, err := os.ReadDir(filepath.Join(dir, "registry/cache"))
		return err == nil && len(entries) > 0
	}
	kind, _, _ := strings.Cut(name, "-")
	marker, ok := map[string]string{
		"rust": "bin/rustc", "lean": "bin/lean", "go": "bin/go", "mathlib": "lake-manifest.json", "py": "packages.txt",
	}[kind]
	if !ok {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, marker))
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}
