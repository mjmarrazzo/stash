# Stash Specification v1

Created: 2026-06-07
Status: Approved by user on 2026-06-07
Review status: independent review not available/permitted in this session; structured self-review required before approval

## 1. Product Requirements

### Product Goal

Stash is a self-hosted, single-workspace web application for temporary cross-device content handoff. It should make the most common workflow fast enough to feel like a shared clipboard:

1. Open Stash.
2. Paste or upload content.
3. Save.
4. Open Stash on another reachable device.
5. Copy, open, preview, download, or share the content.

### Target Users

- One person moving content between their own devices.
- Small trusted groups on a home LAN, homelab, VPN, or private network.
- Users who prefer a simple self-hosted utility over cloud sync.

### Non-Goals

- Cloud SaaS.
- Multi-tenant accounts.
- Per-entry ACLs.
- Enterprise administration.
- Large file transfer.
- Long-term bookmark or document storage.
- Public pastebin replacement.

### Required v1 Features

- Create entries for plain text, URLs, images, screenshots, and small files.
- Paste-first creation workflow.
- Drag-and-drop and file picker uploads.
- Mobile-friendly upload flow.
- Recent active entries list.
- All active entries list.
- Search active text/URL entries and metadata.
- Filter by entry type.
- Sort by date.
- Copy text/URL content to clipboard via explicit button.
- Open URL entries.
- Preview images.
- Download files and original images.
- Generate QR codes for entries.
- Delete entries manually.
- Clear all active entries.
- Automatically expire entries.
- Optional whole-app authentication.
- Health endpoint and small runtime status surface.

### Optional v1 Features, If Low Cost

- Direct-content QR for short text/URL entries.
- Per-entry share-link disable/revoke.
- Async thumbnail status indicator.

### Explicitly Deferred

- Permanent/pinned entries.
- CLI client.
- Browser extension.
- Native mobile app.
- WebSocket live updates.
- OCR.
- File content indexing.
- App-level encryption at rest.
- Import/export.
- External object storage.
- Multi-user ownership.

## 2. User Stories

### Primary Clipboard Workflow

- As a user, I can open the app and immediately paste text into a visible composer so I do not need to navigate first.
- As a user, I can save pasted text with one clear action.
- As a user, I can open Stash on another device and see the newest entry first.
- As a user, I can copy a text entry with one tap or click.

### URL Workflow

- As a user, I can paste a URL and have it treated as a URL entry.
- As a user, I can copy the URL or open it in a new tab.
- As a user, I can generate a QR code for a URL entry and scan it from another device.

### Image/Screenshot Workflow

- As a user, I can paste, drag, or upload an image.
- As a user, I can see a thumbnail in the entry list.
- As a user, I can open a larger preview on mobile and desktop.
- As a user, I can download the original image.

### File Workflow

- As a user, I can upload a small file.
- As a user, I can see the filename, size, MIME type, and expiration time.
- As a user, I can download the file from another device.
- As a user, I receive a clear error if the file is too large.

### History and Cleanup Workflow

- As a user, I can browse all active entries.
- As a user, I can search/filter active entries.
- As a user, I can delete one entry or clear all active entries.
- As a user, I can rely on old entries disappearing automatically.

### Operational Workflow

- As an operator, I can deploy Stash as one container with one persistent volume.
- As an operator, I can configure retention, upload limits, auth, and storage paths with environment variables.
- As an operator, I can check health and basic storage/cleanup status.

## 3. Functional Requirements

### Entry Creation

- The API must accept text/URL creation as JSON.
- The API must accept image/file creation as multipart form data.
- The frontend must support text paste, image paste where browsers expose pasted files, drag-and-drop, and file picker upload.
- Creation requests must validate retention against configured bounds.
- Creation requests must classify content as `text`, `url`, `image`, or `file`.
- Creation requests must return the created entry metadata and content access URLs.

### Entry Viewing

- The API must list active entries sorted newest first by default.
- The API must support pagination using limit/offset or cursor semantics.
- The API must support filtering by type.
- The API must support search over text/URL bodies plus metadata.
- The frontend must present a paste composer and recent entries on the first screen.
- The frontend must include an all-active/history view.

### Clipboard

- Copy buttons must use explicit browser clipboard writes.
- The UI must show success/failure state after copy.
- The UI must not depend on automatic clipboard reads.
- Keyboard paste into the composer must work on desktop browsers.

### QR Codes

