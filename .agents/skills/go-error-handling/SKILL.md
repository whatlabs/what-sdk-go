---
name: go-error-handling
description: >-
  Idiomatic Go error handling for what-sdk-go covering sentinel and typed
  errors, %w vs %v wrapping, errors.Is, errors.As, Go 1.26+ errors.AsType[T],
  errors.Join, stdlib error parity, the single-handling rule (log OR return,
  never both), panic/recover boundaries, and structured boundary logging. Use
  when creating, wrapping, inspecting, testing, or logging errors in Go code.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Error Handling (`what-sdk-go`)

Treat every error as a first-class value that MUST either be handled cleanly or propagated with meaningful context — never silently dropped and never logged twice.

---

## Quick Reference

1. **Check every returned error**: Never discard errors with `_` unless failure is provably impossible and documented inline.
2. **Wrap internally with `%w`**: Use `fmt.Errorf("<operation>: %w", err)` to preserve the error chain; use `%v` only at trust boundaries when intentionally concealing internal error types.
3. **Lowercase, package-prefixed messages**: Exported sentinels follow `errors.New("<pkg>: <lowercase message>")` with no trailing punctuation.
4. **Chain-safe inspection**: Use `errors.Is(err, ErrTarget)` for sentinels and Go 1.26+ `e, ok := errors.AsType[*MyError](err)` for concrete error types (fall back to `errors.As` only for non-error interface targets).
5. **Combine independent errors**: Use `errors.Join(err1, err2)` when aggregating cleanup or multi-step failures.
6. **Single-handling rule**: An error is **either logged OR returned**, NEVER both. Log once at the application, CLI, or transport boundary.
7. **Sentinels vs custom types**: Export `Err*` sentinels for expected conditions callers branch on; define `*Error` structs when callers need structured metadata (e.g., `Offset`, `Field`).
8. **Zero-dependency stdlib errors**: Use Go's stdlib `errors` and `fmt` packages in `what-sdk-go` — do not add third-party error frameworks to `go.mod`.
9. **No `panic` for expected errors**: Reserve `panic` for truly impossible invariants or explicit `Must*` helpers; recover only at goroutine/server boundaries.
10. **Keep PII out of errors & keep log messages low-cardinality**: Redact sensitive values (via [`mask/`](../../../mask)) and place dynamic IDs/paths in structured log fields rather than log message templates.

---

## Key Rules & Patterns

### 1. Sentinels, Wrapping & `errors.AsType` (Go 1.26+)
```go
var (
	ErrInvalidKey        = errors.New("mask: invalid encryption key")
	ErrInvalidCiphertext = errors.New("mask: invalid ciphertext")
)

func DecryptPayload(encoded, key string) (string, error) {
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return "", fmt.Errorf("%w: length %d", ErrInvalidKey, len(key))
	}
	plain, err := openGCM(encoded, key)
	if err != nil {
		if synErr, ok := errors.AsType[*SyntaxError](err); ok {
			return "", fmt.Errorf("decrypt offset %d: %w", synErr.Offset, err)
		}
		return "", fmt.Errorf("decrypt payload: %w", err)
	}
	return plain, nil
}
```

### 2. Single-Handling Rule
```go
// Good — add operational context and return; boundary logs once
if err := writeEntry(dst, entry); err != nil {
	return fmt.Errorf("write log entry: %w", err)
}

// Bad — logs AND returns, producing duplicate logs at every stack frame
if err := writeEntry(dst, entry); err != nil {
	log.Error("write log entry failed", err)
	return err
}
```

### 3. `what-sdk-go` Conventions
- **Stdlib error parity**: Drop-in packages accelerating stdlib (e.g., [`jsonx/`](../../../jsonx)) normalize backend errors to stdlib error types on the cold error path (`if err != nil { return wrapErr(err) }`) so `errors.AsType[*jsonx.SyntaxError]` works seamlessly with zero happy-path cost.
- **Buffer/state rollback on error**: Helpers like `AppendMarshal(dst, v)` capture `origLen := len(dst)` and return `dst[:origLen], err` on failure.
- **CLI examples (`docs/example/main.go`)**: Use `main()` → `run() error` so only `main()` exits on error while every `demo*()` returns `%w`-wrapped errors.
- **Boundary logging**: Use [`logger/`](../../../logger) (with [`mask/`](../../../mask) redaction) or stdlib `log/slog` at application boundaries — never inside pure library helpers.

---

## Verification & Enforcement

Error-handling rules are enforced by [`.golangci.yml`](../../../.golangci.yml) (`errcheck`, `errorlint`, `modernize`, `revive`):

```bash
golangci-lint run ./...
go fix -diff ./...
```

---

## References & Helpers

- [Error Creation (Sentinels, Custom Types, Decision Table)](./references/error-creation.md)
- [Error Wrapping & Chain Inspection (`%w`, `Is`, `AsType`, `Join`)](./references/error-wrapping.md)
- [Error Handling Patterns, Panic/Recover & Boundary Logging](./references/error-handling.md)

---

## Related Skills

- [go-package](../go-package/SKILL.md) — stdlib error parity, buffer rollback, and CLI example patterns
- [go-naming](../go-naming/SKILL.md) — `Err*`, `*Error`, and lowercase error message rules
- [go-testing](../go-testing/SKILL.md) — testing positive/negative `errors.Is` and `errors.AsType` paths
- [go-security](../go-security/SKILL.md) — fail-closed error boundaries and preventing sensitive data leaks in errors/logs
