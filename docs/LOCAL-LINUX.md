# Local Linux qualification

Use this option when native test isolation is unavailable. It builds the Go test binaries from a clean Git checkout on Linux amd64, then runs them as UID 1000 under Bubblewrap in disposable guest kernels. It never runs a downloaded research profile. The test suites use synthetic inputs, existing local archive fixtures and loopback clients. Keep GitHub runs, local race results, VM checks and production service qualification separate. A successful guest run cannot establish properties of a different host.

## Trusted inputs

Use Debian 13 amd64, Go 1.26.12 with the [prepared module cache](BUILD-AND-TEST.md), Git, Bash, Bubblewrap 0.12, util-linux, GNU coreutils, iproute2, findutils, tar, gzip, awk, grep, sed, diffutils and Python 3.13 with its standard library. The compiler host must be a disposable unprivileged test account with no production credentials. Only use this harness on a reviewed commit. Source tests execute on the build host during inventory. The machine image includes distribution binaries and libraries. Do not distribute it.

Prepare `tools` as the absolute path to an external folder containing extracted and authenticated Debian amd64 packages. Use `dpkg-deb -x` with the **same** destination for each package, without running maintainer scripts. Obtain matching package versions using the signed Debian index and verify each package digest before extraction. The tested packages include QEMU system x86 and system data 10.0.13, SeaBIOS, busybox-static, cpio and the Debian 6.12.117 cloud amd64 kernel with its compressed overlay module. Include QEMU's runtime dependencies. Only one cloud kernel can appear under `boot`. The harness expects the standard Debian package layout. The guest uses an in-memory root, a 360 MiB temporary filesystem, two emulated CPUs, a 640 MiB cgroup memory limit and a 96-task limit. The worker never has a virtual network device, shared filesystem, host disk, monitor or signing credentials.

## Run

Use a new output folder outside the checkout. Reserve at least 2 GiB of scratch storage and 2 GiB of available RAM per concurrent guest. The default of one guest at a time reduces contention. Three jobs allow independent package groups to execute concurrently. The synthetic process-limit cases intentionally reach only their guest cgroup limit. The test process runs without privileges, with no ability to gain privileges on exec.

```sh
export GOTOOLCHAIN=local GOPROXY=off
python3 -B verifier/scripts/isolated_linux.py --tools "$tools" --output "$results" --jobs 1
```

The inventory is generated before the suite. The group manifest is an exact partition of the Go packages. Adding a package without assigning its tests is an error. Every guest reports the source identity, user, process group, bounds, test events and exits. The checker requires an exact test inventory and rejects missing guest markers, nonzero exits, failures and skipped tests. Raw serial logs, normalized test events, input digests and the final report are retained. A failed attempt may leave a partial report and logs. Investigate it with the original files, correct the cause and use a new output folder. Preserve both attempts. The output has no publisher signature.

For a native worker, run the [mandatory command](BUILD-AND-TEST.md) on the actual supported host. The project still requires an independent review and the workflow evidence in the [release contract](../README.md#tests-and-ci).
