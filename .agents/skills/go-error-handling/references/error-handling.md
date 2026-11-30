# Error Handling Patterns and Logging

## Table of Contents

- [The Single Handling Rule](#the-single-handling-rule)
- [Panic and Recover](#panic-and-recover)
  - [When to panic](#when-to-panic)
  - [Recovering from panics](#recovering-from-panics)
- [Structured Context & Error Boundaries](#structured-context--error-boundaries)
- [Structured Boundary Logging](#structured-boundary-logging)

## The Single Handling Rule

An error MUST be handled exactly once: either log it or return it, never both. Doing both causes duplicate log entries and makes debugging harder.

```go
// ✗ Bad — logs AND returns (duplicate noise)
func processOrder(id string) error {
    err := chargeCard(id)
    if err != nil {
        log.Printf("failed to charge card: %v", err)
        return fmt.Errorf("charging card: %w", err)
    }
    return nil
}

// ✓ Good — return with context, let the caller decide
func processOrder(id string) error {
    err := chargeCard(id)
    if err != nil {
        return fmt.Errorf("charging card for order %s: %w", id, err)
    }
    return nil
}

// ✓ Good — handle at the top level (HTTP handler, main, etc.)
func handleOrder(w http.ResponseWriter, r *http.Request) {
    orderID := r.FormValue("id")
    err := processOrder(orderID)
    if err != nil {
        slog.Error("order failed", "order_id", orderID, "error", err)
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusOK)
}
```

## Panic and Recover

### When to panic

Panic MUST only be used for truly unrecoverable states — programmer errors, impossible conditions, or corrupt invariants. NEVER use panic for expected failures like network timeouts or missing files.

```go
// ✓ Acceptable — programmer error in initialization
func MustCompileRegex(pattern string) *regexp.Regexp {
    re, err := regexp.Compile(pattern)
    if err != nil {
        panic(fmt.Sprintf("invalid regex %q: %v", pattern, err))
    }
    return re
}

// ✗ Bad — panic for a normal failure
func GetUser(id string) *User {
    user, err := db.Find(id)
    if err != nil {
        panic(err) // callers cannot recover gracefully
    }
    return user
}
```

### Recovering from panics

Use `recover` in deferred functions at goroutine boundaries (HTTP handlers, worker goroutines) to prevent one panic from crashing the entire process.

```go
func safeHandler(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if r := recover(); r != nil {
                slog.Error("panic recovered",
                    "panic", r,
                    "stack", string(debug.Stack()),
                )
                http.Error(w, "internal error", http.StatusInternalServerError)
            }
        }()
        next.ServeHTTP(w, r)
    })
}
```

## Structured Context & Error Boundaries

When callers or boundary handlers need machine-readable codes, field names, or public vs internal messages without pulling third-party error dependencies into `go.mod`, define a focused error type implementing `Unwrap() error`:

```go
type OrderError struct {
    Code    string
    OrderID string
    Public  string
    Err     error
}

func (e *OrderError) Error() string {
    return fmt.Sprintf("order %s (%s): %v", e.OrderID, e.Code, e.Err)
}

func (e *OrderError) Unwrap() error { return e.Err }
```

At the boundary, extract it safely with Go 1.26+ `errors.AsType[*OrderError](err)`:

```go
if oe, ok := errors.AsType[*OrderError](err); ok {
    slog.Error("order operation failed",
        "code", oe.Code,
        "order_id", oe.OrderID,
        "error", oe.Err,
    )
    http.Error(w, oe.Public, http.StatusBadRequest)
    return
}
```

## Structured Boundary Logging

- Keep SDK library packages (`jsonx`, `mask`, `utils`) pure: return wrapped errors instead of logging internally.
- At application/HTTP/CLI boundaries, log once with structured fields using [`logger`](../../../../logger) (or stdlib `log/slog`) and redact sensitive PII/credentials via [`mask`](../../../../mask).
- Keep log message templates static and low-cardinality; pass IDs, status codes, paths, and durations as structured attributes.
