---
name: go-code-style
description: >-
  Go code style and clarity guidelines for what-sdk-go covering line breaking,
  variable declarations, slice/map initialization, composite literals, early
  returns, guard clauses, named boolean conditions, switch over if-else chains,
  function parameter design, value vs pointer arguments, file organization,
  string handling, and Go 1.27+ idioms. Use when writing or reviewing Go code
  for readability, maintainability, and simplicity.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Code Style (`what-sdk-go`)

Linters enforce formatting; this skill governs human-judgment clarity. Prefer simple, direct, low-nesting Go code that reads top-to-bottom without clever indirection.

---

## Quick Reference

| Area | Rule | Example |
| :--- | :--- | :--- |
| Line breaking | Break lines > ~120 chars at semantic boundaries; 4+ call args → one arg per line | Multi-line call with trailing comma |
| Declarations | `var` for zero-value init; `:=` for non-zero values | `var buf bytes.Buffer`, `name := "default"` |
| Slices & maps | Initialize maps before writes; preallocate when length is known; avoid speculative over-allocation | `make([]T, 0, len(in))`, `make(map[K]V, n)` |
| Struct literals | Always use named fields (never positional) | `User{Name: "Alice", Role: "admin"}` |
| Nesting | Return early on errors/edge cases; keep happy path unindented | Guard clauses first, happy path last |
| Redundant `else` | Drop `else` after `return`/`break`/`continue`; use default-then-override or `switch` | `level := Info; switch { ... }` |
| Complex `if` | Extract 3+ boolean operands into descriptive local variables | `isAllowed := isAdmin \|\| isOwner` |
| Loops | Prefer `for i := range n` and `for _, v := range items` | Range-over-int & range-over-slice |
| Parameters | Keep `<= 4` params (`ctx` first, inputs, destinations); group extra params into struct/options | `func New(opts ...Option) (*Masker, error)` |
| Strings | Use `strconv` / `strings.Builder` on hot paths; `%q` in error messages | `strconv.AppendInt`, `fmt.Errorf("%q: %w", ...)` |
| Generics | Prefer typed generics (`[T comparable]`) over `any` when concrete type works | `func Struct[T any](v T) T` |
| Visibility | Unexport aggressively; every exported symbol is a permanent API contract | Export only intentional public API |

---

## Key Rules & Patterns

### 1. Flat Control Flow & Guard Clauses
Handle invalid inputs and errors first so the normal execution path stays left-aligned and easy to scan:

```go
func parsePayload(data []byte) (*Record, error) {
	if len(data) == 0 {
		return nil, ErrEmptyInput
	}
	rec, err := decode(data)
	if err != nil {
		return nil, fmt.Errorf("decode payload: %w", err)
	}
	return rec, nil
}
```

### 2. Default-Then-Override & Named Booleans
```go
// Clean default-then-override (avoids noisy if/else-if/else chains)
level := LevelInfo
switch {
case cfg.Debug:
	level = LevelDebug
case cfg.Quiet:
	level = LevelWarn
}

// Extract multi-operand conditions into readable booleans
isAdmin := user.Role == RoleAdmin
isOwner := resource.OwnerID == user.ID
if isAdmin || isOwner || hasOverride(user) {
	allow()
}
```

### 3. File Organization & Value vs Pointer Arguments
- Order declarations predictably within a file: copyright header → package doc → imports → constants/sentinels → types → constructors → methods → unexported helpers.
- Pass small immutable types (`string`, `int`, `bool`, `time.Time`, small structs) by value; pass pointers when mutating, holding `sync` fields, avoiding large struct copies (~128+ bytes), or distinguishing `nil` from zero. See [details.md](./references/details.md).
- Avoid dot imports; never add `init()` side effects or blank-import side effects in library packages.

### 4. `what-sdk-go` Alignment
- **Complexity limit**: Keep every function's cyclomatic complexity `<= 15` (`gocyclo` in [`.golangci.yml`](../../../.golangci.yml)).
- **Stdlib `slices` & `maps` first**: Use Go's stdlib `slices`, `maps`, `strings`, and direct loops rather than adding utility libraries to `go.mod`.
- **Go 1.27+ idioms**: Prefer `any`, `for range n`, `new(expr)`, `reflect.TypeFor[T]()`, `errors.AsType[T]`, `sync.WaitGroup.Go`, and `gofmt -s` + `goimports -local github.com/whatlabs/what-sdk-go`.
- **Safe refactoring**: Use `gopls` rename when unexporting or renaming identifiers so interface contracts stay verified.

---

## Verification & Enforcement

```bash
# Format, organize imports, modernize, and lint
make fmt
make lint
make modernize-check

# Direct commands
gofmt -s -l .
goimports -local github.com/whatlabs/what-sdk-go -l .
golangci-lint run ./...
go fix -diff ./...
```

---

## References & Helpers

- [Control Flow, Complex Conditions & Value vs Pointer Parameters](./references/details.md)

---

## Related Skills

- [go-package](../go-package/SKILL.md) — `what-sdk-go` file headers, Go 1.27+ idioms, and package layout
- [go-naming](../go-naming/SKILL.md) — MixedCaps, acronyms, anti-stutter, and receiver naming
- [go-documentation](../go-documentation/SKILL.md) — GoDoc comments that explain intent without paraphrasing code
- [go-error-handling](../go-error-handling/SKILL.md) — clean guard-clause error wrapping and single-handling rule
- [go-performance](../go-performance/SKILL.md) — stack buffers, preallocation, and avoiding reflection in hot paths
