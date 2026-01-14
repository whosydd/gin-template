# AGENTS.md - Agentic Coding Guidelines

> Guidelines for AI agents (Claude, Copilot, Cursor, etc.) working in this Gin template repository.

## Project Overview

- **Type**: Go web application using Gin framework
- **Go Version**: 1.24 (managed via mise)
- **Framework**: Gin (github.com/gin-gonic/gin v1.11.0)
- **Hot Reload**: Air (.air.toml configured)
- **Entry Point**: `cmd/server/main.go`

## Build, Test, and Lint Commands

### Build

```bash
go build -o ./bin/gin-template ./cmd/server    # Standard build
make build                                      # Via Makefile
air                                             # Hot-reload development
```

### Test

```bash
go test ./...                                              # Run all tests
go test -v ./...                                           # Verbose output
go test -v -race -coverprofile=coverage.out ./...          # With coverage
go test -v -run TestHelloHandler_Hello ./internal/handler/... # Single test
go test -bench=. -benchmem ./...                           # Benchmarks
```

### Lint

```bash
golangci-lint run --timeout=5m    # Full lint (CI uses this)
go vet ./...                      # Basic static analysis
go fmt ./...                      # Format code
```

## Project Structure

```
├── cmd/server/main.go           # Application entrypoint
├── internal/
│   ├── config/config.go         # Configuration management
│   ├── handler/                 # HTTP handlers
│   │   ├── hello.go             # Hello endpoints
│   │   └── health.go            # Health check endpoints
│   ├── middleware/              # Gin middleware
│   │   ├── logger.go
│   │   ├── recovery.go
│   │   └── cors.go
│   └── router/router.go         # Route definitions
├── pkg/                         # Public packages
├── Dockerfile                   # Production multi-stage build
├── docker-compose.yml
├── Makefile
└── .air.toml                    # Hot-reload config
```

## Code Style Guidelines

### Imports

Order: stdlib → external → internal (separated by blank lines)

```go
import (
    "net/http"

    "github.com/gin-gonic/gin"

    "gin-template/internal/config"
)
```

### Naming Conventions

| Type | Convention | Example |
|------|------------|---------|
| Package | lowercase | `handler`, `config` |
| Exported | PascalCase | `HandleRequest()` |
| Unexported | camelCase | `parseInput()` |
| Receiver | 1-2 letters | `func (h *HelloHandler)` |

### Error Handling

```go
result, err := doSomething()
if err != nil {
    return fmt.Errorf("failed to do something: %w", err)
}
```

### Gin Patterns

```go
func (h *HelloHandler) Hello(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"message": "hello world"})
}

// Error response
c.JSON(http.StatusBadRequest, gin.H{"error": "description"})

// Request binding
var req RequestStruct
if err := c.ShouldBindJSON(&req); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    return
}
```

## Testing Guidelines

- Test files: `*_test.go` in same package
- Use table-driven tests
- Use `gin.TestMode` for handler tests

```go
func TestHelloHandler_Hello(t *testing.T) {
    gin.SetMode(gin.TestMode)
    handler := NewHelloHandler()
    router := gin.New()
    router.GET("/hello", handler.Hello)

    req := httptest.NewRequest(http.MethodGet, "/hello", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    if w.Code != http.StatusOK {
        t.Errorf("expected %d, got %d", http.StatusOK, w.Code)
    }
}
```

## Adding New Features

### New Route
1. Create handler in `internal/handler/`
2. Register in `internal/router/router.go`
3. Add tests in `internal/handler/*_test.go`

### New Middleware
1. Create in `internal/middleware/`
2. Apply in `internal/router/router.go` via `r.Use()`

### New Config
1. Add field to `internal/config/config.go`
2. Update `.env.example`

## Agent Instructions

### DO
- Run `go fmt ./...` after changes
- Run `go vet ./...` before committing
- Follow existing patterns in codebase
- Write tests for new functionality
- Handle all errors explicitly

### DO NOT
- Use `interface{}` / `any` without justification
- Suppress errors with `_`
- Add dependencies without checking existing ones
- Use `// @ts-ignore` equivalent (`//nolint`) without comment
