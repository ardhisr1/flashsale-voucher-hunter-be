<!--
  ============================================================================
  SYNC IMPACT REPORT
  ============================================================================
  Version Change: 1.1.1 → 1.2.0 (Minor)

  Modified Principles:
  - II. Domain-Driven Design (DDD) - Added concrete examples from existing codebase
  - V. API Contract Standards - Added concrete response structure examples
  - VII. Database Migration Standards - Updated with project-specific migration setup

  Added Sections:
  - Concrete code examples from docs/samples/ and existing implementation
  - Reference to actual SALT library integration patterns used in the project
  - Updated error handling examples with pkg/errs implementation

  Removed Sections: NONE

  Templates Requiring Updates:
  ✅ .specify/templates/plan-template.md - No changes required (examples added)
  ✅ .specify/templates/spec-template.md - No changes required (examples added)
  ✅ .specify/templates/tasks-template.md - No changes required (examples added)

  Follow-up TODOs: NONE
  ============================================================================
-->

# Go-PostgreSQL Template Constitution

## Core Principles

### I. Test-First Development (NON-NEGOTIABLE)
Test-Driven Development (TDD) is **mandatory** for domain and application layers that are located in `domain/` and `application/` folders:
- **Red-Green-Refactor** cycle strictly enforced: Write failing tests → Implement → Pass tests → Refactor
- Tests MUST be written **before** implementation code
- Testing framework: Testify with suite package (see `test/starter_sql_repository_test.go`)
- Test location: Same package as implementation (e.g., `yourrepository/your_repository_pgsql_test.go` with `your_repository_pgsql.go`)
- Coverage requirements: Output to `coverage.html` and `coverage.out` only
- Test packages: Always use `_test` suffix (e.g., `yourrepository_test` for `yourrepository`)
- **Database Mocking**: Use pgxmock for PostgreSQL testing (see `infrastructure/repository/yourrepository/your_repository_pgsql_test.go:15-24`)

**Implementation Example**: See `test/starter_sql_repository_test.go` for Testify suite setup and `infrastructure/repository/yourrepository/your_repository_pgsql_test.go` for complete TDD pattern with pgxmock integration.

**Rationale**: TDD prevents defects at source, clarifies requirements before coding, and ensures maintainable, testable code architecture.

### II. Domain-Driven Design (DDD)
All business logic MUST follow DDD tactical patterns:
- **Aggregates**: Root entities that enforce invariants (e.g., Car, Driver)
- **Entities**: Objects with identity and lifecycle (e.g., User, Product)
- **Value Objects**: Immutable, attribute-based objects with constructors (e.g., Email, Name)
- **Repositories**: Data access abstractions with interfaces in domain layer (see `domain/repository/your_repository.go:12-14`)
- **Domain Services**: Business operations spanning multiple aggregates
- **Factories**: Complex object creation with validation
- **Specifications**: Query, validation, and generation patterns

**Implementation Examples**: Refer to `docs/samples/` for concrete implementation examples:
- `docs/samples/aggregate.md` - Car and Driver aggregate implementations
- `docs/samples/entity.md` - Entity patterns with UUID identifiers
- `docs/samples/valueobject.md` - Value object implementations with validation
- `docs/samples/repository.md` - Repository interface patterns
- `docs/samples/service.md` - Domain service patterns
- `docs/samples/factory.md` - Factory patterns
- `docs/samples/specification.md` - Specification patterns
- `docs/samples/event.md` - Domain event patterns
- `docs/samples/enum.md` - Enumeration patterns
- `docs/samples/use_case.md` - Use case patterns with context handling

**Existing Code References**:
- Repository interface example: `domain/repository/your_repository.go:12-14`
- Repository implementation: `infrastructure/repository/yourrepository/your_repository_pgsql.go`

**Rationale**: DDD provides clear boundaries, testable business logic isolation, and alignment between code and business concepts.

