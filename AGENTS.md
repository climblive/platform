# AGENTS.md

## Git Worktrees

- Implement every new task in a new branch and worktree unless explicitly instructed otherwise.
- Fetch `origin` and base every new task branch on `origin/master`, unless explicitly instructed otherwise.
- Always create worktrees inside the main repository at `.local/worktrees/<name>`, never in `/tmp` or outside the repository.
- Use relative Git worktree links (`--relative-paths`) so worktrees remain accessible from both the host and the devcontainer.

## Coding Conventions

- **Comments**: Keep comments to an absolute minimum, preferably none.
- **Questions**: Always number questions addressed to the user so they can reference them.

### Backend (Go)

- **Error Handling**: Use custom error types in `domain/error.go`; wrap errors with `go-errors/errors` for stack traces.
- **Context**: Always pass `context.Context` as the first parameter to functions that perform I/O.
- **Interfaces**: Define dependencies as interfaces; implement in other packages.
- **Logging**: Use structured logging with `slog`.
- **SQL**: Keep business logic and validation in Go, not SQL (including `CHECK` constraints).

### Frontend (Svelte)

- **Svelte 5**: Use runes API (`$state`, `$derived`).
- **Effects**: Always avoid `$effect` unless absolutely necessary; prefer lifecycle hooks such as `onMount` for setup and cleanup.
- **API Calls**: Use TanStack Query through queries in the shared library.
- **Conditionals**: Always use braces for one-line conditionals; do not use shorthand `if (...) return ...` style.
- **Styling**: Component-scoped styles in plain CSS (prefer nesting).
- **Simplicity**: Question every extra wrapper element (including `<div>`) and CSS rule: is it really necessary, or can it be simplified? Prefer existing elements and default styles; add wrappers or styling only when needed.
- **Web Awesome**: Use the `webawesome` skill for Web Awesome components and styling.
- **Design Tokens**: Use Web Awesome design tokens whenever possible.
- **Theme**: Shared theme in `packages/lib/src/theme.css`.
- **Zod**: Always import as `import { z } from "@climblive/lib/utils"`.

## Testing Guidelines

- Always ask the user for confirmation before adding a test.
- Avoid redundant container visibility assertions when subsequent assertions already verify its content is visible.

### Backend

- The simulator (`backend/cmd/simulator`) must never have tests.
- Tests should primarily cover business logic and critical supporting infrastructure.
- Database/repository code and HTTP handlers remain untested unless explicitly requested.
- Do not add migration tests or database integration tests that require starting a database. The shared schema-parity test in `backend/database/migrations_test.go` is the only exception and must be retained.
- Keep unit tests for use cases, domain logic, and utilities alongside implementation files (`*_test.go`).
- Keep all tests for a use case in the corresponding `*_ucase_test.go` file; do not split individual operations into separate test files.
- Table-driven tests may be used when they improve readability, such as for small, simple tests. Never use them for complex business logic tests, including use case tests.
- Use case tests should focus on happy paths, bad credentials, and other use case-specific logic. Do not test every dependency error path; skip generic failures such as a database query failing.
- Use `stretchr/testify` for assertions.
- Mock interfaces using `stretchr/testify/mock`.
- Validator tests must keep one valid base-case test per validator and distinct validation mode to verify that the base fixture is accepted. Otherwise, cover invalid inputs and validation errors only; do not add extra valid-input or boundary cases.
- Always validate `domain.Tick` and `scores.Tick` test fixtures with `testutils.MustTick`, including after mutations. Only bypass validation for deliberately invalid inputs and zero-value "not found" placeholders.
- Use `testing/synctest` (via `synctest.Test`) when assertions or synchronization depend on time, not merely because the code calls `time.Now()`.
- Test as close to boundaries as possible, especially with `synctest`; use one nanosecond past a time boundary when testing rejection after it.

## Common Tasks

### Modifying database schema

1. Update model in MySQL Workbench (`backend/database/climblive.mwb`) and forward export to `backend/database/climblive.sql`.
2. Create a new Goose SQL migration in `backend/cmd/api/migrations/`. Use Go only when there is a clear reason SQL is unsuitable.
3. Update `backend/database/queries.sql` with new queries.
4. Run `sqlc generate` after any database model or query changes.

### Modify domain models

1. Update domain models in `backend/internal/domain/public.go` or `backend/internal/domain/id.go`.
2. Run `tygo generate` to generate updated TypeScript types.

## When making changes

1. Follow existing code style and patterns.
2. Make sure that `golangci-lint run` and `go test ./...` pass.
3. Make sure that `pnpm check` and `pnpm lint` pass.
4. Make sure to format front-end code using `pnpm format`.
5. Always commit and push completed work unless the prompt explicitly instructs otherwise or prohibits it.

When changes are expected to affect the appearance of the scorecard or admin results page (including shared components, themes, or screenshot sample data), always regenerate the website screenshots with `pnpm --filter e2e screenshots:www` from `web` and commit any updated images. Follow `web/e2e/README.md` for setup. Review the landing page at desktop and mobile widths after screenshot or device-preview layout changes.

For questions about specific subsystems, examine existing tests and implementation files in the relevant package.

## Pull Requests

- **Titles**: Should be formatted in the Conventional Commits format using only lowercase letters.
- **Descriptions**: Keep descriptions brief and on a high-level.