- Entry QR codes must encode a URL by default.
- Share URLs must use unguessable tokens.
- Direct-content QR generation may be exposed only for short text/URL entries that fit conservative QR size limits.
- QR code generation may be frontend-side for display, while token/share policy remains server-side.

### Retention

- Default retention is 24 hours.
- Built-in presets: 10 minutes, 1 hour, 24 hours, 7 days.
- Configurable maximum retention, capped at 30 days unless explicitly overridden by environment variable.
- v1 has no permanent entries.
- Expired entries must be removed from active lists, search, direct access, share links, and storage.

### Deletion

- A user can delete one entry.
- A user can clear all active entries.
- Deletion removes metadata, text bodies, blobs, thumbnails, share tokens, and search index rows.
- Deletion should be idempotent from the user's perspective.

### Status

- Health endpoint reports process/database/storage reachability.
- Status API reports:
  - active entry count,
  - configured upload limit,
  - configured retention defaults/bounds,
  - approximate storage used,
  - last cleanup run time,
  - last cleanup deleted count.

## 4. Non-Functional Requirements

### Performance

- The recent-entry page should load quickly on LAN-class networks.
- Text/URL create operations should complete in under 200 ms on typical homelab hardware, excluding cold starts and pathological disk I/O.
- File/image upload latency is bounded primarily by network and disk speed.
- Listing should avoid loading full blobs into memory.
- Thumbnail previews should avoid shipping original images into list views.

### Reliability

- SQLite must run with WAL mode.
- File writes must avoid orphaning database rows where possible.
- Cleanup must tolerate missing blob files and continue.
- Startup must create or migrate the database schema automatically.
- Config validation failures must be explicit at startup.

### Maintainability

- Domain rules must be pure and unit-tested.
- Echo handlers must stay thin.
- SQLite repositories must be behind interfaces at the application-service boundary.
- Filesystem storage must be behind a blob-store interface.
- Avoid complex abstractions that are only useful for future multi-user or cloud modes.

### Resource Usage

- Default max upload size: 25 MB.
- Default storage backend: local filesystem under the persistent volume.
- Thumbnail dimensions should be bounded.
- Cleanup should run on a modest interval without busy polling.

### Browser Support

- Target modern Chrome, Edge, Firefox, and Safari.
- Mobile Safari/Chrome must be usable.
- Clipboard behavior must degrade gracefully.

## 5. Architecture Overview

### Runtime Shape

Stash v1 should be one container:

- Go/Echo backend serves REST API.
- Go/Echo backend serves SvelteKit static CSR build.
- SQLite database and blob storage live under one mounted data directory.
- Background jobs run inside the Go process.

### Logical Layers

- `domain`: pure entry, retention, upload, share, QR, cleanup decisions.
- `app`: use cases/services orchestrating repositories, blob storage, clocks, token generation, and thumbnail generation.
- `http`: Echo routes, middleware, request parsing, response mapping.
- `sqlite`: migrations and repository implementations.
- `blob`: filesystem blob/thumbnail storage.
- `jobs`: cleanup and thumbnail background execution.
- `frontend`: SvelteKit CSR UI consuming REST API.

### Recommended Repository Layout

```text
backend/
  cmd/stash/main.go
  internal/config/
  internal/domain/
  internal/app/
  internal/http/
  internal/sqlite/
  internal/blob/
  internal/jobs/
  internal/thumb/
  migrations/
frontend/
  src/
  static/
  tests/
docker/
  entrypoint.sh
Dockerfile
docker-compose.yml
```

This keeps Go and SvelteKit boundaries clear while still producing a single deployable container.

## 6. Backend Design

### Core Domain Model

`Entry`:

- `id`: public UUID/ULID-style identifier.
- `type`: `text | url | image | file`.
- `title`: derived display title.
- `text_body`: only for text and URL entries.
- `url`: normalized URL for URL entries.
- `filename`: original filename for file/image entries.
- `mime_type`: detected MIME type.
- `size_bytes`: body/blob size.
- `blob_key`: stored object key for image/file original.
- `thumbnail_key`: stored object key for generated image thumbnail.
- `created_at`.
- `expires_at`.
- `share_token`: optional unguessable token.
- `share_enabled`: boolean.

### FDM Boundaries

Pure functions should include:

- `ClassifyText(input string) EntryKind`.
- `NormalizeURL(input string)`.
- `ValidateRetention(requested, config)`.
- `CalculateExpiry(createdAt, retention)`.
- `ValidateUpload(size, mime, filename, config)`.
- `DeriveDisplayTitle(entryInput)`.
- `ShouldGenerateThumbnail(mime)`.
- `ChooseQRPayload(entry, options, baseURL)`.
- `IsExpired(entry, now)`.
- `CleanupCandidates(entries, now)`.

