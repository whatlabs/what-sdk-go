# Commit & Pull Request Templates (`what-sdk-go`)

## Table of Contents

- [1. Commit Message Templates](#1-commit-message-templates)
- [2. Pull Request Template](#2-pull-request-template)
- [3. Quick Anti-Patterns to Avoid](#3-quick-anti-patterns-to-avoid)

## 1. Commit Message Templates

### Single-Focus Commit (Short)
```text
fix(jsonx): normalize goccy Token syntax errors to stdlib SyntaxError

Wrap goccyjson.Decoder.Token errors through wrapGoccyErr so callers
checking errors.AsType[*jsonx.SyntaxError] receive consistent stdlib
error types across both Sonic and goccy backends.
```

### Multi-Part Feature Commit
```text
feat(logger): add structured logger package and supporting utilities

Introduce the high-performance structured logger package along with its
minimal supporting file/path utilities:

- logger: sync and async structured logging, JSON & Console encoders
  (using jsonx.AppendMarshal), sensitive-field masking/omission via
  `log:"mask"` and `log:"omit"` struct tags, GoMock mocks, tests,
  benchmarks, docs, and runnable CLI example
- utils: traversal-safe file opening (OpenFileSecurely via os.Root) and
  module-relative caller path helpers (GetShortPath, FindModuleRoot)
- Docs & deps: update README.md, AGENTS.md, and go.mod/go.sum
```

### Breaking Change Commit
```text
refactor(logger)!: replace raw config map with typed Option builders

Simplify logger initialization and enforce compile-time type safety
across sync and async constructors.

BREAKING CHANGE: InitLogger now accepts ...Option instead of *Config.
Migrate existing callers using WithLevel, WithEncoding, and WithMaskKey.
```

## 2. Pull Request Template

### Title
```text
<type>(<scope>): <imperative summary <= 72 chars>
```

### Body
```markdown
## Summary
<1-2 sentence overview of what this PR delivers and why.>

- **`<pkg>/`**: <Key functional, architectural, or API changes.>
- **Tests & Benchmarks**: <Coverage achieved, edge cases, stdlib/backend parity.>
- **Docs**: <README, GoDoc, AGENTS.md, or CLI example updates.>

## Verification
- [x] `go mod tidy -diff` & `go mod verify`
- [x] `./.agents/skills/go-package/scripts/verify_package.sh <pkg>` (coverage: XX.X%)
- [x] `golangci-lint run ./...` (0 issues)
- [x] Cross-compile / fallback backend checks (if applicable)

## Breaking Changes
<!-- Delete this section if there are no breaking changes. -->
- None.
```

## 3. Quick Anti-Patterns to Avoid

| Anti-Pattern | Better Alternative |
| :--- | :--- |
| Branch `feat/logger-utils-fix` or `fix/bug1` | `feat/logger`, `fix/jsonx-goccy-token-error` |
| Commit `update code` / `improve jsonx` / `fix bug.` | `fix(jsonx): guard empty slice in UnmarshalString` |
| Commit/PR claiming changes not in `git diff` | Inspect `git diff --cached` / `git diff master...HEAD` first and match the exact diff |
| Commit `wip: temp changes` in PR | Squash/amend into a clean Conventional Commit |
| PR body copying `git diff --stat` blindly | Concise `## Summary` grouped by behavior + `## Verification` |
| Leaving unused deps in `go.mod` on a split branch | Run `go mod tidy` per branch so every commit passes CI |
