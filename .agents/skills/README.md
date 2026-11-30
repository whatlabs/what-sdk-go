# Workspace Skills (`what-sdk-go`)

All workspace agent skills for `what-sdk-go` live directly under `.agents/skills/<domain>-<topic>/` (flat single-level layout for universal auto-discovery), target **Go 1.27.4**, prioritize the **Go standard library and vetted major-organization libraries**, and follow one unified format standard.

---

## Skill Catalog

| Skill | Category | Focus |
| :--- | :--- | :--- |
| [`git-workflow`](./git-workflow/SKILL.md) | Workflow | Branch naming, Conventional Commits 1.0.0, and `gh` Pull Request authoring. |
| [`go-benchmark`](./go-benchmark/SKILL.md) | Go Engineering | `for b.Loop()`, DCE sinks, allocation tracking, `benchstat`, `pprof`, `go tool trace`, and compiler escape/inlining analysis. |
| [`go-code-review`](./go-code-review/SKILL.md) | Workflow | Severity-ranked PR & diff review covering correctness, API compatibility, security, concurrency, performance, tests, and docs. |
| [`go-code-style`](./go-code-style/SKILL.md) | Go Engineering | Code clarity, line breaking, guard clauses, declarations, parameter design, value vs pointer args, and file organization. |
| [`go-concurrency`](./go-concurrency/SKILL.md) | Go Engineering | Goroutine lifecycle, channels/`select`, `sync` primitives, atomics, `wg.Go`, `errgroup`, `singleflight`, and bounded pipelines. |
| [`go-context`](./go-context/SKILL.md) | Go Engineering | `context.Context` propagation, cancellation, deadlines, typed value keys, `AfterFunc`, and `WithoutCancel`. |
| [`go-documentation`](./go-documentation/SKILL.md) | Go Engineering | GoDoc comments, executable `Example` tests, package/root READMEs, `CONTRIBUTING`, `CHANGELOG`, and `llms.txt`. |
| [`go-error-handling`](./go-error-handling/SKILL.md) | Go Engineering | Sentinel vs typed errors, `%w` wrapping, `errors.Is`/`errors.AsType`/`errors.Join`, single-handling rule, and boundary logging. |
| [`go-naming`](./go-naming/SKILL.md) | Go Engineering | Package, file, identifier, acronym, receiver, constructor, option, enum, error, and test naming conventions. |
| [`go-package`](./go-package/SKILL.md) | Workflow | Package layout, Go 1.27.4 idioms, GoDoc, README, CLI example, and 9-step verifier (`verify_package.sh`). |
| [`go-performance`](./go-performance/SKILL.md) | Go Engineering | Bottleneck-driven optimization patterns: allocations, `sync.Pool`, CPU/inlining, I/O pooling, GC/PGO tuning, and caching. |
| [`go-security`](./go-security/SKILL.md) | Go Engineering | Vulnerability prevention, cryptography, `os.Root`, PII/log safety, STRIDE/DREAD threat modeling, `gosec`, and `govulncheck`. |
| [`go-testing`](./go-testing/SKILL.md) | Go Engineering | Black-box API tests, table-driven subtests, `t.Parallel()`, `testing/synctest`, fuzzing, coverage, GoDoc examples, and mocks. |
| [`go-troubleshooting`](./go-troubleshooting/SKILL.md) | Go Engineering | Systematic debugging, root-cause investigation, common Go bugs, races/deadlocks, `pprof`, `dlv`, `GODEBUG`, and prod incidents. |

---

## Precedence Hierarchy

When two guidelines overlap, higher priority wins:

1. **[`AGENTS.md`](../../AGENTS.md)**, **[`.agents/rules/`](../rules)** & **[`.agents/hooks.json`](../hooks.json)** — hard repository boundaries, file-scoped guardrails, and deterministic tool hooks (copyright headers, generated file protection, zero `#nosec`, dependency policy).
2. **Workflow skills** (`go-package`, `go-code-review`, `git-workflow`) — `what-sdk-go` package layouts, coverage gates, PR review workflow, and commit/PR standards.
3. **Go engineering skills** (`go-naming`, `go-code-style`, `go-testing`, `go-benchmark`, `go-performance`, `go-concurrency`, `go-context`, `go-error-handling`, `go-security`, `go-documentation`, `go-troubleshooting`) — deep Go 1.27.4 engineering standards.

---

## Dependency Policy (Stdlib & Major Organizations Only)

Every skill and reference in `what-sdk-go` enforces strict dependency discipline:

