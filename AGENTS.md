# AGENTS Instructions

## Setup commands
- Run migrations: `migrate -path migrations/pgsql -database "$DATABASE_URL" up`

## Code style
- Go 1.26 managed by Bazel (not required locally).
- Read existing related files to learn patterns and naming conventions before writing new code.
- Linting config: `.golangci.yml` per service. Mocks (`*_mock.go`) are excluded.
- Do not re-alias types across layers (e.g., `type Specifications = query.Specifications`). Import and use directly.

### Go language rules
- Use `any` instead of `interface{}`.
- Package names: short, lowercase, single-word (no underscores or mixedCaps).
- Multi-word identifiers: `MixedCaps` or `mixedCaps`.
- Private functions go before public ones in a file.
- Private variables/constants go at the top of each file, grouped: `var ( ... )`.
- Error is always the last return value.

### Structs & constructors
- Use defined structs; no anonymous structs. Structs use public fields.
- Create a constructor (`NewX`) only when it includes business validation and returns an error.
- Do not use constructors in repositories or infrastructure — use plain structs.
- Struct, its methods, and constructor must all live in the same file.

## Testing instructions

### Commands
- Run tests: `make test`
- Run linting: `make lint`
- Run security check: `make test.security`
- Use `go test` to verify your work — never `go build` or `go run`.
- Ensure your changes do not break `make lint`, `make test`, and `make test.security`.

### Coverage scope
- Tests cover `domain/`, `application/`, and `infrastructure/` layers only.
- Do not create unit tests for `delivery/` layers.

### Before touching any test file
- **Read the entire test file first.** Never edit based on partial context.
- Identify the exact struct field names in the test table before writing anything.
- If the function under test uses factory functions, read their signatures before using them.
- **Never use `sed`, `awk`, or any regex-based shell command to edit `.go` files.** Always use full-block rewrites or exact string replacement.

### Test structure
- All tests must be table-driven using a named struct slice.
- Always use `tt` as the loop variable and `t.Run(tt.name, ...)` for subtests.
- Always include `name string` as the first field in the test struct.
- Always include `wantErr bool` if the function under test returns an error.
- Use `github.com/stretchr/testify` — `assert.*` for non-fatal checks, `require.*` when the test cannot meaningfully continue on failure.
- Always put `expected` before `actual`: `assert.Equal(t, tt.expected, result)`.
- Use `assert.ErrorIs(t, err, ErrSomething)` for specific error checks, not plain `assert.Error`.
- Never use `assert.True(t, a == b)` — always use `assert.Equal`.

```go
func TestSomething(t *testing.T) {
    tests := []struct {
        name     string
        input    InputType
        expected ExpectedType
        wantErr  bool
    }{
        {
            name:     "success - valid input",
            input:    NewInputType(...),
            expected: NewExpectedType(...),
            wantErr:  false,
        },
        {
            name:    "error - invalid input",
            input:   NewInputType(...),
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result, err := FunctionUnderTest(tt.input)
            if tt.wantErr {
                require.Error(t, err)
                return
            }
            require.NoError(t, err)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

### Adding or updating test cases
- **Always rewrite the entire `tests := []struct{...}{...}` block.** Never insert or patch individual lines inside it.
- Preserve all existing test cases unless explicitly told to remove one.
- Preserve the existing struct field order exactly — do not reorder fields.
- Always put a trailing comma after the last field value and after the last struct entry — missing trailing commas are a syntax error in Go.

```go
// Good — trailing commas
{
    name:     "success",
    input:    NewInputType(...),
    expected: NewExpectedType(...),
    wantErr:  false,   // ← trailing comma
},                     // ← trailing comma

