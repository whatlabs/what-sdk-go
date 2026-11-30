---
name: go-security
description: >-
  Security engineering and vulnerability prevention for what-sdk-go covering
  injection (SQL, command, XSS, SSRF), cryptography, path traversal (os.Root),
  HTTP security headers, cookies, secrets management, memory safety, PII
  redaction in logs, STRIDE/DREAD threat modeling, gosec SAST, govulncheck,
  race detection, and fuzzing. Use when writing, reviewing, or auditing Go code
  for security, or when touching crypto, file or network I/O, secrets, user
  input, PII, or authentication.
license: MIT
metadata:
  author: whatlabs
  version: "1.0.0"
  category: go-engineering
---

# Go Security (`what-sdk-go`)

Defense-in-depth security engineering for Go: validate at trust boundaries, fail closed by default, use vetted stdlib cryptography and scoped filesystem APIs, and verify every change with `gosec`, `govulncheck`, `-race`, and fuzz testing.

---

## Quick Reference

| Severity | Vulnerability | Defense | Standard / `what-sdk-go` Solution |
| :--- | :--- | :--- | :--- |
| Critical | SQL Injection | Separate SQL structure from data with placeholders | `database/sql` parameterized queries (`?` / `$1`) |
| Critical | Command Injection | Pass arguments separately; never invoke a shell with user input | `exec.Command(bin, arg1, arg2)` |
| Critical | Hardcoded Secrets / Weak Crypto | Externalize secrets; use authenticated encryption & CSPRNG | `crypto/aes` GCM, `crypto/rand`, [`mask.Encrypt`](../../../mask) |
| High | XSS / Template Injection | Auto-escape untrusted content by context | `html/template` |
| High | Path Traversal & Symlinks | Confine file access to an allowed directory root | Go 1.24+ `os.Root`, [`utils.OpenFileSecurely`](../../../utils) |
| High | PII & Secret Leaks in Logs | Redact credentials, tokens, and PII fail-closed before emission | [`mask/`](../../../mask) & [`logger/`](../../../logger) tags |
| High | Race Conditions & `unsafe` Bugs | Synchronize shared state; avoid `unsafe` and integer overflows | `sync.Mutex`, `sync/atomic`, `go test -race` |
| Medium | Timing Attacks | Constant-time equality for MACs, tokens, and secrets | `crypto/subtle.ConstantTimeCompare` |
| Medium | HTTP / Cookie / SSRF Weaknesses | Enforce TLS 1.2+, security headers, `HttpOnly`/`Secure`/`SameSite`, IP allowlists | `net/http`, `crypto/tls`, custom `DialContext` |
| Medium | DoS / Resource Exhaustion | Bound body sizes, timeouts, recursion depth, and pool caps | `http.MaxBytesReader`, `ReadHeaderTimeout`, `WithMaxDepth` |

### Severity & DREAD Alignment

| Level | DREAD | Action |
| :--- | :---: | :--- |
| **Critical** | `8.0–10.0` | RCE, full breach, credential/PII leak, fail-open bypass — fix immediately |
| **High** | `6.0–7.9` | Auth bypass, broken crypto, path traversal, race — fix before merge |
| **Medium** | `4.0–5.9` | Partial exposure, session/header weakness, defense gap — fix promptly |
| **Low** | `1.0–3.9` | Minor info disclosure, hardening deviation — fix opportunistically |

---

## Key Rules & Patterns

### 1. Security Thinking Model & Threat Modeling (STRIDE)
Before writing or reviewing code touching untrusted inputs, ask:
1. **Trust boundaries**: Where does untrusted data enter (HTTP requests, headers, files, env vars, third-party payloads)?
2. **Attacker control**: Which inputs reach sensitive sinks (SQL, `exec`, templates, file paths, crypto, reflection/recursion, logs)?
3. **Blast radius**: If this guard fails, does the code **fail closed** (redact/reject/zero) or fail open (leak plaintext/bypass auth)?

Evaluate boundary crossings against **STRIDE** (**S**poofing, **T**ampering, **R**epudiation, **I**nformation Disclosure, **D**enial of Service, **E**levation of Privilege) and prioritize with **DREAD** (see [threat-modeling.md](./references/threat-modeling.md)).

