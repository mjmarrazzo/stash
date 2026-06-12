# Stash Handoff

Created: 2026-06-07

## Product Intent

Stash is a self-hosted web application for temporarily moving small pieces of content between devices. The primary workflow is:

1. Open Stash on one device.
2. Paste text, URL, image, screenshot, or a small file.
3. Save it.
4. Open Stash on another reachable device.
5. Retrieve, copy, open, or download the content within seconds.

The product is for personal use, home labs, trusted local networks, and small shared environments. It is not a cloud SaaS product and should avoid multi-tenant concepts, complex permission systems, enterprise administration, and premature scalability work.

## Accepted Defaults

- Access model: optional single-user/shared passphrase or API token authentication, disabled only by explicit configuration.
- Threat model: trusted LAN/private network/VPN first. Public internet exposure behind a reverse proxy can be documented but is not a v1 security claim.
- Primary UX: paste-first composer always visible with recent active entries below.
- Entry access: normal app/API access by default; optional unguessable share links for QR code and direct-entry handoff.
- QR behavior: URL QR by default. Direct-content QR only for short text/URL entries as an explicit optional action.
- Retention: global default with per-entry presets. Default 24 hours. Presets include 10 minutes, 1 hour, 24 hours, and 7 days. Max retention 30 days.
- Permanent entries: not in v1.
- Upload size: default max 25 MB per entry, configurable by admin environment variables.
- Encryption at rest: filesystem-level protection only in v1; no app-level encryption.
- Images: server-side thumbnail generation for image uploads.
- Clipboard: explicit paste/copy actions; no reliance on automatic clipboard reads.
- Search: text/URL bodies and metadata only; no OCR or file-content indexing.
- API clients: REST API leaves room for CLI/shortcut clients, but those clients are not built in v1.
- Deployment: single container serves frontend static assets from the Go/Echo server. Compose supports volume/env wiring.
- Backups: SQLite database plus storage directory are the backup unit. No v1 export/import.
- Multi-user model: single workspace, optional shared auth, no per-user ownership or permissions.
- Expiration: expired entries delete content and metadata completely.
- Operational visibility: health endpoint plus small status/settings panel showing storage used, active entries, configured max upload size, and cleanup status.

## Technology Constraints

Backend:

- Go.
- Echo framework.
- REST API first.
- SQLite unless a clear blocker appears.
- Structured logging.
- Environment variable configuration.
- Background cleanup jobs.

Frontend:

- SvelteKit.
- CSR only, no SSR.
- Flowbite Svelte.
- Tailwind CSS.
- Mobile-friendly responsive design.

Deployment:

- Docker.
- Multi-stage build.
- Single container preferred.
- Docker Compose support.
- Persistent storage volume.
- Easy self-hosting.

## Engineering Constraints

- Use functional domain modeling for core product decisions.
- Keep handlers, application services, repositories, and pure domain logic separated.
- Put parsing, time, filesystem, SQLite, HTTP, randomness, and network interactions at the edge.
- Unit-test pure domain rules without mocks.
- Use TDD for behavioral tasks: red test first, implementation second, green verification third.
- Include integration/API tests around persistence, upload/download, cleanup, and auth behavior.
- Include e2e tests for the core cross-device-style workflows.

## Initial Domain Decisions

Pure domain logic should own:

- Entry type classification.
- Retention preset validation and expiry calculation.
- Maximum retention enforcement.
- Upload acceptance rules by file size and MIME family.
- Share token policy and QR payload choice.
- Entry lifecycle state transitions.
- Cleanup eligibility decisions.

Application services should own:

- Orchestrating domain decisions with repositories, blob storage, thumbnail generation, token generation, and clock.
- Returning typed errors for handlers to translate into HTTP responses.

Handlers should own:

- HTTP request parsing.
- Multipart/file extraction.
- Response shape.
- Authentication middleware attachment.

Repositories and adapters should own:

- SQLite persistence.
- Full-text search indexing.
- Filesystem blob and thumbnail storage.
- Background job scheduling and execution.
- Structured logging integration.

## Open Decisions For Spec

- Whether text body should be stored inline in the `entries` table, in a separate `entry_text` table, or in a unified blob model.
- Exact auth mechanism for browser sessions: static bearer token, passphrase cookie session, or both.
- Whether share links should be disabled globally by config.
- Whether deleted/expired blob files should be hard-deleted immediately or first marked then swept.
- Whether thumbnail generation happens synchronously before create response or asynchronously soon after.
- Exact API route names and response envelopes.
- Exact frontend route layout and component boundaries.

## Out Of Scope For v1

- Per-user accounts.
- Fine-grained permissions.
- Multi-tenant SaaS behavior.
- External object storage.
- End-to-end or app-level at-rest encryption.
- OCR.
- File content indexing.
- Browser extension.
- Native mobile app.
- CLI client.
- WebSocket live sync unless later justified by UX.
- Permanent/pinned entries.
- Import/export tooling.
