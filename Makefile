# ==============================================================================
# Configuration
# ==============================================================================

SHELL         := /usr/bin/env bash
.SHELLFLAGS   := -eu -o pipefail -c

GO            ?= go
MODULE        := $(shell $(GO) list -m)
PKGS          := $(shell $(GO) list ./... | grep -vE '/(example|examples|mocks|docs)$$' | grep -vE '/docs/')

REPORT_DIR    := code_report
COVER_OUT     := $(REPORT_DIR)/coverage.out
COVER_HTML    := $(REPORT_DIR)/coverage.html
BENCH_OUT     := $(REPORT_DIR)/benchmark.txt
SECURITY_JSON := $(REPORT_DIR)/security-report.json

MIN_COVERAGE  ?= 80
TEST_FLAGS    ?=
BENCH_FLAGS   ?= -bench=. -benchmem

# Tool binaries (prefer PATH, fallback to GOBIN / GOPATH/bin)
GOBIN         := $(or $(shell $(GO) env GOBIN),$(shell $(GO) env GOPATH)/bin)
GOIMPORTS     ?= $(or $(shell command -v goimports 2>/dev/null),$(GOBIN)/goimports)
GOLANGCI_LINT ?= $(or $(shell command -v golangci-lint 2>/dev/null),$(GOBIN)/golangci-lint)
GOPLS         ?= $(or $(shell command -v gopls 2>/dev/null),$(GOBIN)/gopls)
GOSEC         ?= $(or $(shell command -v gosec 2>/dev/null),$(GOBIN)/gosec)
GOVULNCHECK   ?= $(or $(shell command -v govulncheck 2>/dev/null),$(GOBIN)/govulncheck)
MOCKGEN       ?= $(or $(shell command -v mockgen 2>/dev/null),$(GOBIN)/mockgen)

.DEFAULT_GOAL := help

##@ General

.PHONY: help
help: ## Show available Makefile targets
	@awk 'BEGIN {FS = ":[^#]*## "; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} \
		/^[a-zA-Z0-9_-]+:[^#]*## / { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 } \
		/^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) }' $(MAKEFILE_LIST)

##@ Workflows

.PHONY: fix
fix: deps-tidy modernize lint-fix fmt ## Auto-fix dependencies, modernizations, lint issues, formatting, and imports

.PHONY: check
check: fmt-check deps-check build lint modernize-check test security agents-check ## Run fast read-only pre-commit checks

.PHONY: ci
ci: fmt-check deps-check build lint modernize-check test-race test-cover-check security agents-check ## Run full read-only CI pipeline

.PHONY: pre-push
pre-push: fix ci ## Auto-fix and run full CI verification before pushing

##@ Setup

.PHONY: tools-install
tools-install: ## Install required Go lint, security, and codegen tools
	@echo "==> Installing Go tools into $(GOBIN)..."
	$(GO) install golang.org/x/tools/cmd/goimports@latest
	$(GO) install golang.org/x/tools/gopls@latest
	$(GO) install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
	$(GO) install github.com/securego/gosec/v2/cmd/gosec@latest
	$(GO) install golang.org/x/vuln/cmd/govulncheck@latest
	$(GO) install go.uber.org/mock/mockgen@latest
	@echo "==> All tools installed successfully."

.PHONY: tools-check
tools-check: ## Verify all required Go tools are installed
	@echo "==> Checking required Go tools..."
	@missing=0; \
	for tool in "$(GOIMPORTS)" "$(GOPLS)" "$(GOLANGCI_LINT)" "$(GOSEC)" "$(GOVULNCHECK)" "$(MOCKGEN)"; do \
		if command -v "$$tool" >/dev/null 2>&1; then \
			printf "  [OK]      %s\n" "$$tool"; \
		else \
			printf "  [MISSING] %s\n" "$$tool"; \
			missing=1; \
		fi; \
	done; \
	if [ "$$missing" -ne 0 ]; then \
		echo "Missing required tools. Run 'make tools-install' to install them."; \
		exit 1; \
	fi

