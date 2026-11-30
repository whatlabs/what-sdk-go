---
trigger: glob
globs: "**/*.go"
description: Hard coding, Go 1.27.4 idiom, testing, and security guardrails for Go source files in what-sdk-go.
---

# Go Source & Test Rules (`what-sdk-go`)

Apply these rules whenever creating, editing, or reviewing any `.go` file in `what-sdk-go`:

## File Headers & Generated Files
- Start every non-generated `.go` file (including build-tagged and test files) with `// Copyright (c) 2026 WhatLabs` followed by a blank line.
- Never hand-edit generated files (`// Code generated ... DO NOT EDIT.`, e.g., `*/mocks/*`) — regenerate via `go generate ./...` or `make generate`.

## Go 1.27.4 Idioms & Code Quality
- Keep functions flat and readable with cyclomatic complexity `<= 15` (`gocyclo` in `.golangci.yml`).
- Prefer Go 1.27.4 standard library idioms: `any`, `slices`, `maps`, `min`/`max`, `for i := range n`, `math/rand/v2`, `os.Root`, `t.Context()`, `t.ArtifactDir()`, `wg.Go(...)`, `errors.AsType[T]`, `new(expr)`, `synctest.Sleep`, and `httptest.NewTestServer(t, h)`.
- Keep embedded struct literal initializers IDE-safe (assign embedded base struct to a local variable before composing) while passing `go fix -diff ./...`.
- Format with `gofmt -s` and `goimports -local github.com/whatlabs/what-sdk-go`.
- Never add unused exported symbols, dead code, `init()` side effects, or unreleased future Go version build tags.

## Security & Error Handling
- Never use `// #nosec` suppressions — fix the underlying security, casting, or `unsafe` issue cleanly.
- Never add `//nolint` without a specific linter name and inline justification.
- Check every returned error; wrap internal errors with `fmt.Errorf("<op>: %w", err)` and obey the single-handling rule (log OR return, never both).
- Never use `math/rand` for cryptographic secrets/nonces; use `crypto/rand`, `crypto/aes` GCM, and `crypto/subtle.ConstantTimeCompare`.

## Testing & Benchmarks
- Write black-box tests in `package <pkg>_test` using stdlib `testing` with `t.Parallel()`, table-driven subtests, and `got ... want ...` failure messages.
- Target `>= 90%` statement coverage per package (`100%` on core packages like `jsonx`, `mask`) and never drop module coverage below `80%`.
- In `bench_test.go`, always call `b.ReportAllocs()`, use `for b.Loop()` (never legacy `b.N`), and assign outputs to package-level DCE sinks.
- Explicitly test and lint non-native fallback build tags (e.g., `GOARCH=386 go test ./jsonx`).
