# Utils Package

Utility helpers for directory-traversal-safe file opening and module-relative path resolution supporting the `logger` package.

## Installation

```bash
go get github.com/whatlabs/what-sdk-go/utils
```

## Usage

### Secure File Operations

Prevents directory traversal (`..` and absolute paths outside the working directory) using Go's `os.Root`:

```go
import (
	"os"

	"github.com/whatlabs/what-sdk-go/utils"
)

file, err := utils.OpenFileSecurely("log/app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
```

### Module-Relative Paths

```go
shortPath := utils.GetShortPath("/abs/path/to/repo/internal/service/user.go")
// -> "internal/service/user.go"

root := utils.FindModuleRoot("/abs/path/to/repo/internal/service/user.go")
// -> "/abs/path/to/repo"
```
