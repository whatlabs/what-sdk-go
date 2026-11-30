---
name: go-performance
description: >-
  Go performance optimization patterns and methodology for what-sdk-go — if X
  bottleneck, apply Y. Covers allocation reduction, stack buffers, sync.Pool,
  CPU efficiency, inlining, cache locality, struct alignment, GC tuning
  (GOGC/GOMEMLIMIT/PGO), I/O and HTTP transport pooling, algorithmic
  complexity, and caching/singleflight. Use when profiling or benchmarks
  identify a bottleneck, or when reviewing hot-path Go code for performance.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Performance Optimization (`what-sdk-go`)

Profile before optimizing — measure a controlled baseline, isolate one bottleneck, apply one change, verify statistical significance with `benchstat`, and document why the optimization exists.

---

## Quick Reference

### Bottleneck Decision Tree

| Bottleneck | Signal (`pprof` / Benchmark) | Optimization Guide |
| :--- | :--- | :--- |
| Excessive allocations | High `alloc_objects` / `allocs/op`, GC churn | [Memory Optimization](./references/memory.md) |
| CPU-bound hot loop | Function dominates flat/cum CPU profile | [CPU Optimization](./references/cpu.md) |
| GC pauses / container OOM | High GC%, memory spikes near limit | [Runtime Tuning](./references/runtime.md) |
| Network / I/O latency | Goroutines blocked in I/O or off-CPU wait | [I/O & Networking](./references/io-networking.md) |
| Repeated expensive work | Same parse/lookup/fetch recomputed | [Caching & Complexity](./references/caching.md) |
| Algorithmic blowup | Latency scales quadratically (`O(n^2)`) | [Algorithmic Complexity](./references/caching.md#algorithmic-complexity) |
| Lock / channel contention | High `mutex` or `block` profile wait | [go-concurrency](../go-concurrency/SKILL.md) |
| Production runtime regressions | Heap/GC/goroutine metrics drifting in prod | [Production Observability](./references/observability.md) |

### Common Mistakes to Avoid

| Mistake | Fix |
| :--- | :--- |
| Optimizing without profiling | Profile with `pprof` first — intuition misses the real hotspot ~80% of the time |
| Default `http.Client` transport | `MaxIdleConnsPerHost` defaults to `2`; tune `http.Transport` to match concurrency |
| Allocating in hot loops | Use fixed stack `[N]byte` fast paths, `sync.Pool` with capacity caps, and preallocated slices |
| `reflect.DeepEqual` in hot paths | 50–200× slower than typed equality; use `slices.Equal`, `maps.Equal`, `bytes.Equal` |
| `panic`/`recover` as control flow | Stack unwinding allocates heavily; return errors instead |
| Unproven `unsafe` tricks | Forbidden unless justified; in `what-sdk-go`, prefer safe Go or vetted backend APIs with zero `#nosec` |
| Missing `GOMEMLIMIT` in containers | Set `GOMEMLIMIT` to 80–90% of container memory limit to prevent OOM kills |

---

## Key Rules & Patterns

### 1. Rule Out External Bottlenecks First
Before micro-optimizing Go code, confirm time is actually spent in-process rather than waiting on a database, disk, or upstream API (check `go tool pprof` goroutine/block profiles, `go tool trace`, or OpenTelemetry spans).

### 2. Iterative Optimization Loop
1. **Define metric**: latency (`ns/op`), throughput (`ops/s`), or allocations (`B/op`, `allocs/op`).
2. **Write an atomic benchmark** using `for b.Loop()` + `b.ReportAllocs()` (see [go-benchmark](../go-benchmark/SKILL.md)).
3. **Measure baseline**: `go test -bench=BenchmarkTarget -benchmem -count=10 -run=^$ ./<pkg> > /tmp/old.txt`.
4. **Diagnose** via `pprof` (`-cpuprofile`, `-memprofile`), `-gcflags='-m=2'`, or `go tool trace`.
5. **Apply ONE change at a time** and comment why it is faster so future maintainers do not revert it.
6. **Verify statistically**: `benchstat /tmp/old.txt /tmp/new.txt` (run sequentially on the exact same Go toolchain and hardware).
7. **Commit with evidence**: paste `benchstat` output into `perf(<scope>):` commits (see [git-workflow](../git-workflow/SKILL.md)).

### 3. `what-sdk-go` Alignment
- **Zero `// #nosec` & avoid `unsafe`**: Never bypass `gosec` for micro-optimizations — use stack scratch arrays (e.g., `var stack [64]byte` in [`mask/`](../../../mask)), capped `sync.Pool` buffers, compile-time build-tagged backends (e.g., `sonic` on `amd64`/`arm64` in [`jsonx/`](../../../jsonx)), and `sync.Map` metadata caches.
- **Keep `gocyclo <= 15`**: Split slow/fallback paths into dedicated helpers so fast paths stay small, readable, and inlineable.
- **No unnecessary third-party deps**: Prefer Go stdlib (`slices`, `maps`, `strings.Builder`, `strconv.Append*`, `sync.Pool`, `sync/atomic`) over external helper crates.

---

## Verification & Enforcement

```bash
# Baseline vs candidate statistical comparison
go test -bench=. -benchmem -count=10 -run=^$ ./<pkg> > /tmp/bench.txt
benchstat /tmp/old.txt /tmp/new.txt

# Escape analysis, inlining, and profiles
go build -gcflags='-m=2' ./<pkg>
go test -bench=BenchmarkTarget -run=^$ -cpuprofile=/tmp/cpu.prof -memprofile=/tmp/mem.prof ./<pkg>
go tool pprof -top -alloc_objects /tmp/mem.prof
```

---

## References & Helpers

- [Memory Optimization (Allocations, `sync.Pool`, Alignment)](./references/memory.md)
- [CPU Optimization (Inlining, Cache Locality, False Sharing, Reflection)](./references/cpu.md)
- [I/O & Networking (HTTP Transport, Streaming, JSON, Batching)](./references/io-networking.md)
- [Runtime Tuning (`GOGC`, `GOMEMLIMIT`, `GOMAXPROCS`, PGO)](./references/runtime.md)
- [Caching Patterns & Algorithmic Complexity](./references/caching.md)
- [Production Runtime Observability](./references/observability.md)
- [Prometheus Alert Rules Template](./resources/prometheus-alerts.yml)

---

## Related Skills

- [go-benchmark](../go-benchmark/SKILL.md) — `for b.Loop()`, `benchstat`, `pprof`, `trace`, and CI regression gating
- [go-troubleshooting](../go-troubleshooting/SKILL.md) — root-cause debugging, pprof capture, and production diagnostics
- [go-concurrency](../go-concurrency/SKILL.md) — lock contention, `sync.Pool`, `sync.Map`, atomics, and bounded worker pools
- [go-package](../go-package/SKILL.md) — build-tagged backends, `bench_test.go`, and 9-step package verifier
- [git-workflow](../git-workflow/SKILL.md) — documenting `benchstat` deltas in `perf(<scope>):` commits
