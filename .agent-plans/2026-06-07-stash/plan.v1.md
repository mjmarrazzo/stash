# Stash Implementation Plan v1

Created: 2026-06-07
Spec: `spec.v1.md`
Status: approved for full-auto execution by user instruction

## Execution Rules

- Execute tasks in order.
- Keep this plan read-only during execution; write progress to `progress.json`.
- For behavioral tasks, create the red test first, run the listed red command, confirm the expected failure, implement, then run the green command.
- Keep domain decisions pure and mock-free.
- Use adapters for Echo, SQLite, filesystem, time, randomness, thumbnails, and browser APIs.
- Do not introduce multi-user permissions, cloud storage, or non-v1 features.

## Task 1: Repository Scaffold and Backend Module

Status: PENDING

Files:

- `go.mod`
- `backend/cmd/stash/main.go`
- `backend/internal/config/config.go`
- `backend/internal/config/config_test.go`
- `backend/internal/domain/*.go`
- `backend/internal/domain/*_test.go`
- `.gitignore`
- `README.md`

Red test steps:

- Add backend domain/config tests that import not-yet-created implementation symbols.

Red command:

```sh
go test ./backend/internal/domain ./backend/internal/config
```

Expected failure:

- Compile failures for missing domain/config types and functions.

Implementation steps:

- Initialize Go module.
- Add Echo, SQLite, ULID, and supporting Go dependencies.
- Implement config parsing and validation.
- Implement pure domain functions for entry kind, URL normalization, retention, expiry, upload validation, title derivation, QR payload policy, and cleanup eligibility.
- Add a minimal `main.go` placeholder that will later wire the server.

Green command:

```sh
go test ./backend/internal/domain ./backend/internal/config
```

Acceptance criteria:

- Pure domain/config tests pass.
- No filesystem, database, HTTP, clock, or random calls exist inside pure domain functions.

## Task 2: SQLite Repository, Migrations, and Blob Store

Status: PENDING

Files:

- `backend/internal/sqlite/db.go`
- `backend/internal/sqlite/repository.go`
- `backend/internal/sqlite/repository_test.go`
- `backend/internal/blob/store.go`
- `backend/internal/blob/store_test.go`
- `backend/internal/app/types.go`

Red test steps:

- Add integration tests for migrations, create/list/get/delete, FTS search, expired filtering, share token hash lookup, and blob write/read/delete.

Red command:

```sh
go test ./backend/internal/sqlite ./backend/internal/blob
```

Expected failure:

- Compile failures for missing SQLite and blob store implementations.

Implementation steps:

- Implement SQLite open/migrate with WAL enabled.
- Create `entries`, indexes, `entries_fts`, and `app_state`.
- Implement repository methods for entries, search, share token lookup, cleanup candidates, deletes, clear, and app state.
- Implement filesystem blob store with sharded paths, temp writes, reads, and deletes.

Green command:

```sh
go test ./backend/internal/sqlite ./backend/internal/blob
```

Acceptance criteria:

- Integration tests pass against temporary SQLite databases and temporary data dirs.
- Repository filters expired entries from normal reads.
- Blob store never trusts original filenames for paths.

## Task 3: Application Services

Status: PENDING

Files:

- `backend/internal/app/service.go`
- `backend/internal/app/service_test.go`
- `backend/internal/thumb/thumb.go`

Red test steps:

- Add service tests for text creation, upload creation, list/get/delete/clear, share create/revoke, cleanup, and status using in-memory fakes for repo/blob/clock/token generation.

Red command:

```sh
go test ./backend/internal/app ./backend/internal/thumb
```

Expected failure:

- Compile failures for missing service and thumbnail implementations.

Implementation steps:

- Define service interfaces and typed errors.
- Implement text and upload entry use cases around pure domain decisions.
- Implement content and thumbnail retrieval metadata.
- Implement share token creation/revoke using token hash persistence.
- Implement cleanup orchestration.
- Implement best-effort thumbnail generation with standard Go image packages.

Green command:

```sh
go test ./backend/internal/app ./backend/internal/thumb
```

Acceptance criteria:

- Service tests pass without real SQLite or HTTP.
- Thumbnail failures do not block entry creation.
- Expired entries resolve as not found.

## Task 4: Echo API, Auth, Logging, and Backend Integration

Status: PENDING

Files:

- `backend/internal/http/server.go`
- `backend/internal/http/handlers.go`
- `backend/internal/http/auth.go`
- `backend/internal/http/responses.go`
- `backend/internal/http/server_test.go`
- `backend/cmd/stash/main.go`

Red test steps:

- Add API integration tests using `httptest` for session status/login/logout, text create/list/get/content/delete, upload create/content, auth-required mode, anonymous mode, share read/content, clear, health, and status.

Red command:

```sh
go test ./backend/internal/http
```

Expected failure:

- Compile failures for missing HTTP server/routes.

Implementation steps:

