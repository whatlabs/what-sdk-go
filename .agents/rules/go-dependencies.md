---
trigger: glob
globs: "go.mod, go.sum"
description: Strict dependency discipline and Go toolchain hygiene for go.mod and go.sum in what-sdk-go.
---

# Go Dependency Rules (`what-sdk-go`)

Apply these rules whenever inspecting or modifying `go.mod` or `go.sum`:

- **Go 1.27.4 Standard Library first**: Prefer stdlib packages (`errors`, `testing`, `testing/synctest`, `net/http/httptest`, `os.Root`, `crypto/aes`, `crypto/rand`, `math/rand/v2`, `slices`, `maps`, `log/slog`, `sync`, `sync/atomic`, `runtime/pprof`, `runtime/trace`) whenever stdlib solves the requirement cleanly.
- **Vetted external dependencies only**: Only add third-party modules from the Go team (`golang.org/x/*`) or major, actively maintained organizations with explicit justification. Never add personal/hobby, archived, or assertion wrapper packages (e.g., `testify`, `samber/*`, `lib/pq`).
- **Keep CLI tools out of `go.mod`**: Never add developer CLIs (`golangci-lint`, `gosec`, `govulncheck`, `benchstat`, `goimports`, `gopls`, `dlv`, `mockgen`) via `go get -tool` or as module dependencies — install them into `GOBIN` via `make tools-install`.
- **Always verify after changes**: Run `go mod tidy -diff && go mod verify` and `govulncheck ./...` before reporting completion.
