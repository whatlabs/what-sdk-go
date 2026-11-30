---
name: go-concurrency
description: >-
  Go concurrency design and safety standards for what-sdk-go covering goroutine
  lifecycle and leak prevention, channels and select, channel ownership and
  direction, sync.Mutex/RWMutex/sync.Map/sync.Once/sync.Pool/atomics,
  sync.WaitGroup.Go, errgroup, singleflight, bounded worker pools, and
  fan-out/fan-in pipelines. Use when writing or reviewing concurrent Go code,
  choosing between channels and mutexes, protecting shared state, or preventing
  goroutine leaks and data races.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Concurrency Standards (`what-sdk-go`)

Treat every goroutine as a managed resource: every spawned goroutine MUST have an explicit owner, a guaranteed exit path, bounded concurrency, and clean error propagation.

---

## Quick Reference

### Choosing the Right Primitive

| Scenario | Primitive | Notes |
| :--- | :--- | :--- |
| Transferring data ownership between goroutines | Channel (`chan<-`, `<-chan`) | Sender owns and closes; default to unbuffered |
| Coordinating shutdown / cancellation | `context.Context` + `select` | Always include `<-ctx.Done()` in blocking selects |
| Protecting shared struct fields | `sync.Mutex` / `sync.RWMutex` | Keep critical sections short; never hold across I/O; never upgrade `RLock` to `Lock` |
| Lock-free counters / flags / versions | `sync/atomic` (`atomic.Bool`, `atomic.Uint64`) | Typed atomics (Go 1.19+); zero lock overhead |
| Read-heavy concurrent cache (write-once / rare writes) | `sync.Map` | Ideal for type/metadata caches (see `mask/struct.go`); use `RWMutex`+map for write-heavy maps |
| Reusing short-lived buffers | `sync.Pool` | Always `Reset()` before `Put()` and cap max retained capacity |
| One-time lazy initialization | `sync.Once` / `sync.OnceFunc` / `sync.OnceValue` | Thread-safe without `init()` side effects |
| Fire-and-wait goroutines (no errors) | `sync.WaitGroup` | Prefer Go 1.25+ `wg.Go(func() { ... })` |
| Wait + first error + sibling cancellation + concurrency limit | `golang.org/x/sync/errgroup` | `WithContext` + `SetLimit(n)` |
| Deduplicating concurrent expensive lookups | `golang.org/x/sync/singleflight` | Prevents cache stampedes |

### Goroutine Pre-Spawn Checklist
Before writing `go ...` or `wg.Go(...)`, verify:
1. **Exit condition**: How does this goroutine stop (`ctx.Done()`, channel close, `Close()`/`Shutdown()`)?
2. **Wait handle**: Can the caller wait for completion (`sync.WaitGroup`, `errgroup`, done channel)?
3. **Channel ownership**: Does only the sender close the channel, and are channel directions typed (`chan<-` / `<-chan`)?
4. **Backpressure & bounds**: Is goroutine count bounded (worker pool / semaphore / `SetLimit`)?
5. **Necessity**: Does concurrency actually improve latency or throughput enough to justify the complexity?

---

## Key Rules & Patterns

### 1. Core Safety Rules
- **Send immutable values or copies** across channels — passing mutable pointers reintroduces shared-memory races.
- **Avoid `time.After` in hot loops** — reuse `time.NewTimer` + `Reset` (in Go 1.23+, unreferenced timers are GC'd, but reusing a timer avoids per-iteration allocations).
- **Guard long-lived background goroutines** with `recover()` at their top-level entry point so an unexpected panic does not bring down the host process silently.
- **Always call `wg.Add(1)` before spawning** (or use Go 1.25+ `wg.Go(...)` which handles `Add`/`Done` automatically and eliminates race bugs).

### 2. Goroutine Leak Detection (Go 1.25–1.27)
- **Unit tests**: Use Go 1.25+ `testing/synctest` (`synctest.Test` fails automatically if any goroutine spawned in the bubble leaks; see [go-testing](../go-testing/SKILL.md)).
- **Production / runtime profiling (Go 1.27+)**: Use the built-in `runtime/pprof` `goroutineleak` profile (`/debug/pprof/goroutineleak?debug=2`), `runtime.NumGoroutine()`, and `go test -race -count=2 ./...`.

### 3. `what-sdk-go` Alignment
- **Zero-dependency stdlib primitives first**: SDK packages (`jsonx`, `mask`, `logger`, `utils`) rely on Go stdlib (`sync`, `sync/atomic`, `context`, channels) — do not add third-party concurrency or reactive-stream frameworks to `go.mod` without clear justification.
- **Document concurrency contracts**: Every exported type (e.g., `mask.Masker`, `logger.Logger`) must explicitly state its concurrent-use guarantees in GoDoc.

---

## Verification & Enforcement

```bash
# Race detection (runs -race -count=2 when C compiler is present)
make test-race
go test -race -count=2 ./...

# Static checks (copylocks, loopvar, modernize wg.Go)
go vet ./...
golangci-lint run ./...
go fix -diff ./...
```

---

## References & Helpers

- [Channels, `select`, Ownership & Timers](./references/channels-and-select.md)
- [Sync Primitives (`Mutex`, `RWMutex`, `sync.Map`, `sync.Pool`, Atomics, `Once`, `errgroup`, `singleflight`)](./references/sync-primitives.md)
- [Pipelines, Worker Pools & Go 1.23+ Iterators](./references/pipelines.md)

---

## Related Skills

- [go-context](../go-context/SKILL.md) — cancellation propagation, deadlines, `AfterFunc`, and `WithoutCancel`
- [go-testing](../go-testing/SKILL.md) — deterministic concurrency tests (`testing/synctest`) and race stress tests
- [go-performance](../go-performance/SKILL.md) — false sharing, cache-line padding, and `sync.Pool` hot-path tuning
- [go-benchmark](../go-benchmark/SKILL.md) — `BenchmarkParallel`, `-mutexprofile`, and `go tool trace`
