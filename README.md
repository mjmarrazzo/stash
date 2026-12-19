# Stash

Stash is a self-hosted temporary clipboard and small-file handoff app for trusted LAN, VPN, and homelab environments.

The common workflow is:

1. Open Stash on one device.
2. Paste text, a URL, an image, or a small file.
3. Save it.
4. Open Stash on another reachable device.
5. Copy, open, preview, download, or QR-share the entry.

## Features

- Text and URL entries.
- Image and small-file uploads.
- Paste-first responsive SvelteKit UI.
- Live updates across devices using server-sent events (SSE).
- Explicit copy buttons for text/URL handoff.
- QR share links.
- Search, filter, sort, delete, and clear active entries.
- SQLite persistence with local filesystem blob storage.
- Background cleanup for expired entries.
- Optional shared-passphrase auth.
- Single-container Docker deployment.

## Live updates

Stash opens `GET /api/events` using the same authentication as the entries API.
The stream sends `ready` on connection, `changed` after edits or expiry, and `ping` every 15 seconds.
Each message contains only the signal name. Clients fetch entries and status on connection and after changes.
Search, filters, sorting, and drafts stay local to each device.

The header shows **Live** while the stream works.
If streaming fails, visible tabs poll every 30 seconds and retry the connection automatically.
For reverse proxies, disable response buffering on `/api/events` and allow idle times longer than 15 seconds.

One Go process broadcasts changes in memory. Run a single Stash instance per database.

## Local Development

Backend tests:

```sh
GOROOT=/opt/homebrew/Cellar/go/1.25.6/libexec GOCACHE=/private/tmp/stash-go-cache /opt/homebrew/bin/go test ./...
```

Frontend tests and build:

```sh
pnpm --dir frontend test -- --run
pnpm --dir frontend build
```

Run locally after building the frontend:

```sh
pnpm --dir frontend build
STASH_AUTH_REQUIRED=false \
STASH_ADDR=127.0.0.1:8080 \
STASH_DATA_DIR=/tmp/stash-data \
go run ./backend/cmd/stash
```

Then open `http://127.0.0.1:8080`.

## Docker

Build:

```sh
docker build -t stash:dev .
```

Run with Compose:

```sh
docker compose up --build
```

The Compose file mounts a persistent `stash-data` volume at `/data`.

## Configuration

| Variable | Default | Notes |
| --- | --- | --- |
| `STASH_ADDR` | `:8080` | Listen address |
| `STASH_DATA_DIR` | `/data` | SQLite and blob root |
| `STASH_PUBLIC_URL` | empty | Absolute URL base for QR/share links |
| `STASH_AUTH_REQUIRED` | `true` | Set `false` for explicit anonymous LAN mode |
| `STASH_AUTH_SECRET` | empty | Required when auth is enabled |
| `STASH_API_TOKEN` | empty | Optional bearer token |
| `STASH_SHARE_LINKS_ENABLED` | `true` | Enables `/s/{token}` share links |
| `STASH_DEFAULT_RETENTION` | `24h` | Default entry lifetime |
| `STASH_MAX_RETENTION` | `720h` | 30 days |
| `STASH_CLEANUP_INTERVAL` | `5m` | Background cleanup interval |
| `STASH_MAX_UPLOAD_BYTES` | `26214400` | 25 MB |
| `STASH_THUMBNAIL_MAX_DIMENSION` | `512` | Longest thumbnail edge |

## Security Notes

Stash v1 is designed for trusted private networks. If exposing it through a reverse proxy, use HTTPS, set a strong `STASH_AUTH_SECRET`, set `STASH_PUBLIC_URL`, and avoid anonymous mode.

Expired entries are removed from active reads immediately and deleted by the cleanup job. Share links are bearer links and expire with their entries.
