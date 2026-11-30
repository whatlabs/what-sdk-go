---
name: go-code-review
description: >-
  Structured Go code and Pull Request review workflow for what-sdk-go covering
  diff scoping, correctness, API compatibility, security and fail-closed
  boundaries, concurrency safety, performance regressions, test/coverage gaps,
  Go 1.27.4 idioms, and severity-ranked findings (P0/P1/P2). Use when reviewing
  a PR, auditing a branch diff before merge, or performing a pre-release code
  audit.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: workflow
---

# Go Code Review (`what-sdk-go`)

Review real diffs with full surrounding context — trace callers and data flow before flagging issues, prioritize correctness and security over style nits, and back every finding with concrete evidence.

---

## Quick Reference

### Severity Rubric

| Level | Meaning | Merge Action | Examples |
| :--- | :--- | :--- | :--- |
| **P0 (Blocker)** | Crash, data corruption, security vulnerability, race/deadlock, breaking API regression, or broken build/CI | **Must fix before merge** | Nil deref, fail-open PII leak, data race, missing `Body.Close()`, `// #nosec`, hand-edited `mocks/` |
| **P1 (High)** | Logic edge-case bug, unchecked error, goroutine/resource leak, coverage drop below gate, or unverified perf claim | **Fix before merge** | Ignored error, missing `rows.Err()`, O(n²) hot path, missing regression test, untested fallback arch |
| **P2 (Medium)** | Maintainability issue, outdated pre-Go-1.27 idiom, missing GoDoc contract, or subtle doc/code drift | **Fix now or follow up** | `errors.As` instead of `errors.AsType`, `gocyclo` near limit, stale README snippet |
| **Nit** | Minor naming or clarity polish (clearly prefixed `Nit:`) | Optional | Tighter helper name, slightly flatter guard clause |

### 6-Angle Review Pass
1. **Scope & Diff Hygiene**: Inspect full diff (`git diff master...HEAD`), verify no unintended files (`code_report/`, binaries, hand-edited `mocks/`), clean `go.mod` / `go.sum`, and valid copyright headers.
2. **Correctness & Error Handling**: Nil/empty/cyclic/UTF-8 boundaries, error wrapping (`%w`), single-handling rule (log OR return), buffer rollback on error, stdlib error parity.
3. **API & Compatibility**: Exported symbol discipline (no unused exports, no stutter), backward compatibility / breaking changes flagged with `!`, GoDoc concurrency and ownership contracts.
4. **Security & Privacy**: Trust boundaries, fail-closed redaction, `os.Root` / path safety, constant-time secret comparison, bounded reads/recursion, zero `// #nosec`, zero secrets/PII in logs or errors.
5. **Concurrency & Performance**: Goroutine exit paths, `ctx` propagation, `defer cancel()`, lock scope, `sync.Pool` caps, stack buffers, zero unproven `unsafe`, `benchstat` proof for `perf` PRs.
6. **Tests, Examples & Docs**: Black-box `package <pkg>_test`, `t.Parallel()`, `testing/synctest` for timing/concurrency, `GOARCH=386` fallback coverage, `for b.Loop()` + `b.ReportAllocs()`, accurate `docs/README.md` & `docs/example/main.go`.

---

## Key Rules & Patterns

### 1. Never Review Hunks in Isolation
- Read the full changed files and trace callers/implementations (prefer `gopls` references over raw grep) before reporting a finding.
- Check upstream validation, middleware, or caller guarantees so you do not report false positives — or downgrade them clearly to defense-in-depth (`P2`).
- Distinguish bugs introduced by the PR from pre-existing issues (flag pre-existing P0/P1 clearly as out-of-scope follow-ups).

### 2. High-Signal Finding Format
Every actionable finding MUST include:
1. **Severity + concise title** (`[P0] Unbounded decompression allows zip bomb`)
2. **Exact location** (`pkg/file.go:L42-L55`)
3. **Concrete failure scenario** (what input or interleaving triggers it and what breaks)
4. **Actionable fix** (short idiomatic Go 1.27.4 patch or exact command)

### 3. `what-sdk-go` Hard-Boundary Checks
- Every non-generated `.go` file starts with `// Copyright (c) 2026 WhatLabs` + blank line.
- Zero `// #nosec` directives; zero unjustified `//nolint`; zero hand-edited `*/mocks/*`.
- Zero unvetted third-party additions to `go.mod` (stdlib Go 1.27.4 first; Go team / major orgs only).
- Package coverage `>= 90%` (`100%` on core packages `jsonx`, `mask`), module total `>= 80%`, and `GOARCH=386` build/test/lint green on build-tagged packages.

---

## Verification & Enforcement

Run read-only verification before signing off a PR or branch:

```bash
# Inspect branch or PR diff
git log --oneline master..HEAD
git diff --stat master...HEAD
gh pr diff <pr-number>

# Run full read-only CI & security gates
make ci
GOARCH=386 go test -count=1 ./jsonx ./mask
GOARCH=386 golangci-lint run ./jsonx ./mask

# Per-package 9-step gate (or .agents self-audit when .agents/ changed)
./.agents/skills/go-package/scripts/verify_package.sh <pkg>
python3 ./.agents/scripts/verify_agent.py
```

---

## References & Helpers

- [PR & Code Review Checklist and Output Template](./references/checklist.md)

---

## Related Skills

- [go-package](../go-package/SKILL.md) — package layout, Go 1.27.4 idioms, coverage targets, and 9-step verifier
- [git-workflow](../git-workflow/SKILL.md) — branch naming, Conventional Commits, and Pull Request structure
- [go-security](../go-security/SKILL.md) — threat modeling, fail-closed checks, `gosec`, and `govulncheck`
- [go-concurrency](../go-concurrency/SKILL.md) — goroutine lifecycle, race/deadlock hazards, and `sync` safety
- [go-error-handling](../go-error-handling/SKILL.md) — error chains, `%w`, `errors.AsType`, and single-handling rule
- [go-testing](../go-testing/SKILL.md) — black-box tests, `testing/synctest`, fuzzing, and coverage gap analysis
- [go-benchmark](../go-benchmark/SKILL.md) — verifying `perf(<scope>):` claims with `benchstat` and `pprof`
- [go-troubleshooting](../go-troubleshooting/SKILL.md) — common Go bug red flags and root-cause debugging
