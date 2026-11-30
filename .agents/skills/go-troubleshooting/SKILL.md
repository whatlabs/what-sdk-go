---
name: go-troubleshooting
description: >-
  Systematic Go debugging and root-cause troubleshooting for what-sdk-go
  covering bugs, panics, crashes, deadlocks, data races, goroutine leaks,
  test-driven reproduction, pprof capture, Delve (dlv), GODEBUG tracing,
  compilation issues, and production incident debugging. Use whenever
  diagnosing unexpected behavior, flaky tests, hangs, crashes, or regressions
  before writing a fix.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Troubleshooting (`what-sdk-go`)

No fixes without root-cause investigation first. Follow evidence, not intuition: read the full error, write a deterministic reproduction, test one hypothesis at a time, and escalate diagnostic tools only when simpler checks are insufficient.

---

## Quick Reference

### Symptom Decision Tree

| Symptom | First Action | Deep Dive |
| :--- | :--- | :--- |
| Build won't compile | `go build ./... 2>&1` and `go vet ./...` | [compilation.md](./references/compilation.md) |
| Wrong output / logic bug | Write minimal failing test; inspect nil/off-by-one/error paths | [common-go-bugs.md](./references/common-go-bugs.md), [testing-debug.md](./references/testing-debug.md) |
| Random crashes / panics | `GOTRACEBACK=all` and `go test -race -count=2 ./...` | [common-go-bugs.md](./references/common-go-bugs.md), [diagnostic-tools.md](./references/diagnostic-tools.md) |
| Flaky / intermittent test | `go test -race -count=10 -run TestName ./<pkg>` | [concurrency-debug.md](./references/concurrency-debug.md), [testing-debug.md](./references/testing-debug.md) |
| Program hangs / deadlock | Capture goroutine dump (`SIGQUIT` or `/debug/pprof/goroutine?debug=2`) | [concurrency-debug.md](./references/concurrency-debug.md), [pprof.md](./references/pprof.md) |
| High CPU usage | Capture CPU profile (`-cpuprofile`) | [performance-debug.md](./references/performance-debug.md), [pprof.md](./references/pprof.md) |
| Memory growing over time | Compare heap profiles (`-memprofile`, `inuse_space` vs `alloc_objects`) | [performance-debug.md](./references/performance-debug.md), [concurrency-debug.md](./references/concurrency-debug.md) |
| Slow / p99 latency spikes | Capture CPU + mutex + block + execution trace | [performance-debug.md](./references/performance-debug.md), [diagnostic-tools.md](./references/diagnostic-tools.md) |
| Production incident | Structured logs + isolated `pprof` + Go 1.27 `goroutineleak` profile | [production-debug.md](./references/production-debug.md) |

---

## Key Rules & Patterns

### 1. The Golden Rules
1. **Read the error message completely**: Inspect exact file/line, concrete vs interface type mismatches, build tags, and wrapped causes before editing.
2. **Reproduce before fixing**: Capture the bug in a minimal, deterministic failing test (or bisect with `git bisect` for regressions).
3. **Measure instead of guessing**: Trust `-race`, `pprof`, `go tool trace`, and `benchstat` over intuition.
4. **Change one hypothesis at a time**: Bundling multiple speculative edits hides which change actually fixed (or masked) the bug.
5. **Trace full data flow**: Follow callers, upstream validation, and surrounding middleware (use `gopls` references rather than raw grep when tracing interface implementations) before concluding a line is buggy.
6. **Escalate tools incrementally**: Failing unit test / `t.Logf` → `go vet` / `golangci-lint` → `-race` / `testing/synctest` → `pprof` / `GODEBUG` / `dlv`.

### 2. Red Flags (Stop and Re-Analyze)
- Applying a "quick workaround" without knowing why the failure happened.
- Three or more failed fix attempts on the same symptom (mental model is wrong — trace from scratch).
- Each fix introduces a new failure elsewhere (treating symptoms instead of root cause).
- Blaming the Go compiler or stdlib before ruling out local code, build tags, or environment differences.

### 3. `what-sdk-go` Alignment
- **Check non-native build tags**: Bugs in platform-dispatched code (such as `jsonx/goccy.go`) only reproduce under fallback tags — test with `GOARCH=386 go test ./...`.
- **Locale-sensitive tooling**: Prefix floating-point `awk` commands with `LC_ALL=C` when reproducing script/coverage failures.
- **No debug leftovers**: Remove temporary `fmt.Println`, `.prof`/`.out` files, and `code_report/` before finishing; keep every regression test permanently in `<pkg>_test.go`.

---

## Verification & Enforcement

```bash
# Reproduce & stress-test flaky/concurrent bugs
go test -v -count=10 -run TestTarget ./<pkg>
go test -race -count=2 ./...
GOARCH=386 go test -count=1 ./jsonx ./mask

# Static analysis & diagnostics
go vet ./...
golangci-lint run ./...
go build -gcflags='-m=2' ./<pkg>

# Interactive debugger (optional standalone tool: go install github.com/go-delve/delve/cmd/dlv@latest)
dlv test ./<pkg> -- -test.run TestTarget
```

---

## References & Helpers

- [General Debugging Methodology](./references/methodology.md)
- [Common Go Bugs (Nil Interfaces, Shadowing, Slices, Maps, Defer, JSON)](./references/common-go-bugs.md)
- [Test-Driven Debugging & Flaky Tests](./references/testing-debug.md)
- [Concurrency Debugging (Races, Deadlocks, Goroutine Leaks)](./references/concurrency-debug.md)
- [Performance Troubleshooting](./references/performance-debug.md)
- [pprof Setup & Capture Reference](./references/pprof.md)
- [Diagnostic Tools (`GODEBUG`, Delve, Escape Analysis, Trace)](./references/diagnostic-tools.md)
- [Production Debugging Playbook](./references/production-debug.md)
- [Compilation & Build Tag Issues](./references/compilation.md)
- [Code Review Bug Red Flags](./references/code-review-flags.md)

---

## Related Skills

- [go-benchmark](../go-benchmark/SKILL.md) — deep `pprof` interpretation, `benchstat`, and `go tool trace` analysis
- [go-performance](../go-performance/SKILL.md) — optimization patterns once profiling pinpoints a bottleneck
- [go-concurrency](../go-concurrency/SKILL.md) — structured concurrency patterns to prevent leaks and races
- [go-testing](../go-testing/SKILL.md) — deterministic regression tests with `testing/synctest` and fuzzing
- [go-error-handling](../go-error-handling/SKILL.md) — error chains, wrapping, and panic/recover boundaries
