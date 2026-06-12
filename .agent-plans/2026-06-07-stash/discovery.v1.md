# Stash Discovery Wave 1

Created: 2026-06-07

## Context

Stash is a self-hosted Go/Echo + SvelteKit CSR application for temporarily storing and retrieving content across devices. The user requested an interactive blueprint workflow before implementation, with FDM used during spec and planning, unit tests for business logic, integration/e2e coverage, and TDD.

## Discovery Questions

1. Access model: should the initial release require authentication by default, or should anonymous LAN access be the default?
   Recommended default: optional single-user passphrase/API-token auth, disabled only by explicit config.

2. Threat model: is Stash expected to be safe behind a reverse proxy on the public internet, or only on trusted LAN/VPN/private tailscale-style networks?
   Recommended default: design for trusted LAN/private network first, document reverse-proxy hardening, avoid public-internet claims for v1.

3. Device workflow: when opening the app, should the primary screen be a paste-first composer with recent entries below, or a history/list view with a separate create action?
   Recommended default: paste-first composer always visible, newest active entry immediately copyable.

4. Entry identity: should entries have unguessable public share URLs, or should every entry require normal app access/auth?
   Recommended default: app access/auth for the main UI; optional unguessable share links per entry for QR codes and quick handoff.

5. QR payloads: should QR codes encode the content directly, a URL to the entry, or choose automatically by size/type?
   Recommended default: URL by default; direct payload only for short text/URLs as an optional action because QR capacity and privacy degrade quickly.

6. Retention model: should expiration be per-entry with presets, globally fixed, or both?
   Recommended default: global default with per-entry presets: 10 minutes, 1 hour, 24 hours, 7 days. Default 24 hours. Max 30 days for v1.

7. Permanent entries: should v1 support permanent/pinned entries, or keep the product strictly temporary?
   Recommended default: no permanent entries in v1; allow a long retention preset instead. Permanent entries move the product toward bookmarks/files, not transient handoff.

8. File scope: what is the intended maximum upload size for v1?
   Recommended default: 25 MB per entry by default, configurable up to an admin-defined maximum. This keeps the app small and avoids becoming file sync.

9. File storage: should uploaded files be encrypted at rest by the application, or is filesystem-level protection acceptable?
   Recommended default: filesystem-level protection for v1; app-level encryption can be a later extension because key management affects recovery, backups, and previews.

10. Image behavior: should v1 generate thumbnails server-side, browser-side, or only show original images constrained in the UI?
    Recommended default: server-side thumbnails for images after upload, using Go imaging libraries, because mobile lists need fast previews and bounded payloads.

11. Clipboard behavior: should the app attempt automatic clipboard read/write, or rely on explicit paste/copy actions?
    Recommended default: explicit paste/copy actions. Browser clipboard permissions are inconsistent, especially mobile Safari.

12. Search depth: should search inspect file contents/OCR/images, or only metadata plus text/URL bodies?
    Recommended default: SQLite FTS over text/URL bodies and metadata only. No OCR or file content indexing in v1.

13. API clients: do you want a CLI/browser extension/mobile shortcut as a near-term requirement, or should the v1 API merely leave room for them?
    Recommended default: REST API designed for later CLI/shortcuts, but do not build those clients in v1.

14. Deployment target: should the single container serve the frontend static assets from the Go server, or run separate frontend/backend services in Compose?
    Recommended default: single container serving SvelteKit static output from Echo, with Compose only for volume/env wiring.

15. Backups and restore: should v1 include explicit export/import, or treat the SQLite database and storage directory as the backup unit?
    Recommended default: document volume backup only for v1; export/import can come later.

16. Multi-user behavior: should Stash ever distinguish users, or is the product intentionally single-user/small-group shared?
    Recommended default: single workspace, optional shared auth, no per-user ownership or permissions in v1.

17. Audit/history: when entries expire, should metadata remain in history, or should expiration delete content and metadata completely?
    Recommended default: delete content and metadata completely. History means active plus manually retained operational logs only, not expired content records.

18. Operational visibility: what minimum admin surface do you want: health endpoint only, UI storage/cleanup stats, or logs only?
    Recommended default: health endpoint plus small settings/status panel showing storage used, active entries, max upload size, and cleanup status.

## Initial Architectural Leanings To Validate

- Treat `Entry` decisions as pure domain logic: type classification, retention validation, expiry calculation, share-token policy, and file acceptance should be modeled and unit-tested without Echo, SQLite, filesystem, clock, or network dependencies.
- Keep transport and persistence thin: Echo handlers parse requests and call application services; repositories store already-decided domain state.
- Keep v1 intentionally single-tenant. Authentication, if enabled, gates the whole app/API rather than individual entries.
- Avoid background workers beyond cleanup and thumbnail generation unless the spec proves they are necessary.
- Treat public internet exposure as an advanced deployment mode, not the default product contract.