1. **Go 1.27.4 Standard Library first**: Prefer stdlib packages (`errors`, `testing`, `testing/synctest`, `net/http/httptest`, `os.Root`, `crypto/aes` GCM, `crypto/rand`, `math/rand/v2`, `net/netip`, `slices`, `maps`, `iter`, `log/slog`, `runtime/pprof`, `runtime/trace`, `runtime/metrics`, `expvar`, `sync`, `sync/atomic`) whenever stdlib solves the problem cleanly.
2. **Official Go team (`golang.org/x/*`) & vetted major organizations / CNCF**: Only reach outside stdlib for battle-tested packages from the Go team or major organizations (`golang.org/x/sync`, `golang.org/x/crypto`, `golang.org/x/time`, `golang.org/x/perf/cmd/benchstat`, `golang.org/x/vuln/cmd/govulncheck`, `golang.org/x/tools`, `go.uber.org/mock`, `github.com/prometheus/client_golang`, `go.opentelemetry.io/otel`, `github.com/bytedance/sonic`, `github.com/golangci/golangci-lint`, `github.com/securego/gosec`, `github.com/go-delve/delve`, `github.com/grafana/pyroscope-go`, `github.com/hashicorp/golang-lru`, `github.com/elastic/go-freelru`).
3. **No personal/hobby or archived dependencies**: Never recommend unmaintained or single-author hobby packages, and never add developer CLIs (`benchstat`, `gosec`, `govulncheck`, `golangci-lint`, `dlv`) to `go.mod` — install them into `GOBIN` via `make tools-install`.

---

## Go 1.27.4 Baseline Best Practices

All skills assume **Go `1.27.4`** (see [`go.mod`](../../go.mod)) and apply modern Go idioms consistently:

| Feature / Idiom | Since | Standard Usage in `what-sdk-go` |
| :--- | :---: | :--- |
| `any`, `slices`, `maps`, `min`/`max`, `for i := range n`, `math/rand/v2` | Go 1.18–1.22 | Replace `interface{}`, manual sort/clone loops, 3-clause counting loops, and v1 `math/rand` |
| `for b.Loop()`, `os.Root`, `t.Context()`, `omitzero`, `strings.SplitSeq` | Go 1.24 | Benchmark loops, traversal-safe file access, test contexts, zero-value JSON omission, zero-alloc split iterators |
| `wg.Go(fn)`, `testing/synctest`, `runtime/trace.FlightRecorder`, container `GOMAXPROCS` | Go 1.25 | Race-free `WaitGroup`, deterministic concurrency tests, flight-recorder traces, built-in cgroup CPU quota detection |
| `errors.AsType[T](err)`, `new(expr)`, `t.ArtifactDir()`, Green Tea GC, `go fix` | Go 1.26 | Type-safe error unwrapping, inline pointer literals, clean test artifact dirs, automated modernizers |
| `synctest.Sleep(d)`, `httptest.NewTestServer(t, h)`, `goroutineleak` profile GA, size-specialized allocator, `stdversion` vet | Go 1.27 | Instant synthetic sleeps, fake-network HTTP server in `synctest`, built-in leak profiling, automatic API version checks |

> **IDE compatibility note:** Go 1.27 `go fix` enables `embedlit` for promoted embedded struct literals; prefer initializing embedded struct variables explicitly (`base := baseType{...}; outer{baseType: base}`) so both `go fix -diff ./...` and older IDE parsers stay green.

---

## Unified Skill Authoring Standard

### Naming & Directory Layout

Use a flat `<domain>-<topic>` folder directly under `.agents/skills/` (auto-discovery scans one level deep: `.agents/skills/*/SKILL.md`):

```text
.agents/skills/<domain>-<topic>/
├── SKILL.md          # Required: standardized YAML frontmatter + concise overview (~90–130 lines)
├── references/       # Focused deep-dive guides loaded progressively on demand
├── resources/        # Optional: reusable templates or static assets
└── scripts/          # Optional: executable helper or verification scripts
```

### Standard YAML Frontmatter (`SKILL.md`)

```yaml
---
name: <domain>-<topic>
description: >-
  <Concise third-person description of what the skill covers and when to activate.>
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: <workflow | go-engineering>
---
```

### Standard `SKILL.md` Section Order

1. `# <Skill Title> (`what-sdk-go`)` + concise scope summary
2. `## Quick Reference` — scannable rules table or numbered checklist
3. `## Key Rules & Patterns` — concise high-signal patterns aligned to `what-sdk-go` & Go 1.27.4
4. `## Verification & Enforcement` — concrete CLI commands and linters
5. `## References & Helpers` — relative links to `./references/*.md` (and `./resources/*`, `./scripts/*`)
6. `## Related Skills` — relative links to peer skills (`../<skill>/SKILL.md`), zero dead links

### Standard `references/*.md` Format

1. `# <Topic Title>` (H1) + optional 1-line scope or cross-reference note (`See ...`, no `→ See`)
2. `## Table of Contents` — required for every reference file with 2+ `##` sections, using exact GFM heading anchors
3. `## <Section>` blocks separated by single blank lines (no stray `---` horizontal rules)
4. Every file in `references/`, `resources/`, or `scripts/` MUST be linked from its parent `SKILL.md` (zero orphans)
5. Zero trailing whitespace, single trailing newline, zero `// #nosec` suppressions, and zero unvetted third-party libraries

### Self-Verification

Run the bundled auditor after adding or editing any rule, hook, skill, or reference:

```bash
python3 ./.agents/scripts/verify_agent.py
```
