# Package Documentation (`docs/README.md`) & CLI Example (`docs/example/main.go`) Standard

Reference files: [`jsonx/docs/README.md`](../../../../jsonx/docs/README.md), [`jsonx/docs/example/main.go`](../../../../jsonx/docs/example/main.go).

## Table of Contents

- [1. Package `docs/README.md` (10-Section Standard)](#1-package-docsreadmemd-10-section-standard)
- [2. Runnable CLI Example (`docs/example/main.go`)](#2-runnable-cli-example-docsexamplemaingo)

## 1. Package `docs/README.md` (10-Section Standard)

Every `<pkg>/docs/README.md` follows this exact structure:

```markdown
# `<pkg>` — <Short Descriptive Title>

[![Go Reference](https://pkg.go.dev/badge/github.com/whatlabs/what-sdk-go/<pkg>.svg)](https://pkg.go.dev/github.com/whatlabs/what-sdk-go/<pkg>)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](../../LICENSE)

> One-sentence value proposition highlighting key benefits and guarantees.

[Features](#features) • [Installation](#installation) • [Quick Start](#quick-start) • [Architecture](#architecture) • [Usage](#usage) • [Compatibility](#compatibility--guarantees) • [Migration](#migration) • [Benchmarks](#benchmarks) • [API Reference](#api-reference) • [Examples](#examples)

---

## Features
## Installation
## Quick Start
## Architecture
## Usage
## Compatibility & Guarantees
## Migration              <!-- When replacing stdlib or another library -->
## Benchmarks
## API Reference
## Examples
```

### Content Quality Rules for `docs/README.md`
- **No sloppy snippets**: Never ignore errors with `_ = ...` or write unchecked type assertions (`v.(T)`) in Usage examples. Keep snippets realistic, concise, and copy-paste safe.
- **Visual architecture**: Include a crisp ASCII architecture diagram plus a summary table linking directly to source files (e.g., ``[`sonic.go`](../sonic.go)``).
- **Explicit guarantees**: Document output semantics, buffer/memory safety, error normalization, and concurrency contracts in a dedicated `Compatibility & Guarantees` table.
- **Migration diff**: When replacing stdlib or a popular package, show a 2-line `diff` snippet plus a drop-in mapping table highlighting optional performance upgrades.
- **Real, reproducible benchmarks**:
  - State CPU, OS/arch, Go version, and configuration.
  - Show `ns/op`, `B/op`, `allocs/op`, and speedup vs baseline, plus parallel throughput and the exact `go test -bench=. -benchmem ./<pkg>` command.
  - Never invent numbers — measure directly from `bench_test.go`.
- **Full-signature API Reference**: List exact Go function/method signatures with concise 1-line descriptions grouped by category (not just bare symbol names).
- **Verified links & spelling**: Ensure every relative file link, anchor link, and spelling passes `misspell -error`.

## 2. Runnable CLI Example (`docs/example/main.go`)

Every `<pkg>/docs/example/main.go` must follow the `main()` → `run() error` pattern:

```go
// Copyright (c) 2026 WhatLabs

// Command example demonstrates the key features of the <pkg> package.
//
// Run with:
//
//	go run ./<pkg>/docs/example
package main

import (
	"fmt"
	"log"
)

// Sample domain models used across the examples.
type (
	// ...
)

type section struct {
	title string
	run   func() error
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("<pkg> example failed: %v", err)
	}
}

func run() error {
	sections := []section{
		{"Basic Usage", demoBasic},
		// ...
	}

	for i, s := range sections {
		fmt.Printf("\n[%d/%d] %s\n", i+1, len(sections), s.title)
		if err := s.run(); err != nil {
			return fmt.Errorf("%s: %w", s.title, err)
		}
	}
	return nil
}

func demoBasic() error {
	// Self-contained demonstration; wrap errors with %w, never call log.Fatal here.
	return nil
}
```

### Quality Rules for `docs/example/main.go`
- **Single exit point**: Only `main()` calls `log.Fatalf`. Every `demo*()` returns `error` wrapped with `%w` (`errorlint`).
- **Structured `sections` slice**: Auto-numbers `[1/N] ... [N/N]` and prints uniform headers — never hardcode section numbers or manual `\n\n` spacing inside helpers.
- **Self-contained demos**: Each `demo*()` function should be readable and copy-pasteable on its own, with cyclomatic complexity `<= 15`.
- **Zero ignored errors**: Check every error and every type assertion (`val, ok := x.(T)`), including asserting that expected error demos actually trigger the expected error types.
- **Clean verification**: Must compile cleanly, pass `golangci-lint`, `go fix -diff`, and `gopls check`, and exit `0` via `go run ./<pkg>/docs/example` across all supported architectures.
