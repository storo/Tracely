# CLAUDE.md - Tracely Development Guide

## Project Overview

**Tracely** is an open-source LLM observability platform built in Go, designed as a self-hosted alternative to Langfuse with native LangGraph support.

## Quick Commands

```bash
# Development
make dev          # Run with hot reload
make build        # Build binary
make test         # Run all tests
make test-unit    # Run unit tests only
make test-int     # Run integration tests
make test-cover   # Run tests with coverage report
make lint         # Run linter
make mocks        # Generate mocks

# Database
make migrate      # Run migrations
make migrate-down # Rollback migration
```

## TDD Methodology (MANDATORY)

### Red-Green-Refactor Cycle
For EVERY feature:
1. **RED**: Write a failing test first (defines expected behavior)
2. **GREEN**: Write minimal code to pass the test
3. **REFACTOR**: Improve code while keeping tests green

### TDD Rules
- **NEVER write production code without a failing test first**
- Tests serve as living documentation
- Every PR must include tests for new code
- Minimum coverage: 80% global, 90% for domain/service

### Test File Naming
- Unit tests: `*_test.go` in the same package
- Integration tests: `*_test.go` with `//go:build integration` tag
- Benchmark tests: `*_bench_test.go`

## Project Structure

```
tracely/
├── cmd/
│   └── server/              # Main application entry point
├── internal/                # Private application code
│   ├── api/
│   │   └── rest/            # REST API handlers, middleware, routes
│   ├── config/              # Configuration loading and validation
│   ├── domain/              # Core domain models (Trace, Observation, etc.)
│   ├── repository/          # Data access layer (interfaces + implementations)
│   │   ├── sqlite/          # SQLite implementation
│   │   └── postgres/        # PostgreSQL implementation (future)
│   ├── service/             # Business logic layer
│   └── ingestion/           # Trace ingestion pipeline
├── pkg/                     # Public packages (for SDK compatibility)
│   └── models/              # Shared models
├── test/
│   ├── testutil/            # Test helpers
│   ├── mocks/               # Generated mocks (gomock)
│   ├── fixtures/            # Test data
│   └── e2e/                 # End-to-end tests
├── configs/                 # Configuration files
└── migrations/              # Database migrations
    └── sqlite/
```

## Architecture Rules

### 1. Dependency Direction
```
cmd → service → repository → domain
         ↓
     ingestion
```
- **domain**: No dependencies on other internal packages
- **repository**: Depends only on domain
- **service**: Depends on repository interfaces and domain
- **api**: Depends on service interfaces and domain
- **cmd**: Wires everything together (dependency injection)

### 2. Interface Segregation
- All storage operations MUST go through repository interfaces
- Services depend on interfaces, not implementations
- Use dependency injection for all dependencies

### 3. Error Handling
```go
// Use domain errors, not implementation-specific errors
var (
    ErrTraceNotFound = errors.New("trace not found")
    ErrInvalidInput  = errors.New("invalid input")
)

// Wrap errors with context
return fmt.Errorf("failed to create trace: %w", err)
```

### 4. Context Propagation
- All public functions MUST accept `context.Context` as first parameter
- Use context for cancellation and request-scoped values
- Never store context in structs

## Coding Standards

### Naming Conventions
- **Files**: lowercase with underscores (`trace_service.go`)
- **Packages**: lowercase, single word preferred (`domain`, `service`)
- **Interfaces**: Noun or -er suffix (`TraceRepository`, `Validator`)
- **Structs**: PascalCase (`Trace`, `GraphExecution`)

### Code Organization
```go
// File structure order:
// 1. Package declaration
// 2. Imports (stdlib, external, internal - separated by blank lines)
// 3. Constants
// 4. Types (interfaces first, then structs)
// 5. Constructor functions (New*)
// 6. Methods (grouped by receiver)
// 7. Helper functions (private)
```

### JSON Serialization
- Use `map[string]any` for flexible JSON fields (Input, Output, Metadata)
- Use explicit structs for well-defined schemas
- Always use `json:"field_name"` tags with snake_case

## Testing Patterns

### Table-Driven Tests (REQUIRED)
```go
func TestTrace_Validate(t *testing.T) {
    tests := []struct {
        name    string
        trace   Trace
        wantErr error
    }{
        {
            name:    "valid trace",
            trace:   Trace{ID: "123", Name: "test"},
            wantErr: nil,
        },
        {
            name:    "missing ID",
            trace:   Trace{Name: "test"},
            wantErr: ErrTraceIDRequired,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.trace.Validate()
            assert.ErrorIs(t, err, tt.wantErr)
        })
    }
}
```

