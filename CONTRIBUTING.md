# Contributing & Package Standard

This document defines the engineering standard for every package in `what-sdk-go`.
Use [`jsonx/`](./jsonx) as the reference implementation when creating or refactoring packages.

---

## 1. Standard Package Layout

Keep packages lean — avoid splitting small code or tests into excessive micro-files:

```text
<pkg>/
├── doc.go            # GoDoc package comment (pkg.go.dev headings, [Symbol] links, Quick Start)
├── <pkg>.go          # Public types, interfaces, and entry-point API
├── <impl>.go         # Implementation files only when logically distinct (e.g., build-tagged backends)
│
├── <pkg>_test.go     # Black-box unit tests (package <pkg>_test)
├── example_test.go   # Testable GoDoc examples (package <pkg>_test, verified by `go test`)
├── bench_test.go     # Benchmarks (package <pkg>_test, sub-benchmarks + stdlib comparisons)
│
├── mocks/            # Optional: generated mocks via `go generate`
└── docs/
    ├── README.md     # Package user guide (follows the standard template below)
    └── example/
        └── main.go   # Runnable CLI demo (`go run ./<pkg>/docs/example`)
```

> Only split extra `<feature>_test.go` or white-box `internal_test.go` files when a package grows large enough that a single `<pkg>_test.go` becomes hard to navigate (e.g., `logger/`).

---

## 2. GoDoc (`doc.go`) Standard

Follow Go's [Doc Comment Specification](https://go.dev/doc/comment):

- Start with `// Package <pkg> provides ...` (concise one-sentence summary).
- Use `# Heading` sections (`# Architecture`, `# Compatibility`, `# Quick Start`).
- Use `[Symbol]` cross-links (`[Marshal]`, `[encoding/json]`).
- Include a minimal indented Quick Start code block.
- Document every exported symbol with a concise comment starting with its name.

---

## 3. Unit Test Standard

- **Prefer black-box tests (`package <pkg>_test`)** for all public API tests, benchmarks, and testable examples.
- **Parallel by default**: Call `t.Parallel()` in stateless tests and subtests.
- **Naming**: `Test<Symbol>` or `Test<Symbol>_<Scenario>`, with clear section headers inside `<pkg>_test.go`.
- **Table-driven**: Group input/output matrices with `tests := []struct{ ... }{}` and lowercase subtest names.
- **Assertions**: Always report `got` before `want` (`got %v, want %v`); mark helpers with `t.Helper()`.
- **Modern testing**: Use `t.TempDir()`, `t.Chdir()`, `t.Setenv()`, `sync.WaitGroup.Go`, and `errors.AsType`.
- **Testable examples (`example_test.go`)**: Include `Example<Symbol>()` functions with exact `// Output:` blocks.
- **Coverage**: Keep package statement coverage ≥ 80% (aim for ≥ 90% on core packages).

---

## 4. Benchmark Standard (`bench_test.go`)

- Place in `package <pkg>_test` to benchmark the real public API.
- Use package-level sink variables (`benchBytesSink`, `benchBoolSink`) to prevent compiler DCE.
- Organize with hierarchical sub-benchmarks (`BenchmarkCompare/<Op>/Stdlib|JSONX`, `BenchmarkParallel/<Op>`).
- Always call `b.ReportAllocs()` and use **`for b.Loop()`**.

---

## 5. Package Documentation (`docs/README.md` & `docs/example/main.go`)

Every `<pkg>/docs/README.md` follows this section order:

1. `# <Package Name>` + 1-line summary + quick navigation links
2. `## Features`
3. `## Installation`
4. `## Quick Start`
5. `## Architecture`
6. `## Usage`
7. `## Compatibility & Guarantees`
8. `## Migration` *(when replacing stdlib or a popular library)*
9. `## Benchmarks` (environment, comparison table, reproducible command, performance techniques)
10. `## API Reference`
11. `## Examples` (links to `example_test.go` and `docs/example/main.go`)

Every `docs/example/main.go` must compile, pass `golangci-lint` (`gocyclo <= 15`), and run cleanly via `go run ./<pkg>/docs/example`.

---

## 6. Pre-Push Quality Gate

```bash
make pre-push   # Auto-fix (deps, modernize, lint-fix, fmt) + full CI verification
make check      # Fast read-only pre-commit verification
make ci         # Full read-only CI pipeline
```