// Bad — syntax error
{
    name:     "success",
    input:    NewInputType(...),
    expected: NewExpectedType(...),
    wantErr:  false    // ← missing comma
}                      // ← missing comma
```

### Constructing objects in tests
- **Always use factory functions (constructors, `NewX`), never raw struct literals.**
- If no suitable factory function exists, ask before inventing a struct literal.
- Use or create reusable variables in `test/testdata/testdata.go` where possible.
- Mocks are generated with Mockery — always use `mockery` (per `.mockery.yml`), never write mocks by hand.

### After every test edit
- Run the specific test first: `go test ./path/to/package/... -v -run TestFunctionName`
- If it passes, run the full suite: `cd niro/go/<service> && make test`
- If it fails, fix it before moving to the next task.
- If it fails twice with no clear cause, stop and explain what you observe — do not keep guessing.

## Error handling
- Errors are defined in each service's `pkg/errs/codes.go`.
- If you create new error codes, add their translations in `translations/errors.en.toml` and `translations/errors.id.toml`.
- Error message translations start with lowercase.
- Never expose infrastructure/technical errors externally. Log the raw error; return a dedicated error.
- Infrastructure errors → HTTP 5xx, JSON status `"error"`.
- Business/validation errors → HTTP 4xx, JSON status `"fail"`.

## Database migrations
- Use [golang-migrate](https://github.com/golang-migrate/migrate) for SQL changes.
- Create a new migration: `migrate create -ext sql -dir migrations/pgsql <description>`
- File format: `YYYYMMDDHHmmss_description.{up,down}.sql` in `migrations/pgsql/`.
- The `YYYYMMDDHHmmss` prefix must be the **current timestamp** (not zero or placeholder values). Use `date +%Y%m%d%H%M%S` to generate it.
- Always provide both `.up.sql` and `.down.sql` files.

### SQL schema rules
- Table names: **plural**, **snake_case** (e.g., `product_descriptions`).
- Many-to-many tables: **double underscore** (e.g., `users__groups`).
- Column names: **snake_case**.
- Index names: `_INDEX` suffix (e.g., `secured_email_INDEX`).
- Always include `created_at`. Include `deleted_at` for soft deletes.
- Index: foreign keys, unique columns, second identifiers (e.g., `secured_email`), and full-text search columns.
- Primary keys: unsigned int (PostgreSQL: int or bigint), NanoID string, or UUID.

## JSON API response
All HTTP responses must follow this structure exactly:

```json
{
  "status": "success | fail | error",
  "data": {},
  "error": {
    "message": "...",
    "code": "...",
    "errors": [{ "message": "...", "code": "..." }]
  },
  "meta": {
    "pagination": {
      "currentPage": 1,
      "perPage": 10,
      "total": 100,
      "totalPages": 10
    }
  }
}
```

- `status` and `data` are always required.
- `error` is present only on `fail` and `error` statuses.
- `meta.pagination` is required when returning paginated lists.

## Performance
- Use **Map** for O(1) lookups when iterating or deduplicating in-memory data. Use slices for ordered data or repository return values.
- Issue a **single JOIN query** instead of multiple sequential queries to the database if possible.
- Use **goroutines** to parallelize independent I/O operations (e.g., calling two external services concurrently).

## Branch naming
- Format: `<type>/<short-description>`
- Types: `feat`, `fix`, `test`, `refactor`, `chore`, `ci`, `docs`
- Examples: `feat/ciam-update-permission`, `fix/ciam-embed-translations`, `test/ciam-application-coverage`

## Commit message
- Format: `<type>: [<author>][<ticket>] <description>`
- `<author>`: use the current git username (`git config user.name`)
- Types: `feat`, `fix`, `test`, `refactor`, `chore`, `ci`, `docs`
- Examples:
  - `feat: [john][GX-123] add PUT /iam/permissions/{permissionId} endpoint`
  - `fix: [jane][GX-456] embed i18n translation files in binary`
  - `test: [john][GX-123] improve CIAM application layer unit test coverage`

## MR instructions
- Use `glab` CLI for merge requests: `glab mr create --fill --yes --target-branch main`
- To check MR status: `glab mr view`
- To list MR pipelines: `glab ci list`