These functions must receive all time/config/random-dependent values as explicit inputs. They should not read env vars, call `time.Now()`, touch files, open SQLite, or generate random tokens internally.

### Application Services

- `CreateTextEntry`.
- `CreateUploadEntry`.
- `ListEntries`.
- `GetEntry`.
- `GetSharedEntry`.
- `DeleteEntry`.
- `ClearEntries`.
- `SearchEntries`.
- `GetStatus`.
- `RunCleanup`.

Services coordinate side effects. They accept injected interfaces:

- `EntryRepository`.
- `SearchRepository`.
- `BlobStore`.
- `Thumbnailer`.
- `Clock`.
- `TokenGenerator`.
- `Logger`.

### Handler Strategy

Echo handlers should:

- Parse and validate transport-level shape.
- Enforce max request body size.
- Delegate product decisions to application services/domain functions.
- Map typed service errors to HTTP status codes.
- Return consistent JSON.

### Logging

- Use structured JSON logs by default.
- Include request ID, method, path, status, latency, entry ID when applicable, and error kind.
- Avoid logging entry text bodies, share tokens, or filenames at error level unless needed and sanitized.

## 7. Frontend Design

### CSR-Only SvelteKit

- Use SvelteKit static adapter.
- Disable SSR globally.
- Consume REST API from relative `/api/*` routes by default.
- Build static assets into the Go container.

### Primary Layout

First viewport:

- Header with app name, status/auth menu, and compact actions.
- Paste composer always visible.
- Retention preset selector near composer.
- Drop zone integrated into composer, not a separate landing surface.
- Recent entries immediately below.

Secondary views:

- All active entries/history.
- Entry detail/preview modal or route.
- Status/settings panel.

### Component Boundaries

- `Composer`: text paste/input, file picker, drag/drop, retention selector.
- `EntryList`: list orchestration, pagination, filters.
- `EntryCard`: compact item with type-specific actions.
- `EntryPreview`: image/file/text detail.
- `QRCodeModal`: share URL and optional direct payload.
- `SearchFilterBar`: search, type filter, sort.
- `StatusPanel`: operational settings/status.
- `AuthGate`: passphrase/token entry if auth is enabled.

### UX Rules

- Newest active entry must be visibly first after create.
- Text and URL entries should expose a copy button without opening details.
- URL entries should expose an open button.
- Image entries should show thumbnail and preview action.
- File entries should show filename, type, size, expiry, and download action.
- Expiration should be shown as relative time with exact timestamp in tooltip or detail.
- Empty state should focus on the composer, not marketing copy.
- Mobile controls must use touch-friendly sizes and avoid hover-only affordances.

## 8. API Specification

### Response Envelope

Use direct JSON objects for simple resources and typed error objects for failures.

Error shape:

```json
{
  "error": {
    "code": "upload_too_large",
    "message": "Upload exceeds the configured 25 MB limit"
  }
}
```

### Routes

Authentication:

- `POST /api/session` creates a browser session when auth is enabled.
- `DELETE /api/session` clears a browser session.
- `GET /api/session` returns auth/session status.

Entries:

- `POST /api/entries/text`
- `POST /api/entries/upload`
- `GET /api/entries`
- `GET /api/entries/{id}`
- `DELETE /api/entries/{id}`
- `POST /api/entries/clear`

Content:

- `GET /api/entries/{id}/content`
- `GET /api/entries/{id}/thumbnail`

Sharing:

- `POST /api/entries/{id}/share`
- `DELETE /api/entries/{id}/share`
- `GET /s/{token}`
- `GET /s/{token}/content`

Status:

- `GET /healthz`
- `GET /api/status`

### Create Text Request

```json
{
  "body": "hello",
  "retention": "24h",
  "share": false
}
```

### Entry Response

```json
{
  "id": "01J...",
  "type": "text",
  "title": "hello",
  "body": "hello",
  "url": null,
  "filename": null,
  "mimeType": "text/plain; charset=utf-8",
  "sizeBytes": 5,
  "createdAt": "2026-06-07T12:00:00Z",
  "expiresAt": "2026-06-08T12:00:00Z",
  "shareEnabled": false,
  "shareUrl": null,
  "contentUrl": "/api/entries/01J.../content",
  "thumbnailUrl": null
}
```

### List Query

`GET /api/entries?type=image&q=screenshot&sort=created_desc&limit=50&offset=0`

