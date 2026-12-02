# SALT Go Boilerplate

This is a template for doing a Go project, not a Go module, microservices or monolith, polyrepo or monorepo, based on SALT minimum standards to get started.

## Getting Started

Check the `go.mod` and `sonar-project.properties`. Replace the `goproject` with your project. We don't recommend for the full path. We know that the full path is recommended for building a Go module, but we're here for building a Go project. So, create another Git repository for a Go module. Let's say that you start your Go project in `scm.salt.id`, it is easy to move to TSEL GitLab because it wasn't a full path.

## Project Structure

This project follows **Clean Architecture** principles with **Domain-Driven Design (DDD)** patterns.

```
.
├── api/                    # API specifications (OpenAPI/Swagger)
├── application/            # Application layer (use cases)
│   └── usecase/            # Business logic orchestration
├── build/                  # Build configurations
│   ├── app/                # Application build files
│   └── cli/                # CLI build files
├── cmd/                    # Application entry points
│   ├── app/                # Main application entry point
│   └── cli/                # CLI tool entry point
├── delivery/               # Delivery layer (HTTP, gRPC handlers)
│   ├── grpc/               # gRPC handlers
│   └── http/               # HTTP handlers
│       ├── middleware/     # HTTP middlewares
│       └── samplehandler/  # Sample HTTP handlers
├── docs/                   # Documentation
│   └── coding-standards/   # Coding standards documentation
├── domain/                 # Domain layer (core business logic)
│   ├── aggregate/          # Aggregate roots
│   ├── entity/             # Domain entities
│   ├── enum/               # Enumerations
│   ├── event/              # Domain events
│   ├── repository/         # Repository interfaces
│   ├── service/            # Domain services
│   └── valueobject/        # Value objects
├── infrastructure/         # Infrastructure layer (implementations)
│   ├── repository/         # Repository implementations
│   └── service/            # External service implementations
├── migrations/             # Database migrations
│   └── pgsql/              # PostgreSQL migrations
├── pkg/                    # Shared packages
│   ├── errs/               # Error handling utilities
│   └── httpresponse/       # HTTP response utilities
├── proto/                  # Protocol Buffers definitions
├── test/                   # Test utilities and fixtures
│   └── testdata/           # Test data
└── web/                    # Web assets (if any)
```

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                      Delivery Layer                         │
│              (HTTP Handlers, gRPC Handlers)                 │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    Application Layer                        │
│                       (Use Cases)                           │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                      Domain Layer                           │
│    (Entities, Value Objects, Repository Interfaces)         │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                   Infrastructure Layer                      │
│        (Repository Implementations, External Services)      │
└─────────────────────────────────────────────────────────────┘
```

### Layer Responsibilities

| Layer | Responsibility |
|-------|----------------|
| **Delivery** | Handle incoming requests (HTTP, gRPC), parse input, call use cases, format responses |
| **Application** | Orchestrate business logic, coordinate between domain and infrastructure |
| **Domain** | Core business rules, entities, value objects, repository interfaces |
| **Infrastructure** | Database access, external API calls, third-party integrations |

## Prerequisites

- Go 1.21+
- Docker (for containerized builds)
- golangci-lint (for linting)
- govulncheck (for security scanning)
- buf (for Protocol Buffers)

## Available Commands

```bash
# Run linter
make lint

# Run unit tests
make test

# Run security vulnerability check
make test.security

# Run SonarQube analysis
make quality

# Build Docker image
make build

# Push Docker image
make deploy

# Generate Protocol Buffers
make proto
```

## Development Workflow

1. **Follow TDD**: Use `make test.tdd` to work with `tdd-guard`
2. **Generate Mocks**: Use `mockery` for generating mocks
3. **Database Migrations**: Use [GoLang Migrate](https://github.com/golang-migrate/migrate) for SQL migrations
4. **Linting**: Ensure `make lint` passes before committing
5. **Testing**: Ensure `make test` and `make test.security` pass

## Request Validation

This project uses [go-playground/validator](https://github.com/go-playground/validator) for request validation with multi-language error messages.

### Supported Validation Tags

| Tag | Error Code | Description |
|-----|------------|-------------|
| `required` | VAL1001 | Field is required |
| `email` | VAL1002 | Must be valid email |
| `min` | VAL1003 | Minimum length/value |
| `max` | VAL1004 | Maximum length/value |
| `len` | VAL1005 | Exact length |
| `numeric` | VAL1006 | Must be numeric |
| `alpha` | VAL1007 | Letters only |
| `alphanum` | VAL1008 | Letters and numbers |
| `url` | VAL1009 | Must be valid URL |
| `uuid` | VAL1010 | Must be valid UUID |
| `gt` | VAL1011 | Greater than |
| `gte` | VAL1012 | Greater than or equal |
| `lt` | VAL1013 | Less than |
| `lte` | VAL1014 | Less than or equal |
| `oneof` | VAL1015 | Must be one of values |

### Multi-Language Support

Error messages are localized based on the `Accept-Language` header. Supported languages:
- English (`en`) - default
- Indonesian (`id`)

Add error messages to TOML files:
- `errors.en.toml` - English messages
- `errors.id.toml` - Indonesian messages

Example TOML format:
```toml
[VAL1001]
other = "{{.Field}} is required"
```

### Response Format

Validation errors return HTTP 400 with multiple field errors:

```json
{
  "status": "fail",
  "error": {
    "code": "VAL0001",
    "message": "Validation failed",
    "errors": [
      {"field": "your_field", "code": "VAL1001", "message": "your_field is required"},
      {"field": "email", "code": "VAL1002", "message": "email must be a valid email address"}
    ]
  }
}
```

## Error Handling

This project uses a centralized error handling system located in `pkg/errs/`. See the [Error Handling Guide](docs/coding-standards/error-handling.md) for details.

## Coding Standards

Please refer to the [Coding Standards](docs/coding-standards/index.md) for detailed guidelines on:
- General coding practices
- Go-specific conventions
- SQL best practices
- JSON API response format
- Performance optimization