- Wire Echo server with middleware, request ID, structured logging, request size limit, auth middleware, and routes from the spec.
- Map typed app errors to HTTP status/error JSON.
- Implement cookie session auth and optional bearer token auth.
- Implement static file fallback hook for frontend assets.
- Wire real config, SQLite repo, blob store, thumbnailer, cleanup job, and graceful startup in `main.go`.

Green command:

```sh
go test ./backend/internal/http
```

Acceptance criteria:

- API tests pass.
- Auth-required mode blocks unauthenticated mutating and reading endpoints.
- Anonymous mode only works when configured.

## Task 5: Cleanup Job and Runtime Wiring

Status: PENDING

Files:

- `backend/internal/jobs/cleanup.go`
- `backend/internal/jobs/cleanup_test.go`
- `backend/cmd/stash/main.go`

Red test steps:

- Add tests that the cleanup runner invokes cleanup on interval, records status, and stops on context cancellation.

Red command:

```sh
go test ./backend/internal/jobs
```

Expected failure:

- Compile failures for missing jobs package.

Implementation steps:

- Implement cleanup runner using context and ticker.
- Run cleanup once on startup.
- Expose cleanup status through the app service/status API.

Green command:

```sh
go test ./backend/internal/jobs
```

Acceptance criteria:

- Cleanup runner tests pass.
- The server can be started with temp data dir and valid env.

## Task 6: Frontend Scaffold, API Client, and Core Components

Status: PENDING

Files:

- `frontend/package.json`
- `frontend/pnpm-lock.yaml`
- `frontend/svelte.config.js`
- `frontend/vite.config.ts`
- `frontend/tsconfig.json`
- `frontend/src/app.css`
- `frontend/src/routes/+layout.ts`
- `frontend/src/routes/+layout.svelte`
- `frontend/src/routes/+page.svelte`
- `frontend/src/lib/api.ts`
- `frontend/src/lib/types.ts`
- `frontend/src/lib/components/*.svelte`
- `frontend/src/lib/api.test.ts`
- `frontend/src/lib/components/*.test.ts`

Red test steps:

- Add Vitest tests for API client error handling and core component state where practical.

Red command:

```sh
pnpm --dir frontend test -- --run
```

Expected failure:

- Missing package scripts/components or failing imports.

Implementation steps:

- Create SvelteKit CSR app manually.
- Install SvelteKit, Svelte, Vite, Tailwind, Flowbite Svelte, Vitest, Testing Library, QR code library, and Playwright dependency.
- Disable SSR.
- Implement typed API client.
- Implement paste-first composer, entry list/card, preview modal, QR modal, auth gate, filter bar, and status panel.
- Build responsive Tailwind/Flowbite UI.

Green command:

```sh
pnpm --dir frontend test -- --run
```

Acceptance criteria:

- Frontend unit tests pass.
- UI supports create/list/copy/open/preview/download/delete/clear/share flows against the API contract.

## Task 7: End-to-End Tests

Status: PENDING

Files:

- `frontend/playwright.config.ts`
- `frontend/tests/e2e/stash.spec.ts`
- `backend/internal/http/testserver_helpers_test.go` or equivalent test runtime support if needed

Red test steps:

- Add Playwright tests for core workflows before all UI/API glue is complete.

Red command:

```sh
pnpm --dir frontend e2e
```

Expected failure:

- Failing tests due missing running app or incomplete workflows.

Implementation steps:

- Configure Playwright web server to build frontend and run the Go backend with a temp data dir in anonymous mode.
- Cover text handoff, URL/share QR link, image upload preview, file upload download, delete/clear, and auth gate.
- Add stable test IDs only where accessible selectors are insufficient.

Green command:

```sh
pnpm --dir frontend e2e
```

Acceptance criteria:

- E2E tests pass locally.
- Tests exercise browser-visible behavior, not only API responses.

## Task 8: Docker, Compose, Docs, and Final Verification

Status: PENDING

Files:

- `Dockerfile`
- `docker-compose.yml`
- `.dockerignore`
- `README.md`
- `.agent-plans/2026-06-07-stash/verify.json`

Red test steps:

- Add documentation and container build commands to final verification before Dockerfile is complete.

Red command:

```sh
docker build -t stash:dev .
```

Expected failure:

- Missing or incomplete Dockerfile/build inputs.

Implementation steps:

- Implement multi-stage Dockerfile building frontend static assets and Go binary.
- Serve frontend assets from Go.
- Add Compose with persistent volume and env examples.
- Document local dev, tests, Docker, retention/auth config, and reverse proxy notes.
- Run final verification gate.

Green command:

```sh
go test ./...
pnpm --dir frontend test -- --run
pnpm --dir frontend build
pnpm --dir frontend e2e
docker build -t stash:dev .
```

Acceptance criteria:

- All green commands pass or failures are captured in `verify.json` with exact causes.
- Single container can boot with a persistent `/data` volume.
- Final response reports verification evidence and any residual risk.