### 2. Trace Full Data Flow Before Reporting
Never judge a snippet in isolation during security audits:
- Trace variable origin back to the trust boundary (user input vs constant vs internal-only).
- Check upstream validation, parsing, middleware, or sanitization layers.
- Adjust severity rather than dismissing defense-in-depth findings; document intentional exceptions clearly in review notes.

### 3. Common Mistakes & Anti-Patterns
- **Never use `math/rand` for security tokens or nonces** — always use `crypto/rand`.
- **Never compare secrets with `==`** — use `crypto/subtle.ConstantTimeCompare`.
- **Never use AES-ECB/CBC without authentication or MD5/SHA-1 for passwords** — use AES-GCM and Argon2id/bcrypt.
- **Never ignore cryptographic or redaction errors** — always fail closed.
- **Never trust client-supplied identity headers** (`X-Forwarded-For`, `X-Is-Admin`) or client-side authorization.
- **Never return raw internal errors or stack traces externally** — return generic messages and log technical details server-side (redacted).

### 4. `what-sdk-go` Alignment
- **Zero `// #nosec` policy**: Per [AGENTS.md](../../../AGENTS.md), never add `// #nosec` suppressions — fix the underlying security, casting, or `unsafe` issue cleanly.
- **Avoid `unsafe`**: Prefer safe Go or vetted backend APIs (as in [`jsonx/`](../../../jsonx) and [`mask/`](../../../mask)).
- **Reuse repo security primitives**: Use [`mask/`](../../../mask) for PII masking, salted `HMAC`, and AES-GCM redaction; use [`utils.OpenFileSecurely`](../../../utils) (`os.Root`) for traversal-safe file opening.
- **Standalone security CLIs**: Run `gosec` and `govulncheck` via `make security` (installed into `GOBIN` via `make tools-install`) — never add scanner tools to `go.mod`.

---

## Verification & Enforcement

```bash
# Full security scan via Makefile (gosec + govulncheck)
make security

# Direct commands (must report Nosec: 0, Issues: 0 and 0 vulnerabilities)
gosec -exclude-generated -exclude-dir=docs -exclude-dir=mocks ./...
govulncheck ./...
golangci-lint run ./...

# Concurrency & adversarial input verification
go test -race -count=2 ./...
go test -fuzz=Fuzz -fuzztime=5s ./...

# Per-package 9-step gate (includes #nosec ban + gosec)
./.agents/skills/go-package/scripts/verify_package.sh <pkg>
```

---

## References & Helpers

- [Security Review Checklist](./references/checklist.md)
- [Threat Modeling (STRIDE, DREAD, OWASP Top 10)](./references/threat-modeling.md)
- [Security Architecture & Anti-Patterns](./references/architecture.md)
- [Cryptography, Key Derivation & TLS](./references/cryptography.md)
- [Injection Prevention (SQL, Command, Template, XSS, SSRF)](./references/injection.md)
- [Filesystem Security (`os.Root`, Symlinks, Zip Bombs, Permissions)](./references/filesystem.md)
- [Network & Web Security (SSRF, Redirects, Headers, Timing)](./references/network.md)
- [Cookie Security (`Secure`, `HttpOnly`, `SameSite`)](./references/cookies.md)
- [Memory Safety (Integer Overflow, Aliasing, `unsafe`)](./references/memory-safety.md)
- [Secrets Management](./references/secrets.md)
- [Logging Security (PII Redaction & Log Injection)](./references/logging.md)
- [Third-Party Data Leaks & Privacy Compliance](./references/third-party.md)

---

## Related Skills

- [go-package](../go-package/SKILL.md) — zero-`#nosec` enforcement, package layout, and 9-step verifier script
- [go-error-handling](../go-error-handling/SKILL.md) — fail-closed error handling, panic recovery, and safe boundary errors
- [go-testing](../go-testing/SKILL.md) — fuzzing, `-race`, `testing/synctest`, and adversarial regression tests
- [git-workflow](../git-workflow/SKILL.md) — focused `fix(<scope>):` security commits and Pull Requests
