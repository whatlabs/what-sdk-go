# WhatSDK Go

<div align="center">

**A collection of high-performance, production-ready Go packages with minimal dependencies.**

[![Go Version](https://img.shields.io/badge/Go-1.27.4+-00ADD8?style=flat&logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)

[**Quick Start**](#quick-start) • [**Packages**](#packages) • [**Code Quality & Make**](#code-quality--make-targets) • [**Contributing**](./CONTRIBUTING.md)

</div>

---

## Packages

| Package | Description | Highlights |
| :--- | :--- | :--- |
| **[jsonx](./jsonx)** | `encoding/json`-compatible codec | Compile-time Sonic (`amd64`/`arm64`) & `goccy/go-json` fallback, 100% stdlib output/error/`Token` parity, 0-alloc `UnmarshalString`, `AppendMarshal`, 100% coverage |
| **[mask](./mask)** | Zero-dependency PII masking & redaction | 100% stdlib, international-standard `Phone`/`Email`/`Address`/`DOB`/`Card` (PCI-DSS)/`IBAN` (ISO 13616)/`SSN`/`ID`/`Name`/`IP`/`MAC` (IEEE 802)/`URL`/`Token`/`Keep`/`Hash`/`HMAC`, global & per-instance custom/param rules, map `WithKeyRules`, `Redactor`, `Struct[T]` & `Sanitize`, AES-GCM `Encrypt`/`Decrypt`, 100% coverage |
| **[logger](./logger)** | Structured logging (`sync` + `async`) | ~2.5M logs/sec, 2 allocs/op, JSON & Console encoders, `log:"mask"` / `log:"omit"` sensitive field protection |
| **[utils](./utils)** | Logger support utilities | `os.Root` traversal-safe file opening (`OpenFileSecurely`), module-relative caller paths (`GetShortPath`, `FindModuleRoot`) |

> Each package includes dedicated documentation in `<package>/docs/README.md` and runnable examples in `<package>/docs/example/`.

---

## Quick Start

### 1. Install

```bash
go get github.com/whatlabs/what-sdk-go/jsonx
go get github.com/whatlabs/what-sdk-go/mask
go get github.com/whatlabs/what-sdk-go/logger
```

### 2. Use in your application

```go
package main

import (
	"fmt"
	"log"

	"github.com/whatlabs/what-sdk-go/jsonx"
	"github.com/whatlabs/what-sdk-go/logger"
)

type User struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func main() {
	undo := logger.InitProductionLogger()
	defer undo()

	data, err := jsonx.Marshal(User{ID: 42, Name: "Alice"})
	if err != nil {
		log.Fatal(err)
	}

	logger.Infow("User serialized", "engine", jsonx.Engine(), "payload", string(data))
	fmt.Printf("engine=%s json=%s\n", jsonx.Engine(), data)
}
```

### 3. Run examples

```bash
go run ./jsonx/docs/example
go run ./mask/docs/example
go run ./logger/docs/example
```

---

## Project Structure

```text
what-sdk-go/
├── .agents/                 # Workspace agent rules, lifecycle hooks, 14 skills & audit scripts
├── .github/                 # Dependabot config & GitHub Actions (CI, auto-merge)
├── .golangci.yml            # golangci-lint v2 configuration
├── .editorconfig            # Consistent formatting across editors
├── AGENTS.md                # AI agent rules & hard boundaries
├── CONTRIBUTING.md          # Package layout, test, benchmark & docs standard
├── Makefile                 # Unified build, test, lint, and security targets
├── jsonx/                   # Architecture-aware high-performance JSON codec
│   └── docs/                #   Package guide (README.md) & runnable example
├── mask/                    # Zero-dependency PII masking & struct redaction
│   └── docs/                #   Package guide (README.md) & runnable example
├── logger/                  # High-performance structured logging package
│   ├── docs/                #   Package guide (README.md) & runnable example
│   └── mocks/               #   Generated GoMock implementations
└── utils/                   # Secure file I/O and path utilities supporting logger
    └── docs/                #   Package guide (README.md)
```

---

## Code Quality & Make Targets

Install all required quality & code-generation tools once:

```bash
make tools-install
make tools-check
```

Run checks:

```bash
# Workflows
make pre-push         # One-command full workflow: auto-fix + full CI verification (fix -> ci)
make fix              # Auto-fix dependencies, modernizations, lint issues, formatting, and imports
make check            # Fast read-only pre-commit checks (fmt-check, deps-check, build, lint, modernize-check, test, security)
make ci               # Full read-only CI pipeline (fmt-check, deps-check, build, lint, modernize-check, test-race, test-cover-check, security)

# Build & Maintenance
make build            # Compile all packages (including examples and mocks)
make generate         # Run go generate ./... (e.g., mocks)
make clean            # Remove reports, temporary logs, and test cache

# Dependencies
make deps-tidy        # Tidy go.mod/go.sum and verify checksums
make deps-check       # Verify go.mod/go.sum are tidy and valid (read-only)
make deps-update      # Update all dependencies to latest versions

# Formatting & Lint
make fmt              # Format Go files (gofmt -s) and organize imports (goimports)
make fmt-check        # Verify formatting and import order without modifying files
make vet              # Run go vet ./...
make lint             # Run golangci-lint (configured via .golangci.yml)
make lint-fix         # Run golangci-lint with auto-fix enabled
make modernize        # Apply Go modernizers (go fix + gopls b.Loop() quickfix)
make modernize-check  # Verify code is modernized (go fix -diff + gopls hints incl. b.Loop())
make agents-check     # Verify .agents/ rules, hooks, skills, links, and docs

# Testing & Benchmarks
make test             # Run unit tests (supports TEST_FLAGS="-v -run ...")
make test-race        # Run unit tests with race detector (-race -count=2)
make test-cover       # Generate coverage summary + HTML report -> code_report/coverage.html
make test-cover-check # Enforce minimum coverage threshold (default: MIN_COVERAGE=80)
make bench            # Run benchmarks -> code_report/benchmark.txt

# Security
make security         # Run all security checks (security-gosec + security-vuln)
make security-gosec   # Run gosec static security scanner -> code_report/security-report.json
make security-vuln    # Run govulncheck vulnerability scanner

make help             # List all targets grouped by category
```

---

## License

MIT License — see [LICENSE](./LICENSE).