### III. Clean Architecture & SOLID
Architecture MUST follow Clean Architecture layers and SOLID principles:
- **Layers**: Domain → Application → Infrastructure → Delivery
- **Dependency Rule**: Dependencies point inward only (Infrastructure depends on Domain, never reverse)
- **SOLID Compliance**:
  - Single Responsibility: One reason to change per component
  - Open/Closed: Extension without modification
  - Liskov Substitution: Derived types substitutable for base
  - Interface Segregation: No forced unused interface dependencies
  - Dependency Inversion: Depend on abstractions, not concretions
- **Code Organization**: Follow standard Go project structure (see docs/coding-standards/go.md)

**Existing Project Structure**:
```
cmd/app/                    # Main application entry point
cmd/cli/                    # CLI entry point
domain/                     # Domain layer (entities, aggregates, repositories)
├── repository/             # Repository interfaces
application/                # Application layer (use cases)
infrastructure/             # Infrastructure layer (repository implementations)
├── repository/yourrepository/
delivery/                   # Delivery layer (HTTP/gRPC handlers)
├── http/
├── samplehandler/         # Example HTTP handlers
pkg/                       # Shared utilities
├── errs/                  # Error handling system
test/                      # Test utilities and testdata
migrations/pgsql/          # PostgreSQL migration files
```

**Rationale**: Clean Architecture ensures testability, maintainability, and framework/database independence. SOLID principles reduce coupling and technical debt.

### IV. SALT Library Integration
Standard library usage is **mandatory** where SALT-Indonesia packages exist:
- **Logging**: `github.com/SALT-Indonesia/salt-pkg/logmanager` (not log/Logrus) - Already integrated in go.mod:8
- **HTTP Client**: `github.com/SALT-Indonesia/salt-pkg/clientmanager` (not net/http/Resty) - Available in go.mod:25
- **HTTP Server**: `github.com/SALT-Indonesia/salt-pkg/httpmanager` (not gorilla/mux/Gin/Echo) - See go.mod:7, implemented in `delivery/http/samplehandler/handler.go:14`
- **Event Management**: `github.com/SALT-Indonesia/salt-pkg/eventmanager`
- **Contribution**: Contribute to https://scm.salt.id/salt-library/ and https://github.com/SALT-Indonesia/salt-pkg/

**Implementation Example**: See `delivery/http/samplehandler/handler.go:14` for httpmanager integration and `infrastructure/repository/yourrepository/your_repository_pgsql.go:21-27` for logmanager database segment logging.

**Rationale**: Standardized libraries ensure consistency across SALT projects, shared improvements, and reduced maintenance burden.

### V. API Contract Standards
All HTTP APIs MUST follow standardized JSON response format:
- **Response Structure**: `status` (success/fail/error), `data`, `error` (with `code`, `message`, `errors`), `meta` (with `pagination`)
- **Error Handling**:
  - **Library**: Use `pkg/errs` with `github.com/nicksnyder/go-i18n` for internationalization (see go.mod:11-12)
  - **Error Codes**: Define in `pkg/errs/error_code.go` (e.g., SALTB01001 for business, SALTT01001 for technical) - See `pkg/errs/error_code.go:8-12`
  - **Error Messages**: Define in `errors.en.toml` and `errors.id.toml` for multilingual support
  - **Error Classification**: Decide business vs. technical ONLY in use cases
  - **Business Errors (4xx)**: Use `errs.NewBusinessError()` for validation failures, business rule violations (status: "fail") - See `pkg/errs/app_error.go:19-31`
  - **Technical Errors (5xx)**: Use `errs.NewTechnicalError()` for infrastructure failures (status: "error") - See `pkg/errs/app_error.go:33-45`
  - **Exposure Prevention**: **NEVER expose technical/infrastructure errors** to API responses - log them and return business-friendly messages
  - **Status Mapping**: Map `*errs.AppError` to HTTP status codes in delivery layer handlers - See `delivery/http/samplehandler/handler.go:16-35`
- **gRPC Services**: Use Buf for proto compilation (see `Makefile:25` and proto/ directory), proto3 syntax, proper gRPC status codes

**Implementation Examples**:
- Error handling: `delivery/http/samplehandler/handler.go:18-26`
- Status mapping: `delivery/http/samplehandler/handler.go:29-30`
- Error codes: `pkg/errs/error_code.go:8-12`
- Error messages: `errors.en.toml:9-10`
- Response structure: `delivery/http/samplehandler/response.go:8-12`

