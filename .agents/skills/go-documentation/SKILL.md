---
name: go-documentation
description: >-
  Go documentation standards for what-sdk-go covering GoDoc package and symbol
  comments (Go 1.19+ doc comment syntax), executable Example tests, package and
  root READMEs, CONTRIBUTING, CHANGELOG, llms.txt, and CLI/library docs. Use
  when writing or reviewing doc comments, package READMEs, runnable examples,
  changelogs, or developer guides.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Documentation Standards (`what-sdk-go`)

Treat documentation as a first-class engineering deliverable — concise, accurate, example-driven, and written for both human callers and AI agents.

---

## Quick Reference

### Writing Principles
- **Concision**: Say it in the fewest clear words — zero filler transitions or marketing fluff (`seamlessly`, `enterprise-grade`, `robust`).
- **Intent over paraphrase**: Code shows *what* happens; docs explain *why* it exists, *when* to use it, *what constraints* apply, and *what errors/guarantees* hold.
- **No invented context**: Document only verified behavior and measured benchmarks — never speculate or invent numbers.
- **Preserve obligation words**: Keep `MUST`, `SHOULD`, and `MAY` distinctions intact when editing.

### Documentation Deliverables

| Artifact | Purpose | Location in `what-sdk-go` |
| :--- | :--- | :--- |
| Package GoDoc | Architecture, compatibility, `[Symbol]` cross-links, Quick Start | `<pkg>/doc.go` |
| Exported symbol comments | Contract, error behavior, concurrency/ownership guarantees | `<pkg>/*.go` |
| Executable examples | Verified `Example<Symbol>` tests with `// Output:` | `<pkg>/example_test.go` |
| Package README | 10-section user guide, ASCII architecture, benchmarks, API reference | `<pkg>/docs/README.md` |
| Runnable CLI showcase | Self-contained `main()` → `run() error` demo | `<pkg>/docs/example/main.go` |
| Repository docs | Overview, contributor checklist, agent map | `README.md`, `CONTRIBUTING.md`, `AGENTS.md` |

---

## Key Rules & Patterns

### 1. Package & Symbol GoDoc (Go 1.19+ Comment Spec)
- Every exported package MUST have a `// Package <pkg> provides ...` comment in `doc.go`, separated from the copyright header by a blank line.
- Use `# Headings`, `[Symbol]` / `[encoding/json]` doc links, bullet lists, and tab-indented code blocks.
- Start every exported symbol comment with its exact name (`// Marshal returns ...`) and state error/safety semantics concisely instead of restating the signature.

```go
// Encrypt encrypts plaintext with AES-GCM using a 16-, 24-, or 32-byte key and
// returns standard base64(nonce || ciphertext). Use [Decrypt] to recover plaintext.
func Encrypt(plaintext, key string) (string, error)
```

### 2. Package README & Runnable Examples
- Every code snippet in `docs/README.md` MUST handle errors properly (no `_ = ...` or unchecked type assertions).
- Every benchmark table MUST state OS/arch, CPU, Go version, and an exact reproducible `go test -bench=...` command.
- Keep all relative file and anchor links verified (zero broken links) and pass `misspell -error`.

### 3. `what-sdk-go` Alignment
- Follow the exact 10-section `<pkg>/docs/README.md` layout and `main()` → `run() error` CLI example standard defined in [go-package](../go-package/SKILL.md) and [docs-and-examples.md](../go-package/references/docs-and-examples.md).
- Keep root [`README.md`](../../../README.md) and [`AGENTS.md`](../../../AGENTS.md) synchronized with the packages actually present on the current branch.
- Use [resources/templates/](./resources/templates/) as copy-paste starting templates when initializing standalone repo docs (`README.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, `llms.txt`).

---

## Verification & Enforcement

```bash
# Preview GoDoc rendering locally
go doc -all ./<pkg>

# Verify executable GoDoc examples & runnable CLI demo
go test -v -run '^Example' ./<pkg>
go run ./<pkg>/docs/example

# Spell check & lint exported doc comments (revive exported)
misspell -error README.md AGENTS.md CONTRIBUTING.md <pkg>/docs/README.md
golangci-lint run ./<pkg>/...
```

---

## References & Helpers

- [GoDoc & Code Comments (Packages, Symbols, Interfaces, `Deprecated:`)](./references/code-comments.md)
- [Library Documentation (pkg.go.dev, Examples, `llms.txt`)](./references/library.md)
- [Project Documentation (README, CONTRIBUTING, CHANGELOG, Delivery)](./references/project-docs.md)
- [Application & CLI Documentation](./references/application.md)
- Templates: [README.md](./resources/templates/README.md), [CONTRIBUTING.md](./resources/templates/CONTRIBUTING.md), [CHANGELOG.md](./resources/templates/CHANGELOG.md), [llms.txt](./resources/templates/llms.txt)

---

## Related Skills

- [go-package](../go-package/SKILL.md) — `what-sdk-go` 10-section README standard, CLI example pattern, and verifier script
- [go-naming](../go-naming/SKILL.md) — clear naming that minimizes redundant comments
- [go-testing](../go-testing/SKILL.md) — writing and verifying `Example<Symbol>` tests
- [git-workflow](../git-workflow/SKILL.md) — Conventional Commits and Pull Request documentation
