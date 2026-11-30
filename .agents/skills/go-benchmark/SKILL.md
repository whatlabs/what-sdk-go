---
name: go-benchmark
description: >-
  Go benchmarking, profiling, and performance measurement standards for
  what-sdk-go covering for b.Loop() benchmarks, DCE sinks, allocation tracking,
  benchstat statistical comparison, pprof CPU/memory/mutex profiling, go tool
  trace, compiler escape and inlining analysis, and CI regression detection.
  Use when writing, running, or comparing Go benchmarks, profiling hot paths,
  or documenting statistically verified performance improvements.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Benchmarking & Profiling (`what-sdk-go`)

Never optimize blind or trust a single noisy benchmark run. Enforce `for b.Loop()`, allocation reporting, serial measurements on identical toolchains, and statistical proof via `benchstat` before claiming any performance win.

---

## Quick Reference

| Flag / Command | Purpose |
| :--- | :--- |
| `go test -bench=. -benchmem -run=^$ ./<pkg>` | Run all benchmarks with `B/op` & `allocs/op`, skipping unit tests |
| `-count=10` | Collect statistically meaningful samples for `benchstat` |
| `-benchtime=2s` | Extend per-benchmark measurement window to stabilize noisy hot paths |
| `-cpu=1,4,16` | Measure multi-core scaling across `GOMAXPROCS` |
| `-cpuprofile=/tmp/cpu.prof` | Capture CPU profile (`go tool pprof -top /tmp/cpu.prof`) |
| `-memprofile=/tmp/mem.prof` | Capture heap profile (`go tool pprof -top -alloc_objects /tmp/mem.prof`) |
| `-mutexprofile=/tmp/mutex.prof` | Capture lock contention profile (`go tool pprof -top /tmp/mutex.prof`) |
| `-trace=/tmp/trace.out` | Capture scheduler/GC execution trace (`go tool trace /tmp/trace.out`) |
| `go build -gcflags='-m=2' ./<pkg>` | Inspect compiler escape analysis and inlining decisions |
| `benchstat old.txt new.txt` | Statistically compare baseline vs candidate (confidence intervals + p-values) |

---

## Key Rules & Patterns

### 1. Standard `bench_test.go` Shape (`package <pkg>_test`)
Place benchmarks in `<pkg>/bench_test.go`, always call `b.ReportAllocs()`, use **`for b.Loop()`** (never legacy `for i := 0; i < b.N; i++`), assign outputs to package-level DCE sinks, and structure sub-benchmarks hierarchically for clean `benchstat` diffs:

```go
var benchBytesSink []byte

func BenchmarkCompare(b *testing.B) {
	b.Run("MarshalSimple", func(b *testing.B) {
		b.Run("Stdlib", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchBytesSink, _ = json.Marshal(benchSimpleUser)
			}
		})
		b.Run("JSONX", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				benchBytesSink, _ = jsonx.Marshal(benchSimpleUser)
			}
		})
	})
}

func BenchmarkParallel(b *testing.B) {
	b.Run("MarshalSimple", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			var sink []byte
			for pb.Next() {
				sink, _ = jsonx.Marshal(benchSimpleUser)
			}
			benchBytesSink = sink
		})
	})
}
```

### 2. Controlled Comparison Rules
- **Same Go toolchain & hardware**: Go 1.27's size-specialized allocator shifts sub-80-byte allocation baselines independent of code changes. Always measure both `old` and `new` on the exact same Go version and CPU.
- **Run benchmarks serially**: Never run two benchmark processes concurrently on the same machine; CPU/cache contention invalidates `ns/op`.
- **Statistical evidence in `perf(<scope>):` commits & READMEs**:
  - Run `-count=10` and paste `benchstat` output including hardware context (`goos/goarch/cpu`).
  - Strip unrelated rows and never claim improvements marked `~` (not statistically significant).
- **Keep repo clean**: Write `.prof`, `.out`, and comparison `.txt` files to `/tmp/` (or clean `code_report/` before committing) — never commit profiling artifacts or add benchmark CLIs to `go.mod`.

---

## Verification & Enforcement

```bash
# Quick benchmark sanity run
go test -bench=. -benchmem -benchtime=100ms -run=^$ ./<pkg>

# Verify modern b.Loop() usage (bloop hint)
gopls check -severity=hint ./<pkg>/bench_test.go
go fix -diff ./<pkg>
```

---

## References & Helpers

- [benchstat Statistical Comparison](./references/benchstat.md)
- [pprof CLI & Profile Interpretation](./references/pprof.md)
- [Execution Tracer (`go tool trace`)](./references/trace.md)
- [Compiler Escape, Inlining & SSA Analysis](./references/compiler-analysis.md)
- [Diagnostic Tools (`fieldalignment`, `GODEBUG`, `runtime/metrics`)](./references/tools.md)
- [CI Regression Detection](./references/ci-regression.md)
- [Production Investigation Session](./references/investigation-session.md)
- [Prometheus Go Runtime Metrics](./references/prometheus-go-metrics.md)

---

## Related Skills

- [go-package](../go-package/SKILL.md) — `bench_test.go` conventions, README benchmark tables, and verification
- [go-performance](../go-performance/SKILL.md) — optimization patterns to apply after profiling identifies a bottleneck
- [go-concurrency](../go-concurrency/SKILL.md) — resolving lock contention and parallel scaling bottlenecks
- [go-testing](../go-testing/SKILL.md) — unit tests, `testing/synctest`, fuzzing, and coverage
- [git-workflow](../git-workflow/SKILL.md) — `perf(<scope>):` commit formatting and Pull Requests
