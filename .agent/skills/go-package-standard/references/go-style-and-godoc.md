# Go Coding Style, Architecture & GoDoc Standard

Reference files: [`jsonx/doc.go`](../../../../jsonx/doc.go), [`jsonx/jsonx.go`](../../../../jsonx/jsonx.go), [`jsonx/sonic.go`](../../../../jsonx/sonic.go), [`jsonx/goccy.go`](../../../../jsonx/goccy.go).

---

## 1. Copyright Header & File Hygiene

Every non-generated `.go` file MUST start with:

```go
// Copyright (c) 2026 WhatLabs

package mypkg
```

- Always leave a **blank line** after the copyright header so `go doc` / `pkg.go.dev` does not attach it to the package comment or build constraint.
- Build tags go on line 3 with a blank line before `package`:
  ```go
  // Copyright (c) 2026 WhatLabs

  //go:build amd64 || arm64

  package mypkg
  ```
- Format every file with `gofmt -s` and `goimports -local github.com/whatlabs/what-sdk-go` (3 import groups: stdlib, third-party, local module).

---

## 2. Go 1.27+ Modern Idioms

| Avoid | Prefer | Reason |
| :--- | :--- | :--- |
| `interface{}` | `any` | Modern Go (`modernize`) |
| `var e *MyErr; errors.As(err, &e)` | `e, ok := errors.AsType[*MyErr](err)` | Type-safe Go 1.26+ stdlib (`modernize`) |
| `err == io.EOF` or `switch err.(type)` | `errors.Is(err, io.EOF)` / `errors.AsType` | Handles wrapped errors (`errorlint`) |
| `reflect.TypeOf((*T)(nil)).Elem()` | `reflect.TypeFor[T]()` | Zero-alloc generic stdlib (`modernize`) |
| `v := "hi"; ptr := &v` | `new("hi")` | Modern pointer expression (`modernize`) |
| `for i := 0; i < n; i++` | `for i := range n` | Range-over-int (`modernize`) |
| `wg.Add(1); go func() { defer wg.Done(); ... }()` | `wg.Go(func() { ... })` | Safe Go 1.25+ WaitGroup (`modernize`) |
| `len(s) > 0` / `len(s) == 0` | `s != ""` / `s == ""` | Clean string check (`gocritic`) |
| `fmt.Errorf("...: %v", err)` | `fmt.Errorf("...: %w", err)` | Preserves error chain (`errorlint`) |

---

## 3. Package & API Design Principles

### Keep Exports Lean & Intentional
- Every exported type, interface, function, and constant must have a clear purpose and real test coverage. Do not export speculative helpers or unused stdlib aliases.
- If replacing or accelerating a stdlib package (like `jsonx` → `encoding/json`):
  - Alias standard types and error types (`type Number = json.Number`) so callers can migrate by swapping imports and keep `errors.As` / `errors.AsType` working seamlessly.
  - Guarantee **output parity** and **error type parity** with stdlib on the cold error path (`if err != nil { return wrapErr(err) }`) so the happy path pays zero normalization cost.
  - Avoid referencing brand-new struct fields that break IDEs indexing older Go versions unless strictly necessary.

### Compile-Time Dispatch & Zero `init()` Overhead
- Prefer compile-time build tags over `init()` function-pointer wiring when selecting platform backends:
  - Positive tag: `//go:build amd64 || arm64`
  - Complementary tag: `//go:build !amd64 && !arm64`
- Do **not** hardcode unreleased future Go version constraints (e.g., `!go1.28`) unless explicitly required to fix a real compile error on a released Go version.
- Never run work, logging, or global mutation inside `init()`.

### Performance & Safety Patterns
- **Object & buffer pooling (`sync.Pool`)**:
  - Always `Reset()` before reuse and before returning to the pool (avoid retaining references to caller strings/slices).
  - Cap pooled buffer capacity (e.g., `const maxPooledBufCap = 64 * 1024`) so oversized requests do not pin large heap buffers forever.
- **Buffer rollback on error**: Functions like `AppendMarshal(dst, v)` must capture `origLen := len(dst)` and return `dst[:origLen]` on failure.
- **Input mutation safety**: `Unmarshal([]byte, v)` must not leave decoded strings aliasing a mutable caller `[]byte`.
- **Zero-copy `unsafe` helpers**:
  - Restrict `unsafe.Slice(unsafe.StringData(s), len(s))` / `unsafe.String(unsafe.SliceData(b), len(b))` to small, unexported helpers with clear safety invariants.
  - Always annotate with a justified `// #nosec G103 -- <why safe>` comment so standalone `gosec` passes.
- **Eliminate dead defensive branches**: Prefer O(1) lookup tables or single-exit defaults (`var kind string; if ... { kind = ... }; return kind`) over unreachable `switch`/`default` fallbacks.
- **Complexity limit**: Keep every function's cyclomatic complexity `<= 15` (`gocyclo`).

---

## 4. GoDoc (`doc.go` & Symbol Comments)

Follow Go's [Doc Comment Specification](https://go.dev/doc/comment):

```go
// Copyright (c) 2026 WhatLabs

// Package <pkg> provides <concise one-sentence summary>.
//
// # Architecture
//
// Explain key design choices, concurrency guarantees, and backend selection.
//
//   - Bullet item 1
//   - Bullet item 2
//
// # Compatibility
//
// State compatibility guarantees, error types, and safety contracts.
// Reference exported symbols and stdlib packages using [Symbol] and [encoding/json].
//
// # Quick Start
//
//	val, err := <pkg>.DoWork(input)
//	if err != nil {
//		log.Fatal(err)
//	}
package <pkg>
```

### Symbol Comment Rules
- Every exported identifier must have a doc comment beginning with its exact name (`// Marshal returns ...`).
- Keep symbol comments to 1–2 crisp sentences focusing on contract, behavior on error, and ownership/safety guarantees.
- Use `// #nosec` / `//nolint:<linter> // reason` sparingly and never leave stale directives (`nolintlint`).
