---
name: go-testing
description: >-
  Production-ready Go testing standards for what-sdk-go covering black-box
  tests, table-driven subtests, parallel execution, deterministic concurrency
  with testing/synctest, fuzzing, executable GoDoc examples, coverage analysis,
  test doubles/GoMock, httptest, and build-tagged integration tests. Use when
  writing or reviewing tests, debugging flaky tests, or closing coverage gaps.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Testing Standards (`what-sdk-go`)

Treat tests as fast, deterministic executable specifications of public API behavior — zero external assertion dependencies, zero flakiness, and high signal on failure.

---

## Quick Reference

1. **Black-box by default**: Write tests in `package <pkg>_test` to verify public contracts and avoid coupling to internals.
2. **Lean file layout**: Keep unit tests in `<pkg>_test.go`, runnable GoDoc examples in `example_test.go`, and benchmarks in `bench_test.go` (split extra `<feature>_test.go` files only when a package grows large).
3. **Stdlib assertions first**: Compare directly with Go `testing` and format `got` before `want` (`t.Errorf("Fn(%q) = %v, want %v", in, got, want)`); mark helpers with `t.Helper()`. Do not add third-party assertion packages to `go.mod`.
4. **Table-driven named subtests**: Give every matrix entry a lowercase `name` and pass it to `t.Run(tt.name, ...)`.
5. **Parallel & order-independent**: Call `t.Parallel()` in stateless tests and subtests (omit only when mutating process-global state such as global registries or env vars).
6. **Modern stdlib helpers**: Use `t.TempDir()`, `t.Chdir()`, `t.Setenv()`, `t.Context()`, `t.ArtifactDir()` (Go 1.26+), `sync.WaitGroup.Go`, and `errors.AsType[T]`.
7. **Deterministic concurrency**: Prefer `testing/synctest` (`synctest.Test`, `synctest.Wait`, Go 1.27+ `synctest.Sleep` and `httptest.NewTestServer`) over wall-clock `time.Sleep`.
8. **Fuzzing & Examples**: Add `Fuzz<Symbol>` for parsers, codecs, and maskers; add `Example<Symbol>` with `// Output:` in `example_test.go`.
9. **Mock interfaces, not concrete types**: Prefer lightweight hand-written fakes or `go.uber.org/mock` (already in `go.mod`, regenerated via `go generate` / `make generate`).
10. **Coverage as a gap finder**: Target **≥ 90%** per package (**100%** on core packages like `jsonx`, `mask`) and never drop module coverage below **80%**.

---

## Key Rules & Patterns

### 1. Table-Driven Subtests (Stdlib Pattern)
```go
func TestPhone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "e164", in: "+84901234567", want: "+84******567"},
		{name: "local 8 digits", in: "91234567", want: "91****67"},
		{name: "too short", in: "1234", want: "***"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := mask.Phone(tt.in); got != tt.want {
				t.Errorf("Phone(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
```

### 2. Essential Test Categories for Every Package
- **Contract & parity**: Happy-path behavior (and stdlib parity for drop-in accelerators like `jsonx`).
- **Immutability & rollback**: Mutating caller buffers or slices after calls must not corrupt outputs; error paths must roll back caller buffers.
- **Error verification**: Check both positive (`errors.Is` / `errors.AsType`) and negative error matches, plus non-empty `err.Error()`.
- **Boundary & fail-closed inputs**: Empty, nil, cyclic, oversized, and malformed UTF-8 inputs.
- **Concurrency safety**: Multi-goroutine stress tests via `sync.WaitGroup.Go` (and `go test -race` when a C compiler is available).
- **Non-native build tags**: Explicitly test fallback backends (e.g., `GOARCH=386 go test ./jsonx`).

### 3. Go 1.26–1.27 Testing Features
- **`t.ArtifactDir()` (Go 1.26+)**: Persist golden/debug test outputs without polluting the repo.
- **`stdversion` vet check (Go 1.27+)**: `go test` automatically flags APIs newer than `go.mod`'s `go` directive.
- **Go 1.26-compatible literals**: Prefer explicit helper variables over Go 1.27 `embedlit` shorthand if keeping broad IDE compatibility while still passing `go fix -diff ./...`.

---

## Verification & Enforcement

```bash
# Full 9-step per-package gate
./.agents/skills/go-package/scripts/verify_package.sh <pkg>

# Targeted runs
go test -v -count=1 ./<pkg>
go test -race -count=2 ./...
GOARCH=386 go test -count=1 ./jsonx ./mask
go test -fuzz=Fuzz<Name> -fuzztime=5s ./<pkg>
go test -v -run '^Example' ./<pkg>
```

---

## References & Helpers

- [Coverage Modes & Gap Analysis](./references/coverage.md)
- [Executable GoDoc Examples](./references/examples.md)
- [Test Helpers & Timeouts](./references/helpers.md)
- [HTTP Handler Testing (`httptest`)](./references/http-testing.md)
- [Integration Testing (`//go:build integration`)](./references/integration-testing.md)
- [Mocking Interfaces & Test Doubles](./references/mocking.md)
- [Package-Local Benchmark Shape](./references/benchmarks.md)

---

## Related Skills

- [go-package](../go-package/SKILL.md) — package layout, coverage thresholds, and 9-step verifier
- [go-benchmark](../go-benchmark/SKILL.md) — `for b.Loop()`, `benchstat`, `pprof`, and `trace`
- [go-naming](../go-naming/SKILL.md) — test function, subtest, and helper naming conventions
- [go-error-handling](../go-error-handling/SKILL.md) — `errors.Is` and `errors.AsType` assertion patterns
