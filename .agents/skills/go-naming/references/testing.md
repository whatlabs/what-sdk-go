# Test Naming

## Table of Contents

- [Test Functions](#test-functions)
- [Table-Driven Tests](#table-driven-tests)
- [Test Helpers](#test-helpers)

## Test Functions

Test functions follow `Test` + the symbol under test. Use an underscore for specific scenarios or method receivers:

```go
func TestParseToken(t *testing.T) { ... }
func TestServer_Handle(t *testing.T) { ... }           // method test
func TestParseToken_InvalidInput(t *testing.T) { ... } // scenario
```

## Table-Driven Tests

Table-driven subtest names SHOULD be **fully lowercase, descriptive phrases** — including acronyms. Prefer Go stdlib `in`/`want` (and `wantErr`) field names paired with `got ... want ...` failure messages:

```go
tests := []struct {
	name     string
	in       string
	wantCode int
	wantErr  bool
}{
	{name: "empty input", in: "", wantCode: 400, wantErr: true},
	{name: "valid token", in: "abc123", wantCode: 200},
	{name: "expired token", in: "exp", wantCode: 401, wantErr: true},
	{name: "invalid id", in: "???", wantCode: 400, wantErr: true}, // "id" not "ID"
}

// Bad — mixed case in subtest names
// {name: "valid ID", ...}    // should be "valid id"
// {name: "Empty Input", ...} // should be "empty input"
```

## Test Helpers

Mark every helper with `t.Helper()`. Helpers that fail immediately on setup errors conventionally use `newTest*` or `must*` prefixes (`newTestMasker(t)`, `mustParseURL(t, raw)`).
