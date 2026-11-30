---
name: go-naming
description: >-
  Go naming conventions for what-sdk-go covering packages, files, exported and
  unexported identifiers, acronyms, receivers, getters/setters, constructors,
  functional options, interfaces, constants, enums, sentinel and typed errors,
  and test/subtest naming. Use when designing new APIs, reviewing or
  refactoring identifiers, or enforcing MixedCaps and anti-stutter standards.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Naming Conventions (`what-sdk-go`)

Clear, concise, idiomatic Go naming standards built for readable call sites, zero package stuttering, and consistent tooling behavior across `what-sdk-go`.

---

## Quick Reference

| Element | Convention | Example |
| :--- | :--- | :--- |
| Package | lowercase, single word, singular (`_test` for black-box tests) | `jsonx`, `mask`, `logger`, `mask_test` |
| File | lowercase, underscores allowed; platform/purpose suffixes | `mask_test.go`, `sonic.go`, `example_test.go` |
| Exported symbol | `UpperCamelCase` | `Marshal`, `HTTPClient`, `HasSensitiveFields` |
| Unexported symbol | `lowerCamelCase` | `parseRuleSpec`, `maxPooledBufCap` |
| Interface | action/role noun or method + `-er` | `Encoder`, `Redactor`, `Reader` |
| Struct | concise `MixedCaps` noun | `Masker`, `Logger`, `Buffer` |
| Constant | `MixedCaps` (never `ALL_CAPS`) | `DefaultMaxDepth`, `RulePhone` |
| Enum (`iota`) | type prefix; explicit zero-value unknown/none sentinel | `LevelUnknown`, `actionNone` at `0` |
| Constructor | `New` (single primary type) or `New<Type>` (multiple types) | `mask.New`, `jsonx.NewEncoder` |
| Functional option | `With<Setting>` returning `Option` | `WithKey`, `WithMaxDepth` |
| Getter / Setter | omit `Get` on getters; use `Set` on mutators | `Level()`, `SetLevel(l)` |
| Boolean | `is`/`has`/`can` prefix on predicates and state fields | `isReady`, `HasSensitiveFields()` |
| Receiver | 1–2 lowercase letters, identical on all methods of a type | `func (m *Masker)`, `func (e *Encoder)` |
| Acronym | all caps or all lower | `URL`, `IBAN`, `HTTPServer`, `jsonTag` |
| Sentinel error | `Err<Condition>`, lowercase `"<pkg>: ..."` message | `ErrInvalidKey` (`"mask: invalid encryption key"`) |
| Typed error | `<Condition>Error` struct suffix | `SyntaxError`, `UnmarshalTypeError` |
| Variant suffixes | `Context` / `WithContext`, `Must` prefix (panics), `f` (format) | `MustParse`, `Errorf`, `QueryContext` |
| Test & subtests | `Test<Symbol>` / `Test<Symbol>_<Scenario>`, lowercase subtest names | `TestEmail`, `"quoted local part"` |
| Test fields | `in` / `got` / `want` | `if got != tt.want` |

---

## Key Rules & Patterns

### 1. MixedCaps & Acronyms
All Go identifiers MUST use `MixedCaps` / `mixedCaps`. Never use `snake_case`, `ALL_CAPS`, or Hungarian prefixes outside test scenario names (`TestStruct_MaxDepth`), generated code, or OS/cgo bindings. Keep initialisms uniform in case (`ID`, `URL`, `IP`, `MAC`, `IBAN`, `DOB`, `SSN`, `JSON`, `HTTP`):

```go
// Good
type HTTPClient struct {
	userID  string
	baseURL string
}

// Bad
type HttpClient struct {
	user_id  string
	BASE_URL string
}
```

### 2. Avoid Stuttering
Call sites always carry the package qualifier (`mask.New`, `jsonx.Decoder`). Omit the package name from exported types, constructors, and options:

```go
// Good
mask.New()           // not mask.NewMasker()
mask.Option          // not mask.MaskerOption
jsonx.Encoder        // not jsonx.JSONEncoder
```

### 3. Predictable API Contracts
- **Zero-value enum sentinel**: Reserve `iota == 0` for an explicit `Unknown` / `None` value so an uninitialized struct never masquerades as a valid business state.
- **No `Get` prefix on getters**: Write `cfg.Timeout()`, not `cfg.GetTimeout()`. Keep `Is` / `Has` / `Can` on boolean predicates (`m.HasSensitiveFields(t)`).
- **Error string formatting**: Always lowercase (including acronyms: `"invalid user id"`), no trailing punctuation, and prefix exported sentinels with the package name (`"mask: invalid option"`).
- **Domain-specific packages**: Name new packages after their abstraction (`jsonx`, `mask`, `logger`), never generic buckets (`util`, `common`, `helpers`). The existing [`utils/`](../../../utils) package is retained solely as a minimal internal helper for `logger/`.
- **Safe workspace renames**: Prefer `gopls` rename over manual search-and-replace so interface satisfaction and cross-package callers remain intact.

---

## Verification & Enforcement

Naming and spelling rules are enforced automatically via [`.golangci.yml`](../../../.golangci.yml) (`revive`, `staticcheck`, `misspell`) and `go vet`:

```bash
golangci-lint run ./...
go vet ./...
```

---

## References & Helpers

- [Packages, Files & Import Aliasing](./references/packages-files.md)
- [Variables, Booleans, Receivers & Acronyms](./references/identifiers.md)
- [Functions, Methods & Functional Options](./references/functions-methods.md)
- [Types, Constants, Enums & Errors](./references/types-errors.md)
- [Test Naming Conventions](./references/testing.md)

---

## Related Skills

- [go-package](../go-package/SKILL.md) — package layout, Go 1.27+ idioms, GoDoc, README, and verifier script
- [go-code-style](../go-code-style/SKILL.md) — control-flow clarity, line breaking, declarations, and parameter design
- [go-error-handling](../go-error-handling/SKILL.md) — sentinel/typed error design, `%w` wrapping, and `errors.AsType`
- [go-testing](../go-testing/SKILL.md) — table-driven subtests, fuzzing, examples, and coverage
- [git-workflow](../git-workflow/SKILL.md) — branch naming, Conventional Commits, and Pull Requests