### Mock Usage (gomock)
```go
func TestTraceService_Create(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockRepo := mocks.NewMockTraceRepository(ctrl)
    service := NewTraceService(mockRepo)

    mockRepo.EXPECT().
        Create(gomock.Any(), gomock.Any()).
        Return(nil)

    trace, err := service.Create(ctx, input)
    require.NoError(t, err)
}
```

### SQLite In-Memory Tests
```go
func setupTestDB(t *testing.T) *sql.DB {
    t.Helper()
    db, err := sql.Open("sqlite3", ":memory:")
    require.NoError(t, err)
    t.Cleanup(func() { db.Close() })
    return db
}
```

## Domain Models Reference

### Core Entities

| Entity | Description |
|--------|-------------|
| `Project` | Tenant/organization container |
| `Trace` | Root entity for an LLM execution |
| `Observation` | Child of Trace (SPAN, GENERATION, EVENT) |
| `Score` | Evaluation/feedback on Trace or Observation |
| `GraphExecution` | LangGraph-specific execution data |
| `Checkpoint` | LangGraph state checkpoint |

### Status Enums
```go
type TraceStatus string
const (
    TraceStatusRunning   TraceStatus = "RUNNING"
    TraceStatusCompleted TraceStatus = "COMPLETED"
    TraceStatusError     TraceStatus = "ERROR"
)

type ObservationType string
const (
    ObservationTypeSpan       ObservationType = "SPAN"
    ObservationTypeGeneration ObservationType = "GENERATION"
    ObservationTypeEvent      ObservationType = "EVENT"
)
```

## API Design

### REST Endpoints

**Ingestion (Write)**
```
POST   /api/v1/traces
PATCH  /api/v1/traces/:id
POST   /api/v1/observations
PATCH  /api/v1/observations/:id
POST   /api/v1/graph-executions
POST   /api/v1/scores
POST   /api/v1/events/batch
```

**Query (Read)**
```
GET    /api/v1/traces
GET    /api/v1/traces/:id
GET    /api/v1/traces/:id/graph
GET    /api/v1/projects/:id/stats
```

**System**
```
GET    /health
GET    /ready
GET    /metrics
```

### Response Format
```json
{
  "data": { ... },
  "meta": {
    "page": 1,
    "per_page": 50,
    "total": 100
  }
}
```

### Error Format
```json
{
  "error": {
    "code": "TRACE_NOT_FOUND",
    "message": "Trace with ID xyz not found"
  }
}
```

## Git Workflow

### Branch Naming
- `feature/` - New features
- `fix/` - Bug fixes
- `refactor/` - Code refactoring
- `test/` - Test improvements
- `docs/` - Documentation

### TDD Commit Messages
```
test(domain): add Trace validation tests
# Commits failing tests (RED phase)

feat(domain): implement Trace validation
# Commits implementation (GREEN phase)

refactor(domain): simplify Trace validation
# Commits refactoring (REFACTOR phase)
```

### Pre-commit Checks
1. `go fmt ./...`
2. `go vet ./...`
3. `golangci-lint run`
4. `go test ./...`

## Configuration

### Environment Variables
```bash
TRACELY_HOST=0.0.0.0
TRACELY_PORT=3000
TRACELY_DB_DRIVER=sqlite
TRACELY_DB_PATH=./data/tracely.db
TRACELY_LOG_LEVEL=info
TRACELY_LOG_FORMAT=json
```

## Dependencies

### Production
- `github.com/go-chi/chi/v5` - HTTP router
- `github.com/mattn/go-sqlite3` - SQLite driver
- `github.com/google/uuid` - UUID generation
- `github.com/rs/zerolog` - Structured logging
- `gopkg.in/yaml.v3` - YAML config

### Testing
- `github.com/stretchr/testify` - Assertions
- `go.uber.org/mock` - Mock generation

## Performance Guidelines

### Ingestion Pipeline
- Batch inserts (100+ items per batch)
- Async processing with worker pool
- Target: 10,000+ traces/second

### Database
- Use prepared statements
- Batch operations where possible
- Index on: `trace_id`, `project_id`, `created_at`

## Security Checklist

- [ ] Validate all input (size limits, format)
- [ ] Sanitize JSON before storage
- [ ] Rate limiting on ingestion endpoints
- [ ] SQL injection prevention (parameterized queries)
- [ ] No sensitive data in logs