### HTTP Status Mapping

- `400`: invalid request, invalid retention, invalid type.
- `401`: auth required.
- `403`: auth valid but action disabled by config.
- `404`: missing or expired entry/share token.
- `413`: upload too large.
- `415`: unsupported media type.
- `500`: unexpected server error.

## 9. Database Schema

SQLite with WAL enabled.

### `entries`

```sql
CREATE TABLE entries (
  id TEXT PRIMARY KEY,
  kind TEXT NOT NULL CHECK (kind IN ('text', 'url', 'image', 'file')),
  title TEXT NOT NULL,
  text_body TEXT,
  url TEXT,
  filename TEXT,
  mime_type TEXT NOT NULL,
  size_bytes INTEGER NOT NULL DEFAULT 0,
  blob_key TEXT,
  thumbnail_key TEXT,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL,
  share_enabled INTEGER NOT NULL DEFAULT 0,
  share_token_hash TEXT,
  created_ip TEXT,
  user_agent TEXT
);
```

### Indexes

```sql
CREATE INDEX idx_entries_created_at ON entries(created_at DESC);
CREATE INDEX idx_entries_expires_at ON entries(expires_at);
CREATE INDEX idx_entries_kind ON entries(kind);
CREATE UNIQUE INDEX idx_entries_share_token_hash
  ON entries(share_token_hash)
  WHERE share_token_hash IS NOT NULL;
```

### Search

Use SQLite FTS5 for searchable text:

```sql
CREATE VIRTUAL TABLE entries_fts USING fts5(
  id UNINDEXED,
  title,
  text_body,
  url,
  filename,
  mime_type
);
```

Repository writes must keep `entries_fts` synchronized with `entries`.

### `app_state`

```sql
CREATE TABLE app_state (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
```

Use for cleanup metadata such as last run time and deleted count. Avoid storing complex mutable settings in SQLite for v1; environment variables remain the source of config truth.

## 10. File Storage Strategy

### Layout

All persistent data lives under `STASH_DATA_DIR`, default `/data`.

```text
/data/
  stash.db
  blobs/
    originals/
      ab/cd/{entry_id}
    thumbnails/
      ab/cd/{entry_id}.webp
```

### Blob Keys

- Generate blob keys from entry IDs and a short sharded path prefix.
- Do not trust original filenames for storage paths.
- Preserve original filenames only in metadata and `Content-Disposition`.

### Upload Handling

- Enforce max request body size at HTTP middleware.
- Stream multipart file to a temporary file under the data directory.
- Detect MIME type from file content where practical, not only client headers.
- Validate size and MIME before finalizing metadata.
- Move temp file into final blob path after domain acceptance.

### Thumbnail Generation

Recommendation: generate image thumbnails synchronously for v1 if the image is under the accepted upload limit and image decoding succeeds quickly. If thumbnail generation fails, create the entry anyway and log a structured warning.

Reasoning: asynchronous thumbnail queues add status complexity. Synchronous best-effort thumbnails are simpler and adequate for 25 MB uploads.

### Deletion

- Deleting an entry removes original blob and thumbnail if present.
- Missing files are logged as warnings and do not fail cleanup/deletion.
- If DB deletion succeeds but file deletion fails, cleanup should retry orphan removal opportunistically.

## 11. Security Model

### Trust Boundary

v1 is designed for trusted LAN, private VPN, or reverse-proxy-protected environments. It is not hardened as a public anonymous pastebin.

### Authentication

Default recommendation:

- Auth enabled when `STASH_AUTH_SECRET` is set.
- If `STASH_AUTH_REQUIRED=true` and no secret is set, startup fails.
- Browser auth uses secure, HTTP-only session cookies derived from the shared secret.
- API access supports `Authorization: Bearer <token>` when `STASH_API_TOKEN` is configured.
- Anonymous mode is allowed only when `STASH_AUTH_REQUIRED=false`.

### Share Links

- Share links use high-entropy tokens.
- Store only a token hash in SQLite.
- Share links only expose the single entry and its content.
- Share links expire with the entry.
- Share links can be disabled globally with config.
- Share links should not allow mutation or deletion.

### Content Safety

- Text content should render escaped by default.
- URL opening should use normal browser navigation and safe `rel` attributes.
- File downloads should set `Content-Disposition: attachment` for generic files.
- Image previews should serve with detected image MIME type.
- Do not execute uploaded HTML/SVG as trusted app content.

### CSRF

