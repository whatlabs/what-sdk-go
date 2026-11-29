# `jsonx` — High-Performance `encoding/json` Codec

[![Go Reference](https://pkg.go.dev/badge/github.com/whatlabs/what-sdk-go/jsonx.svg)](https://pkg.go.dev/github.com/whatlabs/what-sdk-go/jsonx)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](../../LICENSE)

> Architecture-aware, drop-in JSON codec with **100% `encoding/json` compatibility** — matching standard output semantics, streaming `Encoder`/`Decoder`, and error types while unlocking ByteDance Sonic SIMD and zero-copy hot paths.

[Features](#features) • [Installation](#installation) • [Quick Start](#quick-start) • [Architecture](#architecture) • [Usage](#usage) • [Compatibility](#compatibility--guarantees) • [Migration](#migration-from-encodingjson) • [Benchmarks](#benchmarks) • [API Reference](#api-reference) • [Examples](#examples)

---

## Features

- **Full `encoding/json` Parity**: Byte-for-byte identical output (sorted map keys, HTML escaping, compacted custom `Marshaler`), complete `Encoder`/`Decoder` streaming parity (including `Token`, `More`, `InputOffset`), and normalized standard error types (`*SyntaxError`, `*UnmarshalTypeError`, `*InvalidUnmarshalError`, `*MarshalerError`, `*UnsupportedTypeError`, `*UnsupportedValueError`).
- **Compile-Time Backend Selection**: Go build tags select Sonic on `amd64`/`arm64` and `goccy/go-json` everywhere else — zero `init()` overhead, zero interface indirection on hot paths, and only the active backend linked into your binary.
- **Zero-Copy & Low-Alloc Extensions**: `MarshalString`, `UnmarshalString` (**0 allocs** on flat structs), `ValidString` (**0 allocs**), `AppendMarshal`, SIMD `HTMLEscape`, and ahead-of-time `Pretouch[T]`.
- **Production-Safe**: Mutation-safe `Unmarshal([]byte)`, error-safe `AppendMarshal` buffer rollback, and high-concurrency verified across both backends.

---

## Installation

```bash
go get github.com/whatlabs/what-sdk-go/jsonx
```

---

## Quick Start

```go
package main

import (
	"fmt"
	"log"

	"github.com/whatlabs/what-sdk-go/jsonx"
)

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func main() {
	user := User{ID: 42, Name: "Alice"}

	data, err := jsonx.Marshal(user)
	if err != nil {
		log.Fatal(err)
	}

	var decoded User
	if err := jsonx.Unmarshal(data, &decoded); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("engine=%s user=%+v\n", jsonx.Engine(), decoded)
	// Output: engine=sonic user={ID:42 Name:Alice}
}
```

---

## Architecture

Backend dispatch is resolved strictly at **compile time** via Go build tags, allowing static inlining with zero runtime dispatch cost:

```text
                      ┌─────────────────────────┐
                      │     jsonx public API    │
                      │       (jsonx.go)        │
                      └────────────┬────────────┘
                                   │ compile-time build tags
                 ┌─────────────────┴─────────────────┐
                 ▼                                   ▼
   //go:build amd64 || arm64           //go:build !amd64 && !arm64
  ┌──────────────────────────┐        ┌──────────────────────────┐
  │         sonic.go         │        │         goccy.go         │
  │  ByteDance Sonic (SIMD)  │        │  goccy/go-json (Pure Go) │
  │  CompatibleWithStd opts  │        │  Normalized std errors   │
  │  Pooled decoder.Decoder  │        │  Stream Encoder/Decoder  │
  └──────────────────────────┘        └──────────────────────────┘
```

| Target Architecture | Backend | Acceleration | Source File |
| :--- | :--- | :--- | :--- |
| `amd64` | [ByteDance Sonic](https://github.com/bytedance/sonic) | JIT + AVX2 / SSE4.2 SIMD (`CompatibleWithStd`) | [`sonic.go`](../sonic.go) |
| `arm64` | [ByteDance Sonic](https://github.com/bytedance/sonic) | NEON SIMD (`CompatibleWithStd`) | [`sonic.go`](../sonic.go) |
| Other (`386`, `riscv64`, `wasm`, ...) | [goccy/go-json](https://github.com/goccy/go-json) | Pure Go optimized encoder/decoder | [`goccy.go`](../goccy.go) |

---

## Usage

### 1. Core Encoding & Decoding

```go
// Byte-for-byte identical to encoding/json (sorted map keys, HTML escaping)
data, err := jsonx.Marshal(user)
if err != nil {
	return err
}

var decoded User
if err := jsonx.Unmarshal(data, &decoded); err != nil {
	return err
}

pretty, err := jsonx.MarshalIndent(user, "", "  ")
valid := jsonx.Valid(data)
```

### 2. Zero-Copy String & Buffer Hot Paths

Use these extensions on performance-critical paths where inputs are already `string`s or buffers are reused across requests:

```go
// Avoid []byte <-> string copies
str, err := jsonx.MarshalString(user)
if err != nil {
	return err
}
if err := jsonx.UnmarshalString(str, &decoded); err != nil { // 0 allocs on flat structs
	return err
}
ok := jsonx.ValidString(str) // 0 allocs

// Encode directly into caller-owned / pooled []byte buffers
buf := make([]byte, 0, 256)
buf = append(buf, "payload="...)
buf, err = jsonx.AppendMarshal(buf, user) // rolls back len(buf) on error

// Optional: warm up Sonic JIT metadata once during service startup (no-op on goccy)
if err := jsonx.Pretouch[User](); err != nil {
	return err
}
```

### 3. Streaming (`Encoder`, `Decoder`, `Token`, `Number`)

```go
// Stream Encoder (sorted map keys & HTML escaping enabled by default)
enc := jsonx.NewEncoder(os.Stdout)
enc.SetIndent("", "  ")
enc.SetEscapeHTML(false)
if err := enc.Encode(user); err != nil {
	return err
}

// Stream Decoder with Token() + UseNumber() for exact 64-bit integers
dec := jsonx.NewDecoder(strings.NewReader(`[{"id":9007199254740993},{"id":42}]`))
dec.UseNumber()

if _, err := dec.Token(); err != nil { // jsonx.Delim('[')
	return err
}
for dec.More() {
	var row map[string]any
	if err := dec.Decode(&row); err != nil {
		return err
	}
	if num, ok := row["id"].(jsonx.Number); ok {
		id, err := num.Int64() // 9007199254740993 without float64 precision loss
		if err != nil {
			return err
		}
		fmt.Printf("id=%d offset=%d\n", id, dec.InputOffset())
	}
}
if _, err := dec.Token(); err != nil { // jsonx.Delim(']')
	return err
}
```

### 4. Delayed Decoding with `RawMessage`

```go
type Event struct {
	Type    string           `json:"type"`
	Payload jsonx.RawMessage `json:"payload"`
}

var event Event
if err := jsonx.UnmarshalString(raw, &event); err != nil {
	return err
}

if event.Type == "user_created" {
	var user User
	if err := jsonx.Unmarshal(event.Payload, &user); err != nil {
		return err
	}
}
```

### 5. Error Handling (`encoding/json` Compatible)

All backend errors are normalized to exact `encoding/json` error types (only on the cold error path):

```go
var dst int
err := jsonx.UnmarshalString(`"not-an-int"`, &dst)

if typeErr, ok := errors.AsType[*jsonx.UnmarshalTypeError](err); ok {
	fmt.Printf("type mismatch at offset %d: %v\n", typeErr.Offset, typeErr)
}
if syntaxErr, ok := errors.AsType[*jsonx.SyntaxError](err); ok {
	fmt.Printf("syntax error at offset %d: %v\n", syntaxErr.Offset, syntaxErr)
}
```

> Both `*jsonx.<Err>` and `*json.<Err>` are Go type aliases to the exact same type, so existing `errors.As` / `errors.AsType` checks against `encoding/json` keep working unchanged.

### 6. Formatting & Escaping Utilities

```go
compact, err := jsonx.CompactString("{\n  \"id\": 1,\n  \"name\": \"John\"\n}")
// compact == `{"id":1,"name":"John"}`

var buf bytes.Buffer
if err := jsonx.Compact(&buf, rawJSON); err != nil {
	return err
}
if err := jsonx.Indent(&buf, rawJSON, "", "  "); err != nil {
	return err
}
jsonx.HTMLEscape(&buf, rawJSON) // SIMD-accelerated on Sonic
```

---

## Compatibility & Guarantees

| Aspect | Guarantee |
| :--- | :--- |
| **Output Parity** | Sorted map keys, HTML escaping (`<`, `>`, `&`, `\u2028`, `\u2029`), and compacted custom `Marshaler` output match `encoding/json` byte-for-byte. |
| **Input Buffer Safety** | `Unmarshal(data, &v)` safely copies input bytes before decoding — mutating or reusing `data` afterwards never corrupts decoded strings. |
| **Zero-Copy Strings** | `UnmarshalString(s, &v)` and `ValidString(s)` rely on Go's immutable `string` guarantee for zero-copy decoding and validation. |
| **Buffer Rollback** | `AppendMarshal(dst, v)` restores `dst` to its original length if encoding fails, leaving no partial JSON behind. |
| **Lazy `Token()` Fallback** | On Sonic, `Decoder` runs on Sonic's SIMD `StreamDecoder` by default and lazily switches to `encoding/json.Decoder` only when `Token()` is called. |
| **Concurrency** | All top-level functions are safe for concurrent use by multiple goroutines. Individual `Encoder`/`Decoder` instances follow `encoding/json` (one goroutine per stream). |

---

## Migration from `encoding/json`

Swap the import path — no call-site rewrites are required for standard usage:

```diff
-import "encoding/json"
+import json "github.com/whatlabs/what-sdk-go/jsonx"
```

### Standard Drop-In Mapping

| `encoding/json` | `jsonx` | Performance Upgrade (Optional) |
| :--- | :--- | :--- |
| `json.Marshal(v)` | `jsonx.Marshal(v)` | `jsonx.MarshalString(v)`, `jsonx.AppendMarshal(dst, v)` |
| `json.Unmarshal(b, &v)` | `jsonx.Unmarshal(b, &v)` | `jsonx.UnmarshalString(s, &v)` |
| `json.MarshalIndent(v, p, i)` | `jsonx.MarshalIndent(v, p, i)` | — |
| `json.Valid(b)` | `jsonx.Valid(b)` | `jsonx.ValidString(s)` |
| `json.Compact(dst, src)` | `jsonx.Compact(dst, src)` | `jsonx.CompactString(v)` |
| `json.Indent` / `json.HTMLEscape` | `jsonx.Indent` / `jsonx.HTMLEscape` | SIMD `HTMLEscape` built-in |
| `json.NewEncoder` / `json.NewDecoder` | `jsonx.NewEncoder` / `jsonx.NewDecoder` | `jsonx.Pretouch[T]()` at startup |
| `RawMessage`, `Number`, `Delim`, `Token`, `Marshaler`, `Unmarshaler` | Identical type aliases | — |
| `SyntaxError`, `UnmarshalTypeError`, `InvalidUnmarshalError`, `MarshalerError`, `UnsupportedTypeError`, `UnsupportedValueError` | Identical type aliases | — |

---

## Benchmarks

Measured on **AMD Ryzen 7 5800H** (`linux/amd64`, Go 1.27.4, Sonic `CompatibleWithStd`):

### Head-to-Head vs `encoding/json`

| Operation | `encoding/json` | `jsonx` | Speedup |
| :--- | :---: | :---: | :---: |
| `Marshal` (simple struct) | 857 ns/op (272 B, 3 allocs) | **726 ns/op** (268 B, 4 allocs) | **1.2x** |
| `AppendMarshal` (simple struct) | 857 ns/op (272 B, 3 allocs) | **699 ns/op** (423 B, 5 allocs) | **1.2x** |
| `Marshal` (large payload) | 18,202 ns/op (4,200 B, 53 allocs) | **9,568 ns/op** (4,751 B, 22 allocs) | **1.9x** |
| `Unmarshal` (simple struct) | 677 ns/op (0 B, 0 allocs) | **400 ns/op** (118 B, 1 alloc) | **1.7x** |
| `UnmarshalString` (simple struct) | 677 ns/op (0 B, 0 allocs) | **213 ns/op** (0 B, 0 allocs) | **3.2x** |
| `Unmarshal` (large payload) | 21,631 ns/op (1,970 B, 81 allocs) | **8,171 ns/op** (3,350 B, 6 allocs) | **2.6x** |
| `UnmarshalString` (large payload) | 21,631 ns/op (1,970 B, 81 allocs) | **4,527 ns/op** (56 B, 4 allocs) | **4.8x** |
| `Valid` (large payload) | 2,535 ns/op (0 B, 0 allocs) | **1,784 ns/op** (0 B, 0 allocs) | **1.4x** |
| `HTMLEscape` | 97.6 ns/op (0 B, 0 allocs) | **54.7 ns/op** (0 B, 0 allocs) | **1.8x** |

### Parallel Throughput (`16` threads)

| Operation | Time/op | Memory/op | Allocs/op |
| :--- | :---: | :---: | :---: |
| `BenchmarkParallel/Marshal` | **101 ns/op** | 283 B/op | 4 |
| `BenchmarkParallel/Unmarshal` | **49.9 ns/op** | 122 B/op | 1 |
| `BenchmarkParallel/UnmarshalString` | **28.6 ns/op** | 0 B/op | **0** |

Reproduce locally:

```bash
go test -bench=. -benchmem ./jsonx
# or across the entire workspace:
make bench
```

### Optimization Notes

- **Compile-time dispatch**: Eliminates runtime interface/function-pointer overhead and enables Go compiler inlining.
- **Pooled Sonic decoder (`sync.Pool`)**: Reuses `*decoder.Decoder` via `Reset`, reducing `Unmarshal` to 1 alloc/op and `UnmarshalString` to **0 allocs/op** on flat structs.
- **Cold-path error normalization**: Error type translation runs strictly when `err != nil`, adding zero cost to successful calls.
- **Direct buffer appending (`AppendMarshal`)**: Streams directly into caller-owned slices via `encoder.EncodeInto` (ideal for structured loggers and pooled encoders).
- **SIMD HTML escaping**: Uses Sonic's AVX2/NEON `HTMLEscape` directly into `bytes.Buffer.AvailableBuffer()`.

---

## API Reference

### Encoding & Decoding

| Signature | Description |
| :--- | :--- |
| `Marshal(v any) ([]byte, error)` | Encodes `v` to JSON (byte-for-byte compatible with `encoding/json`). |
| `MarshalString(v any) (string, error)` | Encodes `v` directly to a JSON `string` without an extra copy. |
| `MarshalIndent(v any, prefix, indent string) ([]byte, error)` | Encodes `v` to indented JSON. |
| `AppendMarshal(dst []byte, v any) ([]byte, error)` | Appends JSON encoding of `v` into `dst`; rolls back `dst` on error. |
| `Unmarshal(data []byte, v any) error` | Decodes JSON bytes into `v`; `data` is safe to mutate afterwards. |
| `UnmarshalString(data string, v any) error` | Decodes a JSON `string` into `v` without copying input bytes. |

### Validation & Utilities

| Signature | Description |
| :--- | :--- |
| `Valid(data []byte) bool` | Reports whether `data` is valid JSON. |
| `ValidString(data string) bool` | Reports whether `data` is valid JSON with zero allocations. |
| `Compact(dst *bytes.Buffer, src []byte) error` | Appends `src` to `dst` with insignificant whitespace removed. |
| `CompactString(data any) (string, error)` | Compacts a JSON `string`, or marshals any other value to compact JSON. |
| `Indent(dst *bytes.Buffer, src []byte, prefix, indentStr string) error` | Appends an indented form of `src` to `dst`. |
| `HTMLEscape(dst *bytes.Buffer, src []byte)` | Appends `src` to `dst` with HTML-unsafe characters escaped (SIMD on Sonic). |

### Streaming & Runtime

| Signature | Description |
| :--- | :--- |
| `NewEncoder(w io.Writer) Encoder` | Creates a streaming JSON encoder (`Encode`, `SetIndent`, `SetEscapeHTML`). |
| `NewDecoder(r io.Reader) Decoder` | Creates a streaming JSON decoder (`Decode`, `Buffered`, `DisallowUnknownFields`, `UseNumber`, `InputOffset`, `More`, `Token`). |
| `Pretouch[T any]() error` | Ahead-of-time compiles Sonic JIT metadata for `T` (no-op on `goccy`). |
| `Engine() string` | Returns the compiled backend name (`"sonic"` or `"goccy"`). |

### Standard Aliased Types & Errors

- **Types**: `RawMessage`, `Number`, `Delim`, `Token`, `Marshaler`, `Unmarshaler`
- **Errors**: `SyntaxError`, `UnmarshalTypeError`, `InvalidUnmarshalError`, `MarshalerError`, `UnsupportedTypeError`, `UnsupportedValueError`

---

## Examples

- **Testable GoDoc examples**: [`example_test.go`](../example_test.go) — verified via `go test -v -run '^Example' ./jsonx`
- **Runnable CLI showcase**: [`example/main.go`](./example/main.go)

```bash
go run ./jsonx/docs/example
```
