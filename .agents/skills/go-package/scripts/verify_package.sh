#!/usr/bin/env bash
# Copyright (c) 2026 WhatLabs
#
# Verify a Go package in what-sdk-go against the go-package skill.
# Usage:
#   ./.agents/skills/go-package/scripts/verify_package.sh <pkg>
#   MIN_COVERAGE=100 ./.agents/skills/go-package/scripts/verify_package.sh jsonx

set -euo pipefail

if [ "$#" -lt 1 ]; then
	echo "Usage: $0 <package-dir> (e.g., jsonx, logger, utils)" >&2
	exit 1
fi

PKG="${1#./}"
PKG="${PKG%/}"
MIN_COVERAGE="${MIN_COVERAGE:-90}"
EXPECTED_HEADER="// Copyright (c) 2026 WhatLabs"

if [ ! -d "$PKG" ]; then
	echo "Error: package directory '$PKG' not found" >&2
	exit 1
fi

GOBIN="$(go env GOBIN)"
if [ -z "$GOBIN" ]; then
	GOBIN="$(go env GOPATH)/bin"
fi
export PATH="$GOBIN:$PATH"

TMP_COV="$(mktemp)"
trap 'rm -f "$TMP_COV"' EXIT

echo "==> [1/9] Copyright header check ($PKG)"
while IFS= read -r file; do
	first_line="$(head -n 1 "$file")"
	if [ "$first_line" != "$EXPECTED_HEADER" ]; then
		echo "FAIL: $file has header '$first_line', want '$EXPECTED_HEADER'" >&2
		exit 1
	fi
done < <(find "$PKG" -name '*.go' -not -path '*/mocks/*' | sort)
echo "OK"

echo "==> [2/9] Formatting & imports ($PKG)"
UNFMT="$(gofmt -s -l "$PKG")"
if [ -n "$UNFMT" ]; then
	echo "FAIL: unformatted files:" >&2
	echo "$UNFMT" >&2
	exit 1
fi
if command -v goimports >/dev/null 2>&1; then
	UNIMP="$(goimports -local github.com/whatlabs/what-sdk-go -l "$PKG")"
	if [ -n "$UNIMP" ]; then
		echo "FAIL: unsorted imports:" >&2
		echo "$UNIMP" >&2
		exit 1
	fi
fi
echo "OK"

echo "==> [3/9] Build & cross-compile ($PKG)"
go build "./$PKG/..."
GOOS=linux GOARCH=arm64 go build "./$PKG/..."
GOOS=darwin GOARCH=arm64 go build "./$PKG/..."
GOOS=linux GOARCH=386 go build "./$PKG/..."
GOOS=linux GOARCH=riscv64 go build "./$PKG/..."
echo "OK"

HAS_BUILD_TAGS=0
if grep -rq --include='*.go' --exclude-dir=mocks '^//go:build ' "$PKG" 2>/dev/null; then
	HAS_BUILD_TAGS=1
fi

echo "==> [4/9] go vet & golangci-lint ($PKG)"
go vet "./$PKG/..."
if command -v golangci-lint >/dev/null 2>&1; then
	golangci-lint run "./$PKG/..."
	if [ "$HAS_BUILD_TAGS" -eq 1 ]; then
		GOARCH=386 golangci-lint run "./$PKG/..."
	fi
fi
echo "OK"

echo "==> [5/9] Modernize checks (go fix + gopls) ($PKG)"
FIX_DIFF="$(go fix -diff "./$PKG/...")"
if [ -n "$FIX_DIFF" ]; then
	echo "FAIL: go fix suggestions found:" >&2
	echo "$FIX_DIFF" >&2
	exit 1
fi
if command -v gopls >/dev/null 2>&1; then
	GOFILES=()
	while IFS= read -r f; do
		GOFILES+=("$f")
	done < <(find "$PKG" -name '*.go' -not -path '*/mocks/*' | sort)
	if [ "${#GOFILES[@]}" -gt 0 ]; then
		GOPLS_ISSUES="$(gopls check -severity=hint "${GOFILES[@]}" | sed 's/ \[[^]]*\]$//' | sort -u)"
		if [ -n "$GOPLS_ISSUES" ]; then
			echo "FAIL: gopls diagnostics found:" >&2
			echo "$GOPLS_ISSUES" >&2
			exit 1
		fi
	fi
fi
echo "OK"

echo "==> [6/9] Security & spelling ($PKG)"
if grep -rn --include='*.go' --exclude-dir=mocks '#nosec' "$PKG" >/dev/null 2>&1; then
	echo "FAIL: #nosec directives are forbidden in $PKG" >&2
	grep -rn --include='*.go' --exclude-dir=mocks '#nosec' "$PKG" >&2
	exit 1
fi
if command -v gosec >/dev/null 2>&1; then
	gosec -quiet -exclude-generated -exclude-dir=docs -exclude-dir=mocks "./$PKG/..."
	if [ "$HAS_BUILD_TAGS" -eq 1 ]; then
		GOARCH=386 gosec -quiet -exclude-generated -exclude-dir=docs -exclude-dir=mocks "./$PKG/..."
	fi
fi
if [ -f "$PKG/docs/README.md" ] && command -v misspell >/dev/null 2>&1; then
	misspell -error "$PKG/docs/README.md"
fi
echo "OK"

echo "==> [7/9] Unit tests & coverage >= ${MIN_COVERAGE}% ($PKG)"
CC_BIN="$(go env CC)"
if [ -n "$CC_BIN" ] && command -v "$CC_BIN" >/dev/null 2>&1; then
	CGO_ENABLED=1 go test -race -count=2 -covermode=atomic -coverprofile="$TMP_COV" "./$PKG"
else
	echo "WARNING: C compiler ($CC_BIN) not found; running tests without -race."
	go test -count=2 -covermode=atomic -coverprofile="$TMP_COV" "./$PKG"
fi
if [ "$HAS_BUILD_TAGS" -eq 1 ] && [ "$(go env GOOS)" = "linux" ] && [ "$(go env GOARCH)" = "amd64" ]; then
	echo "Running fallback GOARCH=386 tests ($PKG)..."
	CGO_ENABLED=0 GOARCH=386 go test -count=1 "./$PKG"
fi
COV="$(go tool cover -func="$TMP_COV" | awk '/^total:/ {gsub("%","",$3); print $3}')"
echo "Coverage: ${COV}% (minimum: ${MIN_COVERAGE}%)"
LC_ALL=C awk -v cov="$COV" -v min="$MIN_COVERAGE" 'BEGIN { if (cov+0 < min+0) exit 1 }'

echo "==> [8/9] Testable GoDoc examples ($PKG)"
if [ -f "$PKG/example_test.go" ]; then
	go test -v -run '^Example' "./$PKG"
else
	echo "Skipped (no $PKG/example_test.go)"
fi

echo "==> [9/9] Runnable CLI example ($PKG)"
if [ -f "$PKG/docs/example/main.go" ]; then
	go run "./$PKG/docs/example" >/dev/null
	echo "OK"
else
	echo "Skipped (no $PKG/docs/example/main.go)"
fi

echo "==> ALL CHECKS PASSED for '$PKG' (coverage: ${COV}%)"
