---
name: go-context
description: >-
  Idiomatic context.Context usage for what-sdk-go covering propagation across
  API boundaries, cancellation, timeouts and deadlines, request-scoped values
  with unexported keys, context.AfterFunc, and context.WithoutCancel for
  background work outliving requests. Use when designing context-aware APIs,
  propagating deadlines/cancellation across services, or debugging leaked or
  unexpired contexts.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go `context.Context` Standards (`what-sdk-go`)

`context.Context` propagates cancellation signals, deadlines, and request-scoped metadata across API boundaries and goroutines. Propagate the caller's context end-to-end so cancellation stops downstream work cleanly.

---

## Quick Reference

| Situation | Idiomatic Choice |
| :--- | :--- |
| Top-level entry point (`main`, tests without `t.Context()`) | `context.Background()` (or `t.Context()` in tests) |
| Missing context wiring (temporary placeholder) | `context.TODO()` — never pass `nil` |
| Inside an HTTP handler | `r.Context()` |
| Manual cancellation control | `ctx, cancel := context.WithCancel(parent)` + `defer cancel()` |
| Bounded duration / absolute deadline | `context.WithTimeout` / `context.WithDeadline` + `defer cancel()` |
| Background work outliving a request (e.g., async audit flush) | `context.WithoutCancel(parent)` (Go 1.21+) |
| Triggering cleanup on cancellation without spawning a goroutine | `stop := context.AfterFunc(ctx, fn)` (Go 1.21+) |

### Core Rules
1. **First parameter named `ctx`**: Always `func DoWork(ctx context.Context, ...)` (enforced by `revive` `context-as-argument`).
2. **Never store `context.Context` in a struct**: Pass `ctx` explicitly to methods so requests never reuse a cancelled or foreign context.
3. **Always `defer cancel()`**: Every `WithCancel`, `WithTimeout`, and `WithDeadline` MUST call `cancel()` on all return paths unless ownership is explicitly transferred.
4. **Never pass `nil` context**: Pass `context.TODO()` if unsure; `nil` panics far from the call site.
5. **Unexported typed value keys**: Define `type ctxKey struct{}` so packages never collide on string keys (enforced by `revive` `context-keys-type`).
6. **Request metadata only**: Carry trace/request/correlation IDs in `ctx.Value` — never optional function arguments or dependencies.

---

## Key Rules & Patterns

### 1. End-to-End Propagation
Never break the context chain by substituting `context.Background()` mid-request:

```go
// Bad — detaches from caller cancellation and deadline
func (s *OrderService) Create(ctx context.Context, order Order) error {
	_, err := s.db.ExecContext(context.Background(), "INSERT INTO orders ...", order.ID)
	return err
}

// Good — propagates caller's deadline and cancellation signal
func (s *OrderService) Create(ctx context.Context, order Order) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO orders ...", order.ID)
	return err
}
```

### 2. Safe Context Keys & `WithoutCancel`
```go
type requestIDKey struct{}

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

func RequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey{}).(string)
	return id, ok
}

// Detached background task keeps trace/request values without inheriting request cancel:
bgCtx, cancel := context.WithTimeout(context.WithoutCancel(reqCtx), 5*time.Second)
defer cancel()
```

### 3. `what-sdk-go` Alignment
- **Tests**: Prefer `t.Context()` (Go 1.24+) over `context.Background()` inside unit tests, and test timeout/cancellation deterministically with `testing/synctest` (see [go-testing](../go-testing/SKILL.md)).
- **Pure leaf helpers**: Synchronous CPU-only helpers (e.g., `mask.Phone`, `jsonx.Marshal`) do not need a `ctx` parameter; require `ctx` on I/O, network, streaming, async worker, and cancellation-aware APIs.

---

## Verification & Enforcement

Context parameter placement, key types, and leaked `cancel` functions are checked by [`.golangci.yml`](../../../.golangci.yml) (`govet` `lostcancel`, `staticcheck`, `revive`):

```bash
go vet ./...
golangci-lint run ./...
```

---

## References & Helpers

- [Cancellation, Timeouts, Deadlines, `AfterFunc` & `WithoutCancel`](./references/cancellation.md)
- [Context Values & Cross-Service Tracing](./references/values-tracing.md)
- [Context in HTTP Servers, Clients & Databases](./references/http-services.md)

---

## Related Skills

- [go-concurrency](../go-concurrency/SKILL.md) — `select` with `ctx.Done()`, goroutine lifecycle, and `errgroup.WithContext`
- [go-testing](../go-testing/SKILL.md) — `t.Context()`, `testing/synctest`, and deterministic timeout tests
- [go-error-handling](../go-error-handling/SKILL.md) — checking `errors.Is(err, context.Canceled)` / `context.DeadlineExceeded`
- [go-naming](../go-naming/SKILL.md) — `*Context` / `*WithContext` naming conventions
