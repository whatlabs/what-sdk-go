# `mask` — Zero-Dependency PII Masking & Struct Redaction

[![Go Reference](https://pkg.go.dev/badge/github.com/whatlabs/what-sdk-go/mask.svg)](https://pkg.go.dev/badge/github.com/whatlabs/what-sdk-go/mask)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](../../LICENSE)

> Zero-dependency Go library for PII masking, deterministic hashing, reversible AES-GCM redaction, and recursive struct/map sanitization — built for API responses, audit trails, webhooks, notifications, observability, and structured logging (**100% stdlib**, **100% test coverage**, **~56 ns/op** for phone masking).

[Features](#features) • [Installation](#installation) • [Quick Start](#quick-start) • [Architecture](#architecture) • [Built-In Rules](#built-in-masking-rules) • [Usage](#usage) • [Guarantees](#compatibility--guarantees) • [Benchmarks](#benchmarks) • [API Reference](#api-reference) • [Examples](#examples)

---

## Features

- **100% Go Stdlib (Zero External Dependencies)**: Import `mask` anywhere — HTTP APIs, gRPC interceptors, Kafka producers, CLI tools, or loggers — without pulling in third-party packages.
- **Rich Built-In PII Maskers & Hashing**: Ergonomic functions following international compliance standards: `Phone` (E.164), `Email` (RFC 5321 / OWASP), `Address` (HIPAA / GDPR), `DOB` (HIPAA / ISO 8601), `Card` (PCI-DSS v4.0), `IBAN` (ISO 13616 / SEPA), `SSN` (SSA / NIST), `ID` (CCCD / passport), `Name` (Unicode-safe), `IP` (IPv4 `/16` & IPv6 `/32` + `host:port`), `MAC` (IEEE 802 OUI), `URL` (DSNs, query params, fragments), `Token` (API keys / JWT / `Authorization` headers), `First4`, `Last4`, `Keep(s, head, tail)`, and deterministic `Hash` / salted `HMAC`.
- **Dual Struct & Map Sanitization Modes**:
  - `mask.Struct(v)` (generic `T -> T`) clones structs, pointers, slices, arrays, and maps while preserving concrete Go types — ideal for HTTP/gRPC responses and header maps without mutating source objects.
  - `mask.Sanitize(v)` produces JSON-safe `map[string]any` with `omit` and `json:"-"` fields excluded — ideal for structured logging and audit records.
- **Flexible External Extensibility**:
  - Register custom or parameterized rules globally (`RegisterRule`, `RegisterParamRule`, `UnregisterRule`) so `mask:"pii"` and `log:"mask:pii:strict"` work automatically across `mask` and `logger`, or isolate rules per instance (`WithCustomRule`, `WithParamRule`, `Clone`).
  - Mask untagged maps (HTTP headers, JSON payloads, webhooks) case-insensitively with `WithKeyRules`.
  - Implement `Redactor` (`Redact() any`) on custom types for type-owned redaction logic.
- **Reversible AES-GCM & Fail-Closed Security**: Encrypt `full` fields with AES-128/192/256-GCM (`WithKey` / `Decrypt`). Unrecognized `mask` tags default to full redaction (`"***"`), never leaking plaintext.

---

## Installation

```bash
go get github.com/whatlabs/what-sdk-go/mask
```

---

## Quick Start

```go
package main

import (
	"fmt"
	"time"

	"github.com/whatlabs/what-sdk-go/mask"
)

type User struct {
	FullName  string    `json:"full_name"          mask:"name"`
	Password  string    `json:"password,omitempty" mask:"omit"`
	Phone     string    `json:"phone"              mask:"phone"`
	Email     string    `json:"email"              mask:"email"`
	Card      string    `json:"card"               mask:"card"`
	CreatedAt time.Time `json:"created_at"`
}

func main() {
	user := User{
		FullName:  "Nguyễn Văn An",
		Password:  "super-secret",
		Phone:     "+84901234567",
		Email:     "an@example.com",
		Card:      "4111-1111-1111-1234",
		CreatedAt: time.Now().UTC(),
	}

	// 1. Typed clone for HTTP/gRPC responses (original `user` is never mutated):
	safeUser := mask.Struct(user)
	fmt.Println(safeUser.Phone, safeUser.Card)

	// 2. Map sanitization for audit trails & structured logs:
	auditMap := mask.Sanitize(user)
	fmt.Println(auditMap)

	// 3. Direct string helpers:
	fmt.Println(mask.Phone("0901234567")) // 090****567
}
```

---

## Architecture

```text
  Caller (API Handler / Audit Producer / Logger / CLI Tool)
       │
       ├──▶ Direct String Maskers: Phone / Email / Card / Token / Name / IP / URL / ID / Keep / Apply
       │
       ├──▶ Reversible AES-GCM: Encrypt / Decrypt ──▶ SHA-256-keyed sync.Map AEAD cache
       │
       └──▶ Masker (default or New(...Option))
                 │
                 ├──▶ typeSensitiveCache (sync.Map[reflect.Type]bool)
                 │        └─ plain structs (e.g. time.Time) return immediately (~59 ns/op)
                 │
                 ├──▶ structMetaCache (sync.Map[reflect.Type]*structMeta)
                 │        └─ parses tag priority (e.g. "log", "mask") & JSON names once
                 │
                 ├──▶ Struct[T](v)   ──▶ non-mutating type-preserving clone (cycle & depth safe)
                 └──▶ Sanitize(v)    ──▶ map[string]any with omit & json:"-" excluded
```

---

## Built-In Masking Rules

| Rule / Tag | Function | Standard | Input Example | Masked Output |
| :--- | :--- | :--- | :--- | :--- |
| `mask:"omit"` | — | Redaction | `"secret"` | Excluded in `Sanitize`; zeroed in `Struct` |
| `mask:"full"` / `mask:"mask"` | — | AES-GCM / Redact | `"tok-123"` | `"***"` *(or AES-GCM base64 with `WithKey`)* |
| `mask:"phone"` | `Phone(s)` | ITU-T E.164 | `"+84901234567"` / `"0901234567"` | `"+84******567"` / `"090****567"` |
| `mask:"email"` | `Email(s)` | RFC 5321 / OWASP | `"alice@example.com"` | `"a***@example.com"` *(splits on last `@`, trims whitespace)* |
| `mask:"address"` | `Address(s)` | HIPAA / GDPR | `"1600 Amphitheater Pkwy, Mountain View, CA 94105-1234"` | `"***, CA 941**-****"` *(keeps coarse region, truncates ZIP & ZIP+4)* |
| `mask:"dob"` | `DOB(s)` | HIPAA / ISO 8601 | `"1995-08-24"` / `"24/08/1995"` | `"1995-**-**"` / `"**/**/1995"` *(year only)* |
| `mask:"card"` | `Card(s)` | PCI-DSS v4.0 | `"4111-1111-1111-1234"` | `"4111-11**-****-1234"` *(first 6 BIN + last 4 on 14+ digits; last 4 on shorter)* |
| `mask:"iban"` | `IBAN(s)` | ISO 13616 / SEPA | `"DE89 3704 0044 0532 0130 00"` | `"DE89 **** **** **** **30 00"` *(requires ≥ 15 alnum chars)* |
| `mask:"ssn"` | `SSN(s)` | US SSA / NIST | `"123-45-6789"` | `"***-**-6789"` *(last 4 only)* |
| `mask:"id"` | `ID(s)` | National ID / CCCD | `"079201012345"` | `"07*******345"` *(first 2 + last 3)* |
| `mask:"name"` | `Name(s)` | Unicode PII | `"Nguyễn Văn An"` | `"N*** V*** A***"` |
| `mask:"ip"` | `IP(s)` | GDPR `/16` & `/32` | `"192.168.1.42"` / `"2001:db8::1"` | `"192.168.*.*"` / `"2001:db8::*"` |
| `mask:"mac"` | `MAC(s)` | IEEE 802 OUI | `"00:1A:2B:3C:4D:5E"` | `"00:1A:2B:**:**:**"` *(vendor OUI kept, NIC masked)* |
| `mask:"url"` | `URL(s)` | RFC 3986 / OWASP | `"postgres://u:p@db:5432/app?k=v"` | `"postgres://***@db:5432/app?k=***"` *(use `full`/`token` for secret paths)* |
| `mask:"token"` | `Token(s)` | Auth / JWT | `"Bearer eyJhbGci.payload.1234"` | `"Bearer eyJh***1234"` *(requires ≥ 12 runes)* |
| `mask:"first4"` | `First4(s)` | Positional | `"ABCD123456"` | `"ABCD******"` |
| `mask:"last4"` | `Last4(s)` | Positional | `"4111111111111234"` | `"************1234"` |
| `mask:"keep:M,N"` | `Keep(s, M, N)` | Custom | `"VN1234567890"` (`2,4`) | `"VN******7890"` |
| `mask:"hash"` | `Hash(s)` / `HMAC(s, salt)` | SHA-256 / HMAC | `"alice@example.com"` | `"sha256:..."` *(use `WithHashSalt` in production for low-entropy PII)* |

---

## Usage

### 1. API Response Masking (`Struct`)

```go
type CustomerDTO struct {
	ID       int     `json:"id"`
	FullName string  `json:"full_name" mask:"name"`
	Password string  `json:"password,omitempty" mask:"omit"`
	Phone    *string `json:"phone" mask:"phone"`
	Email    string  `json:"email" mask:"email"`
}

// Original `customer` and its pointers are never modified:
resp := mask.Struct(customer)
```

### 2. External Custom Rules (Global or Per-`Masker`)

```go
// Global registration (works automatically in mask.Struct, mask.Sanitize, mask.Apply, AND logger):
_ = mask.RegisterRule("pii", func(v string) string {
	return "PII:" + mask.Last4(v)
})
_ = mask.RegisterParamRule("tier", func(v, level string) string {
	if level == "strict" {
		return "[STRICT]"
	}
	return mask.First4(v)
})

// Or isolated per-Masker (with optional Clone for derived variants):
m, err := mask.New(
	mask.WithPlaceholder("[REDACTED]"),
	mask.WithKey("0123456789abcdef"), // AES-128 (or 24/32 bytes for AES-192/256)
	mask.WithHashSalt("org-pepper"),  // upgrades mask:"hash" to salted HMAC-SHA256
	mask.WithTagNames("log", "mask"), // check `log` tag first, fall back to `mask`
	mask.WithCustomRule("bank_ref", func(v string) string {
		return "REF-" + mask.Last4(v)
	}),
	mask.WithParamRule("pii", func(v, mode string) string {
		return mode + ":" + mask.Last4(v)
	}),
)
if err != nil {
	return err
}

safe := mask.StructWith(m, payment)
audit := m.Sanitize(payment)
```

### 3. Map Key Masking (`WithKeyRules`) & Custom `Redactor` Types

```go
// Mask HTTP headers, webhook payloads, or JSON map[string]any by key name (case-insensitive):
hdrMasker, err := mask.New(mask.WithKeyRules(map[string]string{
	"password":      mask.RuleOmit,
	"authorization": mask.RuleToken,
	"x-user-phone":  mask.RulePhone,
}))
if err != nil {
	return err
}
safeHeaders := mask.StructWith(hdrMasker, headersMap)

// Or implement mask.Redactor on any custom domain type:
type SecretToken string

func (t SecretToken) Redact() any { return mask.Token(string(t)) }
```

### 4. Reversible Encryption (`Encrypt` / `Decrypt`)

```go
const key = "0123456789abcdef" // 16, 24, or 32 bytes

enc, err := mask.Encrypt("sensitive-session-id", key)
if err != nil {
	return err
}
plain, err := mask.Decrypt(enc, key)
if err != nil {
	return err
}
```

---

## Compatibility & Guarantees

| Aspect | Guarantee |
| :--- | :--- |
| **Zero External Dependencies** | Uses Go standard library exclusively (`crypto/aes`, `crypto/cipher`, `crypto/hmac`, `crypto/sha256`, `net/netip`, `net/url`, `reflect`). |
| **Useful Zero Value** | `var m mask.Masker` is ready to use with default settings (`mask` tag, `"***"`, max depth `32`) — never leaks plaintext or panics. |
| **Embedded Struct Parity** | `Sanitize` flattens exported and unexported anonymous embedded structs like `encoding/json` (outer fields shadow inner; explicit `json` tags stay nested). In `Struct`, unexported anonymous embedded pointers (e.g., `*secret`) cannot be replaced by Go `reflect` without `unsafe` — embed by value, export the embedded pointer type, or use `Sanitize`. |
| **Tagged Containers & Non-Mutating Clones** | `Struct` and `StructWith` allocate fresh copies of structs, pointers, slices, arrays, and maps (including element-wise masking on tagged `[]string`, `map[string]string`, and `http.Header`); inputs are never modified. |
| **Sentinel Errors (`errors.Is`)** | Every validation and cryptographic error wraps an exported sentinel (`ErrInvalidKey`, `ErrInvalidCiphertext`, `ErrDecryptFailed`, `ErrInvalidOption`, `ErrInvalidRule`). |
| **Fail-Closed & Fuzz-Tested** | Unrecognized rules, tagged structs, incompatible `Redactor` return types, and values exceeding `MaxDepth` fail closed (`"***"` in `Sanitize`, zero value in `Struct`). Structural directives (`omit`, `full`, `mask`, `true`) cannot be overridden. Every built-in masker is fuzz-tested (`FuzzMaskers`) to guarantee zero panics and valid UTF-8 output. |
| **Security Notes** | Prefer `WithHashSalt` (`HMAC-SHA256`) in production for low-entropy PII (`phone`, `ssn`, `dob`, `id`) to prevent brute-force rainbow tables. For URLs with secrets in path segments (e.g., Slack/Telegram webhooks), use `mask:"full"` or `mask:"token"` instead of `mask:"url"`. |
| **Nil Pointer, Cycle & Depth Safety** | `nil` pointers stay `nil`; cyclic pointers emit `"<cycle>"` in `Sanitize` and preserve topology in `Struct`; recursion stops safely at `MaxDepth` (default `32`). |
| **Plain Struct Fast Path** | Types without sensitive tags (including `time.Time`) are cached on first inspection and bypass sanitization completely. |
| **Concurrency Safety** | Every package-level function, global rule registration, and `*Masker` instance is safe for concurrent use across goroutines. |

---

## Benchmarks

Measured on **AMD Ryzen 7 5800H** (`linux/amd64`, Go 1.27.4):

| Operation | Time/op | Memory/op | Allocs/op |
| :--- | :---: | :---: | :---: |
| `mask.Email` | **41.2 ns/op** | 16 B/op | **1** |
| `mask.SSN` | **53.5 ns/op** | 16 B/op | **1** |
| `mask.Phone` | **62.4 ns/op** | 16 B/op | **1** |
| `mask.Address` | **62.6 ns/op** | 16 B/op | **1** |
| `mask.DOB` | **64.8 ns/op** | 16 B/op | **1** |
| `mask.MAC` | **69.2 ns/op** | 24 B/op | **1** |
| `mask.Card` | **73.9 ns/op** | 24 B/op | **1** |
| `mask.IP` | **80.2 ns/op** | 16 B/op | **1** |
| `mask.Name` | **108 ns/op** | 16 B/op | **1** |
| `mask.Token` | **108 ns/op** | 24 B/op | **1** |
| `mask.IBAN` | **114 ns/op** | 32 B/op | **1** |
| `mask.Hash` | **124 ns/op** | 24 B/op | **1** |
| `mask.URL` | **628 ns/op** | 256 B/op | **3** |
| `Sanitize` (plain struct fast path) | **61.6 ns/op** | 48 B/op | **1** |
| `Struct` (8-field sensitive struct clone) | **1,186 ns/op** | 664 B/op | **9** |
| `BenchmarkParallel/Phone` (16 threads) | **8.4 ns/op** (~119M ops/s) | 16 B/op | **1** |
| `BenchmarkParallel/Struct` (16 threads) | **177 ns/op** (~5.65M structs/s) | 520 B/op | **8** |

Reproduce locally:

```bash
go test -bench=. -benchmem ./mask
go test -fuzz=FuzzMaskers -fuzztime=5s ./mask
```

---

## API Reference

### Direct String Maskers & Encryption

| Signature | Description |
| :--- | :--- |
| `Phone(s string) string` | Masks middle digits of E.164 and local phone numbers. |
| `Email(s string) string` | Masks email local part while keeping first rune and domain. |
| `Card(s string) string` | PCI-DSS PAN masking (first 6 + last 4 digits, preserving separators). |
| `Token(s string) string` | Masks API keys, JWTs, and `Bearer`/`Basic`/`Token`/`ApiKey` headers. |
| `Name(s string) string` | Unicode-safe per-word initial masking for personal names. |
| `IP(s string) string` | Anonymizes IPv4, IPv6, IPv4-mapped IPv6, and `host:port` addresses. |
| `URL(s string) string` | Masks URL/DSN userinfo, query parameter values, and fragments. |
| `ID(s string) string` | Masks national IDs, CCCD, passports, and tax IDs (first 2 + last 3). |
| `Address(s string) string` | HIPAA / GDPR postal address masking (coarse region + 3-digit ZIP truncation). |
| `SSN(s string) string` | US SSA / IRS / NIST Social Security Number masking (last 4 digits only). |
| `IBAN(s string) string` | ISO 13616 / SEPA bank account masking (country + check digits + last 4). |
| `DOB(s string) string` | HIPAA Safe Harbor & ISO 8601 date of birth masking (4-digit birth year only). |
| `MAC(s string) string` | IEEE 802 hardware address masking (24-bit vendor OUI preserved, NIC masked). |
| `First4(s string) string` / `Last4(s string) string` | Retains first 4 or last 4 runes (`"***"` when `<= 4` runes). |
| `Keep(s string, keepHead, keepTail int) string` | Retains custom leading/trailing rune counts (`"***"` when nothing to mask). |
| `Hash(s string) string` / `HMAC(s, salt string) string` | Deterministic SHA-256 (`sha256:...`) or salted HMAC-SHA256 (`hmac:...`) pseudonymization. |
| `Apply(value, rule string) string` | Dispatches a masking rule by name (fails closed to `"***"`). |
| `Encrypt(plaintext, key string) (string, error)` | Encrypts with AES-128/192/256-GCM to base64(`nonce \|\| ciphertext`). |
| `Decrypt(encoded, key string) (string, error)` | Decrypts a base64 AES-GCM value produced by `Encrypt` or `WithKey`. |
| `RegisterRule(name string, fn RuleFunc) error` | Registers a custom rule globally across `mask` and `logger`. |
| `RegisterParamRule(name string, fn ParamRuleFunc) error` | Registers a parameterized rule globally (e.g., `mask:"pii:strict"`). |
| `UnregisterRule(name string)` | Removes a globally registered rule and invalidates caches. |

### `Masker` & Struct/Map Sanitization

| Signature | Description |
| :--- | :--- |
| `New(opts ...Option) (*Masker, error)` | Constructs a validated, concurrent-safe `*Masker`. |
| `(*Masker).Clone(opts ...Option) (*Masker, error)` | Copies a `*Masker` with additional options applied without mutating the source. |
| `WithPlaceholder(placeholder string) Option` | Overrides full-redaction placeholder (default `"***"`). |
| `WithKey(key string) Option` | Sets 16-, 24-, or 32-byte AES-GCM key for `full` fields. |
| `WithHashSalt(salt string) Option` | Upgrades `hash` rule from SHA-256 to salted HMAC-SHA256. |
| `WithTagNames(tags ...string) Option` | Sets ordered struct tag keys to inspect (default `"mask"`). |
| `WithCustomRule(name string, fn RuleFunc) Option` | Registers a custom masking rule on the `*Masker`. |
| `WithParamRule(name string, fn ParamRuleFunc) Option` | Registers a parameterized custom rule on the `*Masker`. |
| `WithKeyRules(rules map[string]string) Option` | Enables case-insensitive key-based masking/omission for Go maps. |
| `WithMaxDepth(depth int) Option` | Sets maximum recursion depth (default `32`). |
| `Redactor` (`Redact() any`) | Interface allowing custom types to control their own redacted representation. |
| `Sanitize(value any) any` / `(*Masker).Sanitize(value any) any` | Recursively sanitizes structs/maps into JSON-safe values (`omit` & `json:"-"` excluded). |
| `Struct[T any](v T) T` / `StructWith[T any](m *Masker, v T) T` | Returns a non-mutating sanitized clone preserving concrete type `T`. |
| `(*Masker).Apply(value, rule string) string` | Applies a built-in, custom, or registered rule using the masker's settings. |
| `(*Masker).HasSensitiveFields(t reflect.Type) bool` | Cached check reporting whether `t` contains any sensitive tags, keys, or `Redactor`s. |

### Sentinel Errors

| Error | Returned When |
| :--- | :--- |
| `ErrInvalidKey` | AES encryption key is empty or length is not 16, 24, or 32 bytes. |
| `ErrInvalidCiphertext` | Base64 decoding fails or decoded ciphertext is shorter than the GCM nonce. |
| `ErrDecryptFailed` | AES-GCM authentication or decryption fails (wrong key or tampered data). |
| `ErrInvalidOption` | An `Option` argument passed to `New` or `Clone` is invalid. |
| `ErrInvalidRule` | A rule name or function passed to `RegisterRule` / `RegisterParamRule` is invalid. |

---

## Examples

- **Testable GoDoc examples**: [`example_test.go`](../example_test.go) — verified via `go test -v -run '^Example' ./mask`
- **Runnable CLI showcase**: [`example/main.go`](./example/main.go)

```bash
go run ./mask/docs/example
```
