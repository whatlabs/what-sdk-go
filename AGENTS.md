# AGENTS.md — `what-sdk-go`

Module: `github.com/whatlabs/what-sdk-go` | Go version: see [`go.mod`](./go.mod) | Golden reference: [`jsonx/`](./jsonx)

---

## Repository Map

| Path | Role & Notes |
| :--- | :--- |
| [`jsonx/`](./jsonx) | High-performance `encoding/json`-compatible codec (`sonic` on `amd64`/`arm64`, `goccy/go-json` elsewhere). **Reference package for all standards.** |
| [`mask/`](./mask) | Zero-dependency PII masking, AES-GCM redaction, and recursive struct/map sanitization (`Struct[T]`, `Sanitize`). 100% stdlib, 100% coverage. |
| [`logger/`](./logger) | Structured sync/async logger with sensitive-field masking; depends on `jsonx` (`AppendMarshal`) and `utils`. |
| [`utils/`](./utils) | Minimal helper utilities supporting `logger` (`OpenFileSecurely`, `GetShortPath`, `FindModuleRoot`). |
| [`.agents/`](./.agents) | Workspace agent customizations: scoped [`rules/`](./.agents/rules), lifecycle [`hooks.json`](./.agents/hooks.json), 14 [`skills/`](./.agents/skills/README.md), and [`verify_agent.py`](./.agents/scripts/verify_agent.py). |
| [`Makefile`](./Makefile) | Standardized dev, lint, modernize, test, coverage, and CI workflows. |
| [`.golangci.yml`](./.golangci.yml) | Authoritative linter, formatter (`gofmt -s`, `goimports`), complexity (`gocyclo <= 15`), and modernization rules. |
| [`CONTRIBUTING.md`](./CONTRIBUTING.md) | Human-facing contributor guide and package checklist. |

---

## Skills (Read Before Package, Go, or Git Work)

Load the relevant workspace skill before starting work (see [`.agents/skills/README.md`](./.agents/skills/README.md) for the unified skill standard and precedence rules):

| Skill | When to Load |
| :--- | :--- |
| [`go-package`](./.agents/skills/go-package/SKILL.md) | Creating, refactoring, documenting, or verifying any package in `what-sdk-go` (uses [`jsonx/`](./jsonx) as golden reference). |
| [`go-code-review`](./.agents/skills/go-code-review/SKILL.md) | Reviewing a PR or branch diff before merge (correctness, API compatibility, security, concurrency, perf, tests, P0/P1/P2 findings). |
| [`git-workflow`](./.agents/skills/git-workflow/SKILL.md) | Creating/renaming branches, drafting Conventional Commits (review before commit), or opening Pull Requests via `gh`. |
| [`go-naming`](./.agents/skills/go-naming/SKILL.md) | Naming packages, files, exported/unexported identifiers, interfaces, constructors, options, enums, errors, or tests. |
| [`go-code-style`](./.agents/skills/go-code-style/SKILL.md) | Writing/reviewing Go code for clarity: guard clauses, line breaking, declarations, parameter design, and value vs pointer args. |
| [`go-testing`](./.agents/skills/go-testing/SKILL.md) | Writing/reviewing black-box table-driven tests, `testing/synctest`, fuzzers, GoDoc examples, coverage gaps, or mocks. |
| [`go-benchmark`](./.agents/skills/go-benchmark/SKILL.md) | Writing/running `for b.Loop()` benchmarks, `benchstat` comparisons, `pprof`/`trace` profiling, or compiler escape analysis. |
| [`go-performance`](./.agents/skills/go-performance/SKILL.md) | Optimizing profiled bottlenecks: allocations, `sync.Pool`, CPU/inlining, I/O transport pooling, GC/PGO tuning, and caching. |
| [`go-concurrency`](./.agents/skills/go-concurrency/SKILL.md) | Designing goroutine lifecycles, channels/`select`, `sync` primitives, atomics, `wg.Go`, `errgroup`, and bounded pipelines. |
| [`go-context`](./.agents/skills/go-context/SKILL.md) | Propagating `context.Context`, deadlines, cancellation, typed value keys, `AfterFunc`, and `WithoutCancel`. |
| [`go-error-handling`](./.agents/skills/go-error-handling/SKILL.md) | Designing sentinel/typed errors, `%w` wrapping, `errors.Is`/`errors.AsType`/`errors.Join`, panic boundaries, or boundary logging. |
| [`go-security`](./.agents/skills/go-security/SKILL.md) | Auditing or writing security-sensitive code (crypto, secrets, file/network I/O, PII redaction, injection, STRIDE/DREAD, `gosec`). |
| [`go-documentation`](./.agents/skills/go-documentation/SKILL.md) | Writing/reviewing GoDoc comments, `Example` tests, package/root READMEs, `CONTRIBUTING`, `CHANGELOG`, or `llms.txt`. |
| [`go-troubleshooting`](./.agents/skills/go-troubleshooting/SKILL.md) | Debugging crashes, panics, races, deadlocks, goroutine leaks, flaky tests, `pprof`, `dlv`, `GODEBUG`, or build issues. |

Do not duplicate skill procedures here; treat the skills, [`jsonx/`](./jsonx), and [`.golangci.yml`](./.golangci.yml) as the single sources of truth.

---

## Hard Boundaries

### Always
- Start every non-generated `.go` file with `// Copyright (c) 2026 WhatLabs` followed by a blank line.
- Keep package layouts lean (`doc.go`, `<pkg>.go`, `<pkg>_test.go`, `example_test.go`, `bench_test.go`, `docs/README.md`, `docs/example/main.go`) and write black-box tests (`package <pkg>_test`).
- Target `≥ 90%` statement coverage per package (`100%` on core packages like `jsonx`) and never drop total module coverage below `80%`.
- Verify changes before reporting completion.

### Never
- Never hand-edit generated files (`// Code generated ... DO NOT EDIT.`, e.g., `logger/mocks/*`) — regenerate via `go generate` / `make generate`.
- Never remove upstream copyright attribution in [`LICENSE`](./LICENSE).
- Never add third-party dependencies to [`go.mod`](./go.mod) without clear justification.
- Never add unused exported symbols, dead code, `init()` side effects, or unreleased future Go version build tags.
- Never use `// #nosec` suppressions — fix the underlying security or `unsafe` issue cleanly instead; never add `//nolint` without an inline justification, and never weaken linter or coverage gates.
- Never commit or push unless explicitly requested, and never leave temporary `code_report/` files behind.

---

## Verification & Environment Notes

```bash
# With Makefile:
make pre-push       # Auto-fix (deps, modernize, lint-fix, fmt) + full CI gate
make ci             # Full read-only CI pipeline (includes agents-check)
make check          # Fast read-only pre-commit checks
make agents-check   # Verify .agents/ rules, hooks, skills, links, and docs

# Without Makefile (per-package 9-step gate):
./.agents/skills/go-package/scripts/verify_package.sh <pkg>
```

- **Locale safety**: Always prefix floating-point `awk` commands with `LC_ALL=C` (non-US locales use decimal commas).
- **Build-tagged backends**: Explicitly test and lint non-native fallbacks (e.g., `GOARCH=386 go test ./jsonx` and `GOARCH=386 golangci-lint run ./jsonx`).
- **Benchmark modernization**: Run `gopls check -severity=hint` alongside `go fix -diff ./...` so `bloop` (`for b.Loop()`) hints are caught.
