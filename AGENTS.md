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
| [`.agent/`](./.agent) | Workspace agent skills and automated package verification scripts. |
| [`Makefile`](./Makefile) | Standardized dev, lint, modernize, test, coverage, and CI workflows. |
| [`.golangci.yml`](./.golangci.yml) | Authoritative linter, formatter (`gofmt -s`, `goimports`), complexity (`gocyclo <= 15`), and modernization rules. |
| [`CONTRIBUTING.md`](./CONTRIBUTING.md) | Human-facing contributor guide and package checklist. |

---

## Skills (Read Before Package or Git Work)

Load the relevant workspace skill before starting work:

- [`.agent/skills/go-package-standard/SKILL.md`](./.agent/skills/go-package-standard/SKILL.md) — creating, refactoring, testing, benchmarking, or documenting any Go package (uses [`jsonx/`](./jsonx) as golden reference).
- [`.agent/skills/git-workflow-standard/SKILL.md`](./.agent/skills/git-workflow-standard/SKILL.md) — branch naming, Conventional Commit messages (review before commit), and Pull Request creation.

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
make pre-push   # Auto-fix (deps, modernize, lint-fix, fmt) + full CI gate
make ci         # Full read-only CI pipeline
make check      # Fast read-only pre-commit checks

# Without Makefile (per-package 9-step gate):
./.agent/skills/go-package-standard/scripts/verify_package.sh <pkg>
```

- **Locale safety**: Always prefix floating-point `awk` commands with `LC_ALL=C` (non-US locales use decimal commas).
- **Build-tagged backends**: Explicitly test and lint non-native fallbacks (e.g., `GOARCH=386 go test ./jsonx` and `GOARCH=386 golangci-lint run ./jsonx`).
- **Benchmark modernization**: Run `gopls check -severity=hint` alongside `go fix -diff ./...` so `bloop` (`for b.Loop()`) hints are caught.
