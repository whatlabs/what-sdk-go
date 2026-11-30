---
name: go-package
description: >-
  Complete engineering standard and step-by-step workflow for creating,
  refactoring, testing, benchmarking, and documenting Go packages in
  what-sdk-go using jsonx as the golden reference. Use this skill whenever
  creating a new package, refactoring an existing package (e.g., mask, logger,
  utils), writing GoDoc, writing unit tests or benchmarks, achieving high/100%
  coverage, or authoring package READMEs and CLI examples.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: workflow
---

# Go Package Standard (`what-sdk-go`)

End-to-end engineering standard for every Go package in `what-sdk-go`, using [`jsonx/`](../../../jsonx) and [`mask/`](../../../mask) as concrete reference implementations.

---

## Quick Reference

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

## Key Rules & Patterns

Read only the reference guide(s) needed for your current task:

1. **Design Structure, Naming, Errors, Go Style & GoDoc** → Read [go-style-and-godoc.md](./references/go-style-and-godoc.md)
   - Start every non-generated `.go` file with `// Copyright (c) 2026 WhatLabs` + blank line.
   - Define a minimal, intentional exported API with zero unused symbols and zero `init()` side effects.
   - Follow Go 1.27+ idioms (`any`, `errors.AsType`, `reflect.TypeFor`, `new(expr)`, `sync.WaitGroup.Go`) while keeping `go fix -diff ./...` clean.
   - Write `doc.go` using `# Headings`, `[Symbol]` cross-links, and an indented Quick Start snippet.
   - Use compile-time build tags for platform-specific optimizations (no future unreleased Go version guards).

2. **Write Tests, Examples & Benchmarks** → Read [testing-and-benchmarks.md](./references/testing-and-benchmarks.md)
   - Write black-box tests in `<pkg>_test.go` (`package <pkg>_test`) with `t.Parallel()`, table-driven cases, and `got ... want ...` assertions using stdlib `testing`.
   - Target **≥ 90% coverage** (**100%** on core packages like `jsonx`, `mask`) by testing real public behaviors and removing unreachable dead code instead of adding white-box hacks.
   - Add `example_test.go` with concise `Example<Symbol>()` functions verified by `// Output:`.
   - Add `bench_test.go` using `b.ReportAllocs()`, `for b.Loop()`, package-level DCE sinks, `BenchmarkCompare`, and `BenchmarkParallel`.

3. **Write Package Docs & Runnable CLI Example** → Read [docs-and-examples.md](./references/docs-and-examples.md)
   - Author `<pkg>/docs/README.md` following the 10-section standard with an ASCII architecture diagram, error-handled snippets, Compatibility & Guarantees table, fresh benchmark measurements, and full-signature API Reference.
   - Author `<pkg>/docs/example/main.go` using the `main()` → `run() error` pattern with a `sections` table, self-contained `demo*()` functions returning wrapped `%w` errors, and zero ignored errors.

---

## Verification & Enforcement

Run the bundled 9-step verification script against the target package:

```bash
./.agents/skills/go-package/scripts/verify_package.sh <pkg>
MIN_COVERAGE=100 ./.agents/skills/go-package/scripts/verify_package.sh <core-pkg>
```

- For packages with architecture build tags (e.g., `jsonx`), explicitly test and lint non-native fallback architectures (`GOARCH=386`).
- Run `make ci` (or full repo checks) when changes touch shared packages or `go.mod`.
- Ensure zero leftover temporary files (`code_report/`).

---

## References & Helpers

- [Go Coding Style, Architecture & GoDoc](./references/go-style-and-godoc.md)
- [Testing, 100% Coverage, Examples & Benchmarks](./references/testing-and-benchmarks.md)
- [Package README & CLI Example Templates](./references/docs-and-examples.md)
- [9-Step Package Verifier Script](./scripts/verify_package.sh)

---

## Related Skills

- [go-naming](../go-naming/SKILL.md) — package, identifier, error, option, and test naming conventions
- [go-code-style](../go-code-style/SKILL.md) — guard clauses, clarity, declarations, parameter design, and file organization
- [go-testing](../go-testing/SKILL.md) — table-driven subtests, `testing/synctest`, fuzzing, coverage, and mocks
- [go-benchmark](../go-benchmark/SKILL.md) — `benchstat`, `pprof`, `trace`, compiler analysis, and CI regression gating
- [go-performance](../go-performance/SKILL.md) — allocation reduction, `sync.Pool`, CPU/inlining, and runtime tuning
- [go-concurrency](../go-concurrency/SKILL.md) — goroutine lifecycle, `sync` primitives, channels, and race prevention
- [go-context](../go-context/SKILL.md) — `context.Context` propagation, timeouts, and `WithoutCancel`
- [go-error-handling](../go-error-handling/SKILL.md) — sentinel/typed errors, `%w` wrapping, `errors.AsType`, and single-handling rule
- [go-security](../go-security/SKILL.md) — threat modeling, crypto, `os.Root`, PII/log safety, `gosec`, and `govulncheck`
- [go-documentation](../go-documentation/SKILL.md) — GoDoc comments, READMEs, changelogs, and `llms.txt`
- [go-troubleshooting](../go-troubleshooting/SKILL.md) — root-cause debugging, races, deadlocks, `pprof`, and `dlv`
- [git-workflow](../git-workflow/SKILL.md) — branch naming, Conventional Commits, and Pull Request workflow
