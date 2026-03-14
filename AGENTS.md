# AGENTS.md - Developer Guidelines

This document provides guidelines for agents working on this codebase.

## Project Overview

- **Module**: `controlid-api`
- **Go Version**: 1.25+
- **Framework**: Gin (github.com/gin-gonic/gin)
- **Database**: SQLite (modernc.org/sqlite)
- **Dependencies**: See `go.mod`

## Build & Run Commands

```bash
# Build the binary
go build -o bin/controlid-api ./cmd/server

# Run with custom parameters
./bin/controlid-api -db ./custom.db -port 8080 -device device001 -latency 3
```

### Command-line Flags

- `-db`: Database file path (default: `./controlid.db`)
- `-port`: Server port (default: `8080`)
- `-device`: Device identifier (default: `device001`)
- `-latency`: Artificial latency in seconds (default: `0`, use `3` for 3-second delay)

## Testing

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run a single test function
go test -v -run TestFunctionName ./...

# Run tests with coverage
go test -cover ./...

# Run tests with race detector
go test -race ./...
```

## Linting & Code Quality

```bash
# Install golangci-lint (one-time setup)
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Run linter
golangci-lint run

# Format code
go fmt ./...

# Vet checks
go vet ./...

# Tidy dependencies
go mod tidy
```

## Swagger Documentation

```bash
# Install swag (one-time setup)
go install github.com/swaggo/swag/cmd/swag@latest

# Generate swagger docs
swag init -g main.go -o docs
```

**CRITICAL**: You MUST regenerate swagger documentation after ANY of the following changes:
- Adding, removing, or modifying API endpoints
- Changing request or response body structures
- Adding new types or modifying existing types used in API responses
- Any change to handler return values

Always verify the generated swagger docs match the actual code behavior.

## Code Style Guidelines

### Imports

- Use Go's standard import organization:
  1. Standard library
  2. Third-party packages
  3. Project internal packages
- Group imports with blank line between groups
- Use `_` for side-effect imports (e.g., `_ "controlid-api/docs"`)

```go
import (
    "database/sql"
    "fmt"
    "time"

    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"

    _ "controlid-api/docs"
)
```

### Formatting

- Use `gofmt` (automatic via `go fmt`)
- Maximum line length: 100 characters (soft limit)
- Use tabs for indentation, not spaces

### Naming Conventions

- **Files**: `snake_case.go` (e.g., `user_handler.go`)
- **Types/Interfaces**: `PascalCase` (e.g., `LoginRequest`, `UserService`)
- **Functions/Variables**: `camelCase` (e.g., `loginHandler`, `userCount`)
- **Constants**: `PascalCase` or `snake_case` (e.g., `MaxRetries`, `session_duration`)
- **Packages**: `snake_case` (e.g., `handlers`, `services`)

### Types

- Use explicit types for public fields; rely on inference for local variables
- Prefer concrete types over interfaces unless polymorphism is needed
- Use `sql.NullString`, `sql.NullInt64` for nullable database fields
- Define custom types for business entities (e.g., `type SessionID string`)

```go
type LoginRequest struct {
    Login    string `json:"login" binding:"required"`
    Password string `json:"password" binding:"required"`
}
```

### Error Handling

- Return errors, don't panic except for unrecoverable conditions
- Use `fmt.Errorf` with `%w` for wrapping errors
- Check errors immediately after function calls
- Provide meaningful error messages

```go
func loginHandler(c *gin.Context) {
    var req LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    err := db.QueryRow("SELECT id FROM users WHERE login = ?", req.Login).Scan(&userID)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }
}
```

### Gin Handlers

- Use `c.JSON()` for JSON responses
- Use `c.ShouldBindJSON()` for request body binding
- Use `c.Query()` for query parameters
- Return appropriate HTTP status codes
- Use middleware for cross-cutting concerns (e.g., authentication)

```go
func requireSession(c *gin.Context) {
    session := c.Query("session")
    if session == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid session"})
        c.Abort()
        return
    }
    c.Next()
}
```

### Database

- Use parameterized queries to prevent SQL injection
- Close resources with `defer`
- Use transactions for multi-statement operations
- Initialize database in `initDB()` function

```go
func initDB() {
    db.Exec(`CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        login TEXT UNIQUE NOT NULL
    )`)
}

rows, err := db.Query("SELECT id, name FROM users")
if err != nil {
    return nil, fmt.Errorf("failed to query users: %w", err)
}
defer rows.Close()
```

### Comments

- Use `//` for single-line comments
- Use `/** */` for multi-line comments
- Document exported functions with doc comments
- Use Swagger annotations for API documentation

```go
// @Summary Login
// @Description Authenticate and get session
// @Tags Session
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Credentials"
// @Success 200 {object} LoginResponse
// @Router /login.fcgi [post]
func loginHandler(c *gin.Context) {
    // handler code
}
```

### Testing Guidelines

- Place tests in `*_test.go` files in the same package
- Use table-driven tests for multiple test cases
- Name test functions `Test<FunctionName>_<Scenario>`
- Use `require` or `assert` from `testify` for assertions

```go
func TestLoginHandler_Success(t *testing.T) {
    // setup
    req := LoginRequest{Login: "admin", Password: "admin"}

    // execute
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)
    c.Request, _ = http.NewRequest("POST", "/", bytes.NewBufferString(body))
    loginHandler(c)

    // assert
    assert.Equal(t, http.StatusOK, w.Code)
}
```

## Common Tasks

### Adding a New Endpoint

1. Define request/response types
2. Add handler function with Swagger annotations
3. Register route in `main.go`
4. Run `swag init -g main.go -o docs` to update documentation
5. Verify the generated docs match the actual code behavior

### Modifying an Existing Endpoint

1. Update the handler function and/or types
2. Run `swag init -g main.go -o docs` to update documentation
3. Verify the generated docs match the actual code behavior

### Adding a Database Table

1. Add table creation in `initDB()`
2. Define corresponding struct
3. Create CRUD functions

### Adding a Dependency

```bash
go get <package>
go mod tidy
```

## Docker Containerization

### Building and Running

```bash
# Build and start all devices
docker-compose up -d --build

# Stop all devices
docker-compose down

# View logs
docker-compose logs -f

# Rebuild a specific device
docker-compose up -d --build device001
```

### Device Management

Each device runs as an isolated Docker container with its own:
- Port (8080-8084 for devices 001-005)
- Database file (`data/device001/`, `data/device002/`, etc.)
- Device identifier

Access devices at:
- http://localhost:8080 (device001)
- http://localhost:8081 (device002)
- http://localhost:8082 (device003)
- http://localhost:8083 (device004)
- http://localhost:8084 (device005)

### Adding More Devices

1. Add a new service in `docker-compose.yml`:
```yaml
  device006:
    build:
      context: .
      dockerfile: Dockerfile
    container_name: controlid-device006
    ports:
      - "8085:8080"
    volumes:
      - ./data/device006:/app/data
    command: ["./controlid-api", "-db", "/app/data/controlid.db", "-port", "8080", "-device", "device006"]
    restart: unless-stopped
```

2. Create the data directory:
```bash
mkdir -p data/device006
```

3. Rebuild and start:
```bash
docker-compose up -d --build
```

### Docker Image Optimization

The Dockerfile uses multi-stage builds and optimizations:
- `alpine:3.19` for smaller base image
- `-ldflags="-s -w"` to strip debug symbols
- APK cache cleanup with `rm -rf /var/cache/apk/*`

Final image size: ~64MB