**Rationale**: Consistent API contracts reduce integration errors, enable automated testing, provide predictable error handling for clients, and protect infrastructure details from exposure.

### VI. Security & Performance
Security and performance are **non-negotiable** requirements:
- **Security**:
  - OWASP Top 10 compliance **mandatory**
  - Input validation using `github.com/go-playground/validator` - Already integrated in go.mod:37
  - Least privilege access control
  - XSS prevention via whitelisting
  - DDoS/brute-force protection
- **Performance**:
  - Prefer maps over slices for O(1) lookups where appropriate
  - Single database query over multiple queries
  - Raw SQL for complex queries with proper optimization
  - Proper table normalization/denormalization
  - Index optimization for frequent queries
  - Connection pooling configuration
  - Caching for frequent responses
  - Asynchronous patterns (Goroutines) where beneficial

**Database Integration**: PostgreSQL with jackc/pgx/v5 (see go.mod:9) and pgxmock for testing (see go.mod:12)

**Rationale**: Security breaches and performance degradation directly impact user trust and system viability. Prevention is cheaper than remediation.

### VII. Database Migration Standards
Database schema changes MUST use GoLang Migrate:
- **Migration Tool**: [GoLang Migrate](https://github.com/golang-migrate/migrate) is **mandatory**
- **Migration Files**: Store in `migrations/pgsql/` directory at repository root
- **File Naming**: Follow GoLang Migrate conventions with timestamp prefix (e.g., `20241126163133_your_table.up.sql`, `20241126163133_your_table.down.sql`)
- **Compatibility**: All migration files MUST be compatible with GoLang Migrate CLI and library
- **Reversibility**: Every `up` migration MUST have corresponding `down` migration for rollback capability
- **Testing**: Migrations MUST be tested both up and down before merging
- **Version Control**: Migration files are version-controlled and never modified after deployment

**Implementation Examples**:
- Migration files: `migrations/pgsql/20241126163133_your_table.up.sql:1-6`
- Rollback file: `migrations/pgsql/20241126163133_your_table.down.sql:1`

**Existing Migration Structure**:
```sql
-- Example: migrations/pgsql/20241126163133_your_table.up.sql
CREATE TABLE IF NOT EXISTS your_table (
  _id int GENERATED ALWAYS AS IDENTITY,
  created_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (_id)
);
```

**PostgreSQL-Specific Features**:
- Use `GENERATED ALWAYS AS IDENTITY` instead of AUTO_INCREMENT
- Use `timestamp` instead of `datetime`
- PostgreSQL-specific data types (UUID, JSONB, arrays) as needed
- Proper PostgreSQL indexing strategies

**Rationale**: Standardized migration tooling ensures database schema changes are versioned, reversible, reproducible across environments, and auditable. GoLang Migrate provides industry-standard migration management for Go projects.

## Testing Standards

### Test-First Workflow
1. **Write Tests First**: Before any implementation code
2. **Verify Failure**: Tests MUST fail initially (red) - Use `make test.tdd` with tdd-guard-go
3. **Implement**: Write minimal code to pass tests (green)
4. **Refactor**: Improve code while maintaining passing tests
5. **User Approval**: Tests and implementation approved before merge

### Test Types
- **Contract Tests**: Required for new library APIs and API changes (`tests/contract/`)
- **Integration Tests**: Required for inter-service communication, shared schemas (`tests/infrastructure/`)
- **Unit Tests**: Coverage tracked via `coverage.html` and `coverage.out` - Use `make test` for domain/application layers
- **Test Data**: Store in `test/testdata/`, commonly used variables in `test/testdata/testdata.go`

### Test Infrastructure
- **Mocking**: Use Testify mock package and pgxmock for PostgreSQL (see `test/starter_sql_repository_test.go:11,18`)
- **Database Testing**: Use pgxmock (jackc/pgx/v5) - See `infrastructure/repository/yourrepository/your_repository_pgsql_test.go:15-24`
- **Test Data Functions**: Return pointers/slices to avoid pointer conflicts between tests
- **Testing Commands**: `make test`, `make test.tdd`, `make test.security` (see Makefile:6-13)

## Code Quality Standards

### Go Standards Compliance
- **Effective Go**: Follow https://go.dev/doc/effective_go
- **Formatting**: gofmt (automatic), golangci-lint (required passing) - Use `make lint` (see Makefile:3-4)
- **Naming Conventions**:
  - Packages: lowercase, single-word, no underscores
  - Methods: MixedCaps (Owner not GetOwner), error last return
  - Private functions: Define before public functions
- **Variable/Constant Organization**: Group at file top with `var ()` blocks
- **Struct Rules**:
  - Components (methods, constructors) in same file
  - Public properties/fields
  - Constructors MUST return errors (business validation)
  - Use constructors for commands/inputs, avoid for repository results
  - No anonymous structs (define reusable structs)
- **Private Members**: Define after all public members

### Error Handling
- **Library**: Use `pkg/errs` with `github.com/nicksnyder/go-i18n` - See go.mod:11-12
- **Error Codes**: Define in `pkg/errs/error_code.go:8-12`
- **Error Messages**: Define in `errors.en.toml` and `errors.id.toml`
- **Classification**: Business vs. technical decided in use cases only
- **Logging**: Log infrastructure errors, return business-friendly errors
- **Exposure Prevention**: Never expose technical/infrastructure errors to public APIs
- **gRPC**: Use gRPC status codes for gRPC services

### Code Organization
Follow standard Go project structure with DDD layers:
- `cmd/app/`: Main application entry point
- `cmd/cli/`: CLI entry point
- `domain/`: Aggregate, Entity, Value Object, Repository interfaces, Services, Events, Factories
  - Example: `domain/repository/your_repository.go:12-14`
- `application/`: Use Cases, Application Repositories
  - Example: `application/usecase/usecase.go`
- `infrastructure/`: Repository implementations, Service implementations
  - Example: `infrastructure/repository/yourrepository/your_repository_pgsql.go`
- `delivery/`: HTTP/gRPC routing (`delivery/http/`, `delivery/grpc/`)
  - Example: `delivery/http/samplehandler/handler.go:14-40`
- `pkg/`: Public modules (middleware, utilities)
  - Example: `pkg/errs/` with `app_error.go`, `error_code.go`, `error_type.go`
- `test/`: Test data and integration tests
  - Example: `test/testdata/testdata.go`, `test/starter_sql_repository_test.go`
- `api/`: OpenAPI/Swagger specs, protocol definitions
- `build/`: Dockerfiles, CI configuration
- `docs/`: Design and user documentation including `docs/samples/`
- `migrations/pgsql/`: PostgreSQL migration files (GoLang Migrate compatible)
  - Example: `migrations/pgsql/20241126163133_your_table.up.sql`

## Governance

### Amendment Process
- Constitution supersedes all other practices and conventions
- Amendments require:
  1. **Documentation**: Rationale, affected components, migration plan
  2. **Approval**: Team review and consensus
  3. **Version Update**: Semantic versioning (MAJOR.MINOR.PATCH)
  4. **Template Sync**: Update all dependent templates and documentation

### Compliance Verification
- **PR Reviews**: All pull requests MUST verify constitution compliance
- **Quality Gates**: Constitution principles enforced via linting, testing, code review
  - Use `make lint` for linting (see Makefile:3-4)
  - Use `make test` for testing (see Makefile:6-7)
  - Use `make test.security` for security checks (see Makefile:12-13)
- **Complexity Justification**: Deviations from simplicity principles require explicit justification in plan.md
- **Runtime Guidance**: Use `docs/coding-standards/` for detailed implementation guidance

### Versioning Policy
- **MAJOR**: Backward-incompatible governance changes or principle removals
- **MINOR**: New principles added or material expansions
- **PATCH**: Clarifications, wording, typo fixes

**Version**: 1.2.0 | **Ratified**: 2025-10-17 | **Last Amended**: 2025-11-18
