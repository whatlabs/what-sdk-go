# Testing, Coverage, Examples & Benchmark Standard

Reference files: [`jsonx/jsonx_test.go`](../../../../jsonx/jsonx_test.go), [`jsonx/example_test.go`](../../../../jsonx/example_test.go), [`jsonx/bench_test.go`](../../../../jsonx/bench_test.go).

## Table of Contents

- [1. Unit Tests (`<pkg>_test.go`)](#1-unit-tests-pkg_testgo)
- [2. Testable GoDoc Examples (`example_test.go`)](#2-testable-godoc-examples-example_testgo)
- [3. Benchmarks (`bench_test.go`)](#3-benchmarks-bench_testgo)

## 1. Unit Tests (`<pkg>_test.go`)

### Package & Structure
- Default to **black-box testing** (`package <pkg>_test`) so tests validate the real public API and prevent accidental coupling to internals.
- Keep all unit tests in a single `<pkg>_test.go` organized with clear section banners:
  ```go
  // =============================================================================
  // Shared Fixtures
  // =============================================================================

  // =============================================================================
  // Core API
  // =============================================================================

  // =============================================================================
  // Error Compatibility & Edge Cases
  // =============================================================================

  // =============================================================================
  // Concurrency Safety
  // =============================================================================
  ```
- Only split additional `<feature>_test.go` or white-box `internal_test.go` files when a package is genuinely large (e.g., `logger/`).

### Test Writing Rules
- **Parallel by default**: Call `t.Parallel()` in every stateless top-level test and subtest (`t.Run(...)`).
- **Naming**: `Test<Symbol>` or `Test<Symbol>_<Scenario>`. Use concise, descriptive subtest names.
- **Table-driven tests**: Group input/output matrices in `tests := []struct{ ... }{}` loops.
- **Assertions**: Always format messages with **`got` before `want`**:
  ```go
  if got != tt.want {
      t.Errorf("Valid(%q) = %v, want %v", tt.input, got, tt.want)
  }
  ```
- **Modern testing helpers** (`usetesting` / `modernize`):
  - Use `t.TempDir()`, `t.Chdir(...)`, `t.Setenv(...)`, `t.Helper()`, `sync.WaitGroup.Go(...)`, and `errors.AsType[T](err)`.
- **Interface compile-time checks**: When matching a stdlib interface, assert parity with `var _ mypkg.Encoder = (*json.Encoder)(nil)`.
- **Must-cover behavioral categories**:
  1. Happy-path parity against stdlib (when applicable)
  2. Mutation safety & error rollback (e.g., mutating input `[]byte`, verifying `dst` rollback on error)
  3. Error types — both **positive** (`errors.AsType[*Expected](err)`) and **negative** (`!errors.AsType[*Wrong](err)`) checks, plus non-empty `err.Error()`
  4. Oversized inputs (verifying pool cap limits & fallback paths)
  5. High-concurrency stress test (`32+` goroutines via `sync.WaitGroup.Go`)

### Coverage Strategy (Target: ≥ 90%, Core Packages: 100%)
1. Inspect exact uncovered blocks instead of guessing:
   ```bash
   go test -count=1 -covermode=atomic -coverprofile=code_report/cov.out ./<pkg>
   go tool cover -func=code_report/cov.out | grep -v "100.0%"
   awk 'NR>1 && $3==0 {print}' code_report/cov.out
   ```
2. For each uncovered line, ask **why** first:
   - Missing real edge-case test (e.g., negative `errors.As` match, oversized buffer, stream error)? → Add a clean black-box test case.
   - Dead/impossible branch from defensive duplication? → Simplify the production code cleanly rather than writing artificial white-box tests.
3. For packages with architecture build tags, measure coverage on **every** backend (e.g., `go test -cover ./jsonx` AND `GOARCH=386 go test -cover ./jsonx`).

## 2. Testable GoDoc Examples (`example_test.go`)

- Place in `package <pkg>_test`.
- Name functions `Example<Symbol>()` or `Example<Symbol>_<scenario>()` (lowercase scenario suffix) so `pkg.go.dev` attaches each example directly under its symbol.
- Every example MUST include an exact `// Output:` block so `go test` executes and validates stdout:
  ```go
  func ExampleMarshal() {
  	type user struct {
  		ID   int64  `json:"id"`
  		Name string `json:"name"`
  	}

  	data, err := jsonx.Marshal(user{ID: 42, Name: "Alice"})
  	if err != nil {
  		panic(err)
  	}
  	fmt.Println(string(data))
  	// Output:
  	// {"id":42,"name":"Alice"}
  }
  ```
- Verify with `go test -v -run '^Example' ./<pkg>`.

## 3. Benchmarks (`bench_test.go`)

- Place in `package <pkg>_test` to benchmark the real public API.
- Declare package-level sink variables (`benchBytesSink`, `benchStringSink`, `benchBoolSink`) and assign outputs to prevent compiler dead-code elimination (DCE).
- Always call `b.ReportAllocs()` and use **`for b.Loop()`** (never legacy `for i := 0; i < b.N; i++`).
- Organize hierarchically for easy `benchstat` comparison:
  - `BenchmarkCompare/<Op>/Stdlib` vs `BenchmarkCompare/<Op>/<PKG>` (simple + large payloads)
  - `BenchmarkParallel/<Op>` using `b.RunParallel` with `for pb.Next()`
- Example skeleton:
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
  ```
- Verify with `go test -bench=. -benchmem -benchtime=100ms -run=^$ ./<pkg>`.