##@ Build & Maintenance

.PHONY: build
build: ## Compile all packages (including examples and mocks)
	@echo "==> Building all packages..."
	@$(GO) build ./...

.PHONY: generate
generate: ## Run go generate across all packages (e.g., mocks)
	@echo "==> Running go generate..."
	@PATH="$(GOBIN):$$PATH" $(GO) generate ./...
	@echo "==> Code generation completed."

.PHONY: clean
clean: ## Remove generated reports, temporary logs, and test cache
	@echo "==> Cleaning reports, logs, and test cache..."
	@rm -rf $(REPORT_DIR) log
	@$(GO) clean -testcache

##@ Dependencies

.PHONY: deps-tidy
deps-tidy: ## Tidy go.mod/go.sum and verify module checksums
	@echo "==> Tidying and verifying Go module dependencies..."
	@$(GO) mod tidy
	@$(GO) mod verify

.PHONY: deps-check
deps-check: ## Verify go.mod/go.sum are tidy and valid (read-only)
	@echo "==> Checking Go module dependencies..."
	@$(GO) mod tidy -diff
	@$(GO) mod verify

.PHONY: deps-update
deps-update: ## Update all module dependencies to latest versions
	@echo "==> Updating all Go module dependencies..."
	@$(GO) get -u ./...
	@$(GO) mod tidy
	@$(GO) mod verify
	@echo "==> Dependencies updated successfully."

##@ Formatting

.PHONY: fmt
fmt: ## Format Go files (gofmt -s) and organize imports (goimports)
	@echo "==> Formatting Go files and organizing imports..."
	@gofmt -s -w .
	@$(GOIMPORTS) -local $(MODULE) -w .

.PHONY: fmt-check
fmt-check: ## Verify formatting and import order without modifying files
	@echo "==> Checking formatting and import order..."
	@unformatted="$$(gofmt -s -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted files (run 'make fmt'):"; \
		echo "$$unformatted"; \
		exit 1; \
	fi
	@misordered="$$($(GOIMPORTS) -local $(MODULE) -l .)"; \
	if [ -n "$$misordered" ]; then \
		echo "Files with unorganized imports (run 'make fmt'):"; \
		echo "$$misordered"; \
		exit 1; \
	fi

##@ Lint & Quality

.PHONY: vet
vet: ## Run go vet static analyzer
	@echo "==> Running go vet..."
	@$(GO) vet ./...

.PHONY: lint
lint: ## Run golangci-lint (configured via .golangci.yml)
	@echo "==> Running golangci-lint..."
	@$(GOLANGCI_LINT) run ./...

.PHONY: lint-fix
lint-fix: ## Run golangci-lint with auto-fix enabled
	@echo "==> Running golangci-lint --fix..."
	@$(GOLANGCI_LINT) run --fix ./...

.PHONY: modernize
modernize: ## Apply Go modernizers (go fix + gopls b.Loop() quickfix)
	@echo "==> Applying Go modernizers..."
	@$(GO) fix ./...
	@find . -name '*.go' -not -path '*/mocks/*' -not -path './code_report/*' | sort | xargs $(GOPLS) check -severity=hint \
		| awk -F: '/b\.N can be modernized using b\.Loop\(\)/ { sub(/-.*/, "", $$3); print $$1 ":" $$2 ":" $$3 }' \
		| sort -u | sort -t: -k1,1 -k2,2rn \
		| while IFS= read -r loc; do \
			[ -n "$$loc" ] && $(GOPLS) codeaction -w -exec -kind=quickfix -title="Replace b\.N with b\.Loop\(\)" "$$loc"; \
		done

