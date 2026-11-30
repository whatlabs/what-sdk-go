# CI Benchmark Regression Detection

> **Run regression gating in CI only, not on local machines.** Local benchmark results are noisy due to background processes, thermal throttling, and CPU frequency scaling. Even shared CI runners produce 5–10% variance; use official Go team `benchstat` with `-count=10` and relative same-job comparisons, or dedicated self-hosted runners for tight gates.

## Table of Contents

- [Same-Job Baseline Comparison with `benchstat`](#same-job-baseline-comparison-with-benchstat)
- [GitHub Actions Benchmark Workflow](#github-actions-benchmark-workflow)
- [Deterministic Allocation Gate on Shared Runners](#deterministic-allocation-gate-on-shared-runners)
- [Exporting Trend Data (`benchstat -format csv`)](#exporting-trend-data-benchstat--format-csv)
- [Noisy Neighbor Mitigation](#noisy-neighbor-mitigation)
- [System Tuning for Self-Hosted Runners](#system-tuning-for-self-hosted-runners)

## Same-Job Baseline Comparison with `benchstat`

Install the official Go team statistical comparator (`golang.org/x/perf/cmd/benchstat`) as a CI CLI tool (never add it to `go.mod`):

```bash
go install golang.org/x/perf/cmd/benchstat@latest
```

Compare `master` against the PR branch **serially inside the same CI job** using `git worktree` so both runs execute on the exact same CPU and Go 1.27.4 toolchain:

```bash
#!/usr/bin/env bash
set -euo pipefail

BASE_REF="${BASE_REF:-origin/master}"
COUNT="${COUNT:-10}"
PKGS="${PKGS:-./jsonx ./mask ./logger}"

# 1. Measure head (current working tree)
go test -bench=. -benchmem -count="$COUNT" -run=^$ $PKGS | tee /tmp/head.txt

# 2. Measure base in an isolated detached worktree on the same host
TMP_WT="$(mktemp -d)"
trap 'git worktree remove --force "$TMP_WT" >/dev/null 2>&1 || true' EXIT
git worktree add --detach "$TMP_WT" "$BASE_REF"
(cd "$TMP_WT" && go test -bench=. -benchmem -count="$COUNT" -run=^$ $PKGS) | tee /tmp/base.txt

# 3. Statistical comparison
benchstat /tmp/base.txt /tmp/head.txt
```

## GitHub Actions Benchmark Workflow

```yaml
# .github/workflows/benchmark.yml
name: Benchmark
on:
  pull_request:
    branches: [master]

jobs:
  benchmark:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
      - name: Install benchstat
        run: go install golang.org/x/perf/cmd/benchstat@latest
      - name: Compare base vs head benchmarks
        run: |
          go test -bench=. -benchmem -count=10 -run=^$ ./jsonx ./mask > /tmp/head.txt
          git worktree add --detach /tmp/base origin/master
          (cd /tmp/base && go test -bench=. -benchmem -count=10 -run=^$ ./jsonx ./mask) > /tmp/base.txt
          git worktree remove --force /tmp/base
          benchstat /tmp/base.txt /tmp/head.txt
```

## Deterministic Allocation Gate on Shared Runners

On shared cloud runners, `ns/op` fluctuates with host load, whereas `B/op` and `allocs/op` are **100% deterministic**:

- Gate PRs strictly on `allocs/op` and `B/op` regressions (`0%` tolerance on zero-alloc hot paths).
- Treat `ns/op` deltas as advisory on shared runners unless `p < 0.05` and regression exceeds `15–20%`.
- Enforce strict `ns/op` gates (`5–10%`) only on dedicated self-hosted runners with CPU tuning below.

## Exporting Trend Data (`benchstat -format csv`)

Export machine-readable CSV from official `benchstat` to archive historical trends in CI artifacts or observability backends:

```bash
benchstat -format csv /tmp/base.txt /tmp/head.txt > /tmp/bench-delta.csv
```

## Noisy Neighbor Mitigation

Cloud CI environments share hardware with other jobs. Expect 5–10% variance even on quiet machines.

### Why CI benchmarks are noisy

- **Shared CPU/memory** — competing CI jobs share L3 cache and memory bandwidth
- **Thermal throttling** — sustained load reduces clock frequency
- **Different hardware across runs** — runners vary by CPU stepping and virtualization tier
- **Kernel scheduling** — context switches add unpredictable tail latency
- **Disk I/O contention** — shared storage distorts I/O-bound benchmarks

### Strategies

- **Statistical rigor** — run `-count=10` (minimum `-count=6`) and require `benchstat` `p < 0.05`; never claim or fail on `~` rows.
- **Same-job relative comparison** — measure base and head serially in the same job on the same host and Go toolchain.
- **Dedicated benchmark runners** — use isolated self-hosted runners for tight `ns/op` gates on critical hot paths.
- **Never "retry until pass"** — retrying introduces selection bias; fix noise via higher `-count`, longer `-benchtime`, or dedicated hardware.

## System Tuning for Self-Hosted Runners

> **WARNING: These commands modify kernel and CPU settings. Apply them ONLY on dedicated CI runners, NEVER on developer machines or shared servers.**

### Disable CPU frequency scaling

```bash
echo performance | sudo tee /sys/devices/system/cpu/cpu*/cpufreq/scaling_governor
```

### Disable Turbo Boost

```bash
# Intel
echo 1 | sudo tee /sys/devices/system/cpu/intel_pstate/no_turbo

# AMD
echo 0 | sudo tee /sys/devices/system/cpu/cpufreq/boost
```

### Pin benchmarks to specific CPU cores

```bash
# Pin to cores 2 and 3 (leave cores 0-1 for OS and interrupts)
taskset -c 2,3 go test -bench=. -benchmem -count=10 -run=^$ ./...
```

### Disable SMT (Hyper-Threading)

```bash
echo off | sudo tee /sys/devices/system/cpu/smt/control
```

### Combined CI setup script

```bash
#!/usr/bin/env bash
# benchmark-setup.sh — run on a dedicated self-hosted CI runner before benchmarks
set -euo pipefail

echo performance | sudo tee /sys/devices/system/cpu/cpu*/cpufreq/scaling_governor
echo 1 | sudo tee /sys/devices/system/cpu/intel_pstate/no_turbo 2>/dev/null || true
echo off | sudo tee /sys/devices/system/cpu/smt/control 2>/dev/null || true

taskset -c 2,3 go test -bench=. -benchmem -count=10 -run=^$ ./... | tee /tmp/bench.txt
```
