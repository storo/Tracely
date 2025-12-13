# Tracely

[![Go Coverage](https://img.shields.io/badge/coverage-86.3%25-brightgreen)](https://github.com/storo/tracely)
[![Go Version](https://img.shields.io/badge/go-1.21+-blue.svg)](https://golang.org/dl/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

An open-source LLM observability platform built in Go. Self-hosted alternative to Langfuse with native LangGraph support.

## Features

- **Trace Management**: Track LLM executions with full context
- **Observation Tracking**: Monitor spans, generations, and events
- **LangGraph Support**: Native support for graph executions, checkpoints, and node tracking
- **Project Management**: Multi-tenant support with API key authentication
- **Scoring System**: Evaluate traces and observations with customizable metrics
- **REST API**: Full-featured API for ingestion and querying

## Quick Start

```bash
# Build
make build

# Run with default config
./tracely

# Run with custom config
./tracely -config ./configs/config.yaml
```

## Development

```bash
# Run with hot reload
make dev

# Run tests
make test

# Run tests with coverage
make test-cover

# Generate mocks
make mocks

# Run linter
make lint
```

## Architecture

```
tracely/
├── cmd/server/          # Application entry point
├── internal/
│   ├── api/rest/        # REST API handlers & middleware
│   ├── config/          # Configuration management
│   ├── domain/          # Core domain models
│   ├── repository/      # Data access layer (SQLite)
│   ├── service/         # Business logic
│   ├── ingestion/       # Trace ingestion pipeline
│   └── web/             # Static file serving (SPA)
├── migrations/          # Database migrations
└── test/                # Test utilities and mocks
```

## Configuration

Environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `TRACELY_HOST` | Server host | `0.0.0.0` |
| `TRACELY_PORT` | Server port | `3000` |
| `TRACELY_SQLITE_PATH` | SQLite database path | `./data/tracely.db` |
| `TRACELY_LOG_LEVEL` | Log level (debug, info, warn, error) | `info` |
| `TRACELY_LOG_FORMAT` | Log format (json, console) | `json` |

## API Endpoints

### Ingestion
- `POST /api/v1/traces` - Create trace
- `PATCH /api/v1/traces/:id` - Update trace
- `POST /api/v1/observations` - Create observation
- `POST /api/v1/scores` - Create score
- `POST /api/v1/graph-executions` - Create graph execution

### Query
- `GET /api/v1/traces` - List traces
- `GET /api/v1/traces/:id` - Get trace by ID
- `GET /api/v1/projects/:id/stats` - Get project statistics

### System
- `GET /health` - Health check
- `GET /ready` - Readiness check

## Coverage

| Package | Coverage |
|---------|----------|
| internal/api/rest | 100.0% |
| internal/api/rest/handlers | 90.4% |
| internal/api/rest/middleware | 98.3% |
| internal/api/server | 100.0% |
| internal/config | 93.0% |
| internal/domain | 94.4% |
| internal/ingestion | 92.8% |
| internal/repository | 100.0% |
| internal/repository/sqlite | 81.8% |
| internal/service | 91.1% |
| **Total (excl. mocks)** | **86.3%** |

## License

MIT