.PHONY: modernize-check
modernize-check: ## Verify code is modernized (go fix -diff + gopls hints incl. b.Loop())
	@echo "==> Checking Go modernizations..."
	@$(GO) fix -diff ./...
	@issues="$$(find . -name '*.go' -not -path '*/mocks/*' -not -path './code_report/*' | sort | xargs $(GOPLS) check -severity=hint | sed 's/ \[[^]]*\]$$//' | sort -u)"; \
	if [ -n "$$issues" ]; then \
		echo "Modernization / gopls diagnostics found (run 'make modernize'):"; \
		echo "$$issues"; \
		exit 1; \
	fi

.PHONY: agents-check
agents-check: ## Verify .agents/ rules, hooks, skills, links, and docs
	@echo "==> Verifying .agents/ customizations and documentation..."
	@python3 -B ./.agents/scripts/verify_agent.py

##@ Testing & Benchmarks

.PHONY: test
test: ## Run unit tests
	@echo "==> Running unit tests..."
	@$(GO) test -count=1 $(TEST_FLAGS) $(PKGS)

.PHONY: test-race
test-race: ## Run unit tests with race detector (-race -count=2)
	@echo "==> Running unit tests with race detector..."
	@$(GO) clean -testcache
	@if command -v "$$($(GO) env CC)" >/dev/null 2>&1; then \
		CGO_ENABLED=1 $(GO) test -race -count=2 $(TEST_FLAGS) $(PKGS); \
	else \
		echo "WARNING: C compiler ($$($(GO) env CC)) not found; running tests without -race."; \
		$(GO) test -count=2 $(TEST_FLAGS) $(PKGS); \
	fi

.PHONY: test-cover
test-cover: ## Run tests and generate coverage summary + HTML report
	@echo "==> Running tests with coverage..."
	@mkdir -p $(REPORT_DIR)
	@$(GO) clean -testcache
	@$(GO) test -covermode=atomic -coverprofile=$(COVER_OUT) $(PKGS)
	@$(GO) tool cover -func=$(COVER_OUT) | tail -n 1
	@$(GO) tool cover -html=$(COVER_OUT) -o $(COVER_HTML)
	@echo "==> Coverage report generated at: $(COVER_HTML)"

.PHONY: test-cover-check
test-cover-check: test-cover ## Verify total coverage meets MIN_COVERAGE threshold (default: 80%)
	@echo "==> Checking coverage threshold (>= $(MIN_COVERAGE)%)..."
	@$(GO) tool cover -func=$(COVER_OUT) | LC_ALL=C awk -v min="$(MIN_COVERAGE)" ' \
		/^total:/ { \
			found = 1; \
			pct = $$3; sub(/%/, "", pct); \
			if (pct + 0 < min + 0) { \
				printf "FAIL: total coverage %.1f%% is below minimum %s%%\n", pct, min; \
				exit 1; \
			} \
			printf "PASS: total coverage %.1f%% >= minimum %s%%\n", pct, min; \
		} \
		END { \
			if (!found) { \
				print "FAIL: could not determine total coverage"; \
				exit 1; \
			} \
		}'

.PHONY: bench
bench: ## Run benchmarks and save report to code_report/benchmark.txt
	@echo "==> Running benchmarks..."
	@mkdir -p $(REPORT_DIR)
	@$(GO) test $(BENCH_FLAGS) -run=^$$ $(PKGS) | tee $(BENCH_OUT)
	@echo "==> Benchmark report saved to: $(BENCH_OUT)"

##@ Security

.PHONY: security
security: security-gosec security-vuln ## Run all security checks (gosec + govulncheck)

.PHONY: security-gosec
security-gosec: ## Run gosec static security scanner -> code_report/security-report.json
	@echo "==> Running gosec security scan..."
	@mkdir -p $(REPORT_DIR)
	@$(GOSEC) -exclude-generated -exclude-dir=docs -exclude-dir=mocks -stdout -verbose text -fmt json -out $(SECURITY_JSON) ./...
	@echo "==> Security report saved to: $(SECURITY_JSON)"

.PHONY: security-vuln
security-vuln: ## Run govulncheck vulnerability scanner
	@echo "==> Running govulncheck..."
	@$(GOVULNCHECK) ./...
