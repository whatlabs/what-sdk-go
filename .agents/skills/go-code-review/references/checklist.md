# Go Code Review Checklist & Output Template

Use this checklist alongside [SKILL.md](../SKILL.md) when reviewing Pull Requests or auditing branch diffs in `what-sdk-go`.

## Table of Contents

- [Pre-Review Context Gathering](#pre-review-context-gathering)
- [Correctness & Error Handling](#correctness--error-handling)
- [API Design & Backward Compatibility](#api-design--backward-compatibility)
- [Security & Fail-Closed Boundaries](#security--fail-closed-boundaries)
- [Concurrency & Resource Lifecycles](#concurrency--resource-lifecycles)
- [Performance & Go 1.27.4 Idioms](#performance--go-1274-idioms)
- [Tests, Benchmarks & Documentation](#tests-benchmarks--documentation)
- [Review Report Template](#review-report-template)

## Pre-Review Context Gathering

1. Read the PR title, description, linked issue, and commit log (`git log --oneline master..HEAD`).
2. Inspect the changed file list (`git diff --stat master...HEAD`) before reading individual hunks.
3. Confirm no temporary artifacts (`code_report/`, `*.prof`, `*.test`) or hand-edited generated files (`*/mocks/*`, `// Code generated ... DO NOT EDIT.`) slipped into the diff.
4. Confirm `go.mod` and `go.sum` contain no unjustified third-party packages and no developer CLI tools.

## Correctness & Error Handling

- Every returned error is checked (no `_ =` discarding real failures).
- Internal errors are wrapped with `fmt.Errorf("<operation>: %w", err)`; `%v` is used only when intentionally hiding internal types at trust boundaries.
- Errors follow the single-handling rule (either logged at the boundary OR returned — never both).
- Error inspection uses `errors.Is` and Go 1.26+ `errors.AsType[T]` (never direct `==` or unchecked type assertions).
- Mutating/append APIs (e.g., `AppendMarshal`) roll back caller buffers on error and never alias shared internal buffers.
- Edge cases are handled safely: `nil` interfaces/slices/maps, empty strings, invalid UTF-8, cyclic structs/maps, zero values, and numeric overflow/truncation.
- `sql.Rows` calls `defer rows.Close()` and checks `rows.Err()` after iteration; `bufio.Scanner` checks `scanner.Err()`.

## API Design & Backward Compatibility

- Every new exported symbol is intentional, documented with GoDoc starting with its name, and free of package stuttering (`mask.New`, not `mask.NewMasker`).
- Existing exported signatures, error sentinel contracts, and zero-value behaviors remain backward-compatible (or breaking changes are explicitly marked with `!` and `BREAKING CHANGE:`).
- Interfaces are small and consumer-defined; constructors accept functional options (`With*`) when configuration is extensible.
- Concurrency safety and ownership contracts are explicitly documented on exported types and functions.

## Security & Fail-Closed Boundaries

- Zero `// #nosec` directives anywhere in `.go` files; any `//nolint` includes a specific linter name and inline justification.
- Untrusted inputs are bounded (`http.MaxBytesReader`, `io.LimitReader`, max recursion depth, HTTP server `ReadHeaderTimeout`/`ReadTimeout`/`WriteTimeout`).
- Filesystem access uses Go 1.24+ `os.Root` (or `utils.OpenFileSecurely`) to block traversal and symlink escapes.
- Cryptography uses `crypto/rand`, authenticated encryption (`crypto/aes` GCM), `crypto/subtle.ConstantTimeCompare`, and never ignores crypto errors.
- Sensitive values and PII fail closed (redacted/rejected on failure) and never leak into logs or error strings.

## Concurrency & Resource Lifecycles

- Every spawned goroutine (`go` or `wg.Go`) has a clear owner, bounded concurrency (`errgroup.SetLimit` / worker pool), and guaranteed exit path on cancellation/shutdown.
- `context.Context` is the first parameter (`ctx`), never stored in a struct, propagated to all downstream I/O, and every `WithCancel`/`WithTimeout`/`WithDeadline` calls `defer cancel()`.
- Mutexes are never copied by value, never held across blocking I/O, and `RLock` is never upgraded to `Lock`.
- HTTP response bodies are drained and closed (`defer resp.Body.Close()`); files, tickers, and listeners are closed on all paths.

## Performance & Go 1.27.4 Idioms

- Hot paths avoid unnecessary heap allocations (preallocated slices/maps, stack scratch arrays, capped `sync.Pool` buffers, `strings.Builder`, `strconv.Append*`).
- `perf(<scope>):` commits include reproducible `benchstat` output (`-count=10`, same toolchain/hardware) with statistically significant deltas (`p < 0.05`, no `~` claims).
- Code uses modern Go 1.27.4 idioms (`any`, `slices`, `maps`, `for i := range n`, `wg.Go`, `errors.AsType`, `t.Context()`, `for b.Loop()`) while keeping embedded struct literal initializers IDE-safe and `go fix -diff ./...` clean.
- Cyclomatic complexity stays `<= 15` (`gocyclo`).

## Tests, Benchmarks & Documentation

- Unit tests are black-box (`package <pkg>_test`), parallel (`t.Parallel()`), table-driven with lowercase subtest names, and report `got` before `want`.
- New behavior and bug fixes include regression tests (and `Fuzz*` targets for parsers, codecs, or maskers).
- Concurrency/timeout tests use `testing/synctest` (`synctest.Test`, `synctest.Sleep`, `httptest.NewTestServer(t, h)`) instead of flaky wall-clock sleeps.
- Fallback build tags are tested and linted explicitly (`GOARCH=386 go test` and `GOARCH=386 golangci-lint run`).
- Coverage meets thresholds (`>= 90%` per package, `100%` on core packages `jsonx`/`mask`, `>= 80%` repo total).
- `example_test.go`, `<pkg>/docs/README.md`, `<pkg>/docs/example/main.go`, `README.md`, and `AGENTS.md` stay synchronized with zero broken links or spelling errors.

## Review Report Template

```markdown
## Code Review Summary

**Verdict:** Approve | Request Changes | Comment
**Scope:** `<branch or PR>` (`<N> files changed`)

### Findings

- **[P0] `<Short title>`** (`path/to/file.go:L10-L20`)
  - **Impact:** `<What breaks or fails open under what input/interleaving>`
  - **Fix:** `<Concrete patch or approach>`

- **[P1] `<Short title>`** (`path/to/file.go:L45`)
  - **Impact:** `<Concrete risk or regression>`
  - **Fix:** `<Concrete patch or approach>`

- **[P2] `<Short title>`** (`path/to/file.go:L88`)
  - **Suggestion:** `<Why and how to improve>`

### Verification Run

- `make ci`: PASS / FAIL
- `GOARCH=386 go test ./jsonx ./mask`: PASS / FAIL
- Coverage: `<pkg> XX.X%`
```
