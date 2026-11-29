---
name: go-package-standard
description: >-
  Complete engineering standard and step-by-step workflow for creating, refactoring,
  testing, benchmarking, and documenting Go packages in what-sdk-go using jsonx as
  the golden reference. Use this skill whenever creating a new package, refactoring
  an existing package (e.g., logger, utils), writing GoDoc, writing unit tests or
  benchmarks, achieving high/100% coverage, or authoring package READMEs and CLI examples.
---

# Go Package Standard (`what-sdk-go`)

Use [`jsonx/`](../../../jsonx) as the concrete reference implementation for every package in this repository.

## Standard Package Layout

Keep packages lean — avoid splitting small implementation or test code into unnecessary micro-files:

```text
<pkg>/
├── doc.go            # GoDoc package documentation (Go 1.19+ comment spec)
├── <pkg>.go          # Exported types, interfaces, public API, and shared helpers
├── <impl>.go         # Optional: distinct implementations (e.g., build-tagged backends)
│
├── <pkg>_test.go     # Black-box unit tests (package <pkg>_test)
├── example_test.go   # Testable GoDoc examples (package <pkg>_test, // Output:)
├── bench_test.go     # Benchmarks (package <pkg>_test, stdlib compare + parallel)
│
├── mocks/            # Optional: generated mocks via `go generate`
└── docs/
    ├── README.md     # 10-section user guide & full-signature API reference
    └── example/
        └── main.go   # Runnable CLI showcase (`go run ./<pkg>/docs/example`)
```

> Split additional `<feature>_test.go` or white-box `internal_test.go` files **only** when a package grows large enough that a single `<pkg>_test.go` becomes difficult to navigate.

---

## Step-by-Step Workflow

Read only the reference guide(s) needed for your current task:

1. **Design Structure, Go Style & GoDoc** → Read [references/go-style-and-godoc.md](./references/go-style-and-godoc.md)
   - Start every non-generated `.go` file with `// Copyright (c) 2026 WhatLabs` + blank line.
   - Define a minimal, intentional exported API with zero unused symbols and zero `init()` side effects.
   - Follow Go 1.27+ idioms (`any`, `errors.AsType`, `reflect.TypeFor`, `new(expr)`, `sync.WaitGroup.Go`).
   - Write `doc.go` using `# Headings`, `[Symbol]` cross-links, and an indented Quick Start snippet.
   - Use compile-time build tags for platform-specific optimizations (no future unreleased Go version guards).

2. **Write Tests, Examples & Benchmarks** → Read [references/testing-and-benchmarks.md](./references/testing-and-benchmarks.md)
   - Write black-box tests in `<pkg>_test.go` (`package <pkg>_test`) with `t.Parallel()`, table-driven cases, and `got ... want ...` assertions.
   - Target **≥ 90% coverage** (**100%** on core packages) by testing real public behaviors and removing unreachable dead code instead of adding white-box hacks.
   - Add `example_test.go` with concise `Example<Symbol>()` functions verified by `// Output:`.
   - Add `bench_test.go` using `b.ReportAllocs()`, `for b.Loop()`, package-level DCE sinks, `BenchmarkCompare`, and `BenchmarkParallel`.

3. **Write Package Docs & Runnable CLI Example** → Read [references/docs-and-examples.md](./references/docs-and-examples.md)
   - Author `<pkg>/docs/README.md` following the 10-section standard with an ASCII architecture diagram, error-handled snippets, Compatibility & Guarantees table, fresh benchmark measurements, and full-signature API Reference.
   - Author `<pkg>/docs/example/main.go` using the `main()` → `run() error` pattern with a `sections` table, self-contained `demo*()` functions returning wrapped `%w` errors, and zero ignored errors.

4. **Run Automated Verification Gate**
   Run the bundled verification script against the target package:
   ```bash
   ./.agent/skills/go-package-standard/scripts/verify_package.sh <pkg>
   ```
   - For packages with architecture build tags (like `jsonx`), also verify non-native fallback architectures (e.g., `GOARCH=386`).
   - Run `make ci` (or full repo checks) when changes touch shared packages or `go.mod`.
   - Ensure zero leftover temporary files (`code_report/`).

---

## Reference Guides & Helpers

- [Go Coding Style, Architecture & GoDoc](./references/go-style-and-godoc.md)
- [Testing, 100% Coverage, Examples & Benchmarks](./references/testing-and-benchmarks.md)
- [Package README & CLI Example Templates](./references/docs-and-examples.md)
- [Package Verifier Script](./scripts/verify_package.sh)