- If cookie session auth is used, mutating API requests should require same-origin requests and CSRF protection or a same-site strict cookie policy.
- For v1, use `SameSite=Strict` session cookies and reject cross-origin unsafe requests unless CORS is explicitly configured.

## 12. Docker and Deployment Strategy

### Single Container

Multi-stage Docker build:

1. Build frontend with Node/pnpm.
2. Build Go binary.
3. Copy static frontend assets into the backend image.
4. Runtime image contains Go binary, static assets, and no dev toolchain.

### Container Runtime

- Default listen address: `0.0.0.0:8080`.
- Persistent volume mounted at `/data`.
- Healthcheck calls `/healthz`.
- Runs as non-root user where practical.

### Docker Compose

Compose should define:

- `stash` service.
- Port mapping `8080:8080`.
- Volume `stash-data:/data`.
- Environment variables for auth, retention, upload limits, logging.

### Reverse Proxy

Document support for reverse proxies by setting:

- `STASH_PUBLIC_URL`.
- forwarded headers trust configuration, if needed.
- HTTPS termination outside the container.

Avoid making reverse proxy exposure the default security posture.

## 13. Configuration Model

Environment variables are source of truth.

| Variable | Default | Notes |
| --- | --- | --- |
| `STASH_ADDR` | `:8080` | Go listen address |
| `STASH_DATA_DIR` | `/data` | DB and blob root |
| `STASH_PUBLIC_URL` | empty | Required for absolute share URLs in some proxy setups |
| `STASH_AUTH_REQUIRED` | `true` | Set `false` for anonymous LAN mode |
| `STASH_AUTH_SECRET` | empty | Required when auth is required |
| `STASH_API_TOKEN` | empty | Optional bearer token |
| `STASH_SHARE_LINKS_ENABLED` | `true` | Global share links switch |
| `STASH_DEFAULT_RETENTION` | `24h` | Must be <= max |
| `STASH_MAX_RETENTION` | `720h` | 30 days |
| `STASH_CLEANUP_INTERVAL` | `5m` | Background cleanup cadence |
| `STASH_MAX_UPLOAD_BYTES` | `26214400` | 25 MB |
| `STASH_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `STASH_LOG_FORMAT` | `json` | JSON default |
| `STASH_THUMBNAIL_MAX_DIMENSION` | `512` | Longest side |

Configuration parsing must be validated through pure-ish config validation functions that receive env-derived values as inputs and return typed config or errors.

## 14. Cleanup and Retention Strategy

### Expiration

- Entries expire at `expires_at`.
- Expired entries should be filtered out of normal reads even before cleanup physically deletes them.
- Direct lookup of expired entries returns `404`.
- Share-token lookup of expired entries returns `404`.

### Cleanup Job

- Runs at startup after migrations.
- Runs every `STASH_CLEANUP_INTERVAL`.
- Finds expired entries in batches.
- Deletes associated blobs/thumbnails.
- Deletes entries and FTS records.
- Updates `app_state` with last cleanup time and deleted count.
- Logs count, duration, and warnings.

### Race Conditions

- If an entry expires between list and content fetch, content fetch may return `404`; UI should refresh or show expired state.
- If deletion races with download, either successful download or `404` is acceptable.
- Cleanup should be idempotent.

## 15. Future Extension Points

- CLI client using bearer token and REST API.
- Browser extension for quick send.
- iOS/Android shortcuts using REST API.
- Optional WebSocket/SSE updates for multi-device live refresh.
- App-level encryption with explicit key management design.
- External blob storage adapter.
- Import/export.
- Pinned/permanent entries if product direction expands beyond temporary handoff.
- Optional multi-profile support, only if strong user need appears.

## 16. Implementation Phases

### Phase 0: Project Scaffold

- Create Go module and backend layout.
- Create SvelteKit CSR app with Flowbite Svelte and Tailwind.
- Add Docker skeleton and Compose skeleton.
- Add test/lint scripts.

### Phase 1: Domain Model and Configuration

- Implement pure domain package for retention, classification, upload validation, QR policy, and cleanup eligibility.
- Implement config parsing/validation.
- Unit tests first.

### Phase 2: Persistence and Storage

- Add SQLite migrations, repositories, FTS, WAL setup.
- Add filesystem blob store.
- Add repository/blob integration tests.

### Phase 3: Create/List/Get/Delete API

- Add Echo server, routes, structured logging, error mapping.
- Implement text and upload creation.
- Implement list, detail, content, thumbnail, delete, clear.
- API integration tests first.

### Phase 4: Auth and Sharing

- Add optional auth middleware, session routes, bearer token support.
- Add share token create/revoke/read/content routes.
- Add QR payload support.
- Auth/share integration tests first.

### Phase 5: Cleanup and Status

- Add cleanup job.
- Add status and health endpoints.
- Add cleanup integration tests.

### Phase 6: Frontend Core UX

- Build paste-first composer.
- Build recent/all entries UI.
- Build copy/open/preview/download/delete/clear flows.
- Add responsive mobile layout.
- Add frontend unit/component tests where useful.

### Phase 7: E2E and Deployment

- Add Playwright e2e for text handoff, URL handoff, upload/download, auth gate, share link, expiry/delete behavior.
- Finalize Dockerfile and Compose.
- Verify container boot, health, static app serving, and persistence volume behavior.

## 17. Risks and Tradeoffs

### Optional Auth vs. Friction

Auth protects accidental exposure, but a shared passphrase adds one step. The recommended default keeps auth available and safe for reverse-proxy/private deployments while allowing explicit anonymous LAN mode.

### Share URLs vs. Privacy

Share URLs make QR scanning reliable and support files/images, but tokens become bearer credentials. High-entropy tokens, token hashing, expiry, and revoke support keep this acceptable for v1.

### Direct QR Content

Direct QR content can work offline for short text/URLs, but QR capacity, scanning reliability, and accidental data exposure make it a secondary action rather than the default.

### SQLite + Local Files

SQLite and filesystem blobs are simple and reliable for personal deployments. They are not ideal for distributed scaling, but that is outside the product goal.

### Synchronous Thumbnail Generation

Synchronous best-effort thumbnails keep v1 simpler. Very large images can slow create responses, but the 25 MB upload limit and bounded thumbnail decode make this manageable. If this proves painful, an async queue can be added later.

### No Permanent Entries

Permanent entries would increase product ambiguity and retention complexity. v1 should stay temporary. Users needing longer storage can use the 7-day preset or configured max retention.

### No WebSockets

Manual refresh or polling is simpler. If the core workflow needs instant cross-device updates, SSE/WebSockets can be added later without changing the data model.

## 18. Testing Strategy

### Unit Tests

Pure domain tests must be table-driven and mock-free:

- text vs URL classification,
- URL normalization,
- retention validation,
- max retention enforcement,
- expiry calculation,
- upload size and MIME acceptance,
- title derivation,
- QR payload choice,
- cleanup eligibility.

### Backend Integration Tests

- SQLite migration and repository behavior.
- FTS indexing and search.
- Blob write/read/delete.
- Text entry lifecycle.
- Upload entry lifecycle.
- Auth-required and anonymous modes.
- Share token create/revoke/read.
- Expired entry filtering.
- Cleanup deletion of metadata and files.

### Frontend Tests

- Composer state transitions.
- Entry card actions by type.
- Retention selector behavior.
- API client error handling.

### E2E Tests

Use Playwright against the running app:

- create text on one browser context and copy from another,
- create URL and open/share QR URL,
- upload image and view thumbnail/preview,
- upload file and download,
- auth gate with valid/invalid passphrase,
- delete and clear flows,
- expired entry no longer accessible.

### TDD Requirement

Every implementation task in `plan.v1.md` must specify:

- red test file(s),
- red command,
- expected failure,
- implementation files,
- green command,
- acceptance criteria.

## 19. Open Decisions Before Implementation

The following are recommendations unless changed at the spec gate:

- Use ULID-style IDs for sort-friendly unique entry IDs.
- Store text bodies inline in `entries` for v1 simplicity.
- Store only hashed share tokens.
- Use synchronous best-effort thumbnails.
- Use passphrase-backed cookie sessions plus optional bearer token.
- Use page polling/refresh, not WebSockets.
- Use offset pagination for v1 simplicity; cursor pagination can be added later.

## 20. Acceptance Criteria For v1

- A user can run Stash with Docker Compose and a persistent volume.
- The app boots with a valid configuration and exposes `/healthz`.
- A user can create, retrieve, copy, and delete text entries.
- A user can create, retrieve, open, and QR-share URL entries.
- A user can upload, preview, retrieve, and delete images.
- A user can upload, download, retrieve, and delete small files.
- Entries expire automatically and are inaccessible after expiration.
- Cleanup deletes expired metadata and files.
- Optional auth blocks unauthenticated API/UI access when enabled.
- Anonymous mode works only when explicitly configured.
- Tests cover pure domain rules, backend integration, and core e2e workflows.
