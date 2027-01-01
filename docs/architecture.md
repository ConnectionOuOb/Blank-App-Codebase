# Architecture

## Why this split

The previous skeleton mixed a Flutter client with a Go process that did not compile. The rewrite keeps a network service and replaces the client with a browser UI.

| Layer | Choice | Reason |
| --- | --- | --- |
| Network | Go `net/http` | Timeouts, stdlib server, small surface |
| Compute | Rust library + loopback HTTP | Bounds-checked numeric work, separate process |
| UI | Next.js App Router | Routing, metadata, production build |
| 3D | three.js | Matches the requested renderer |

A plain React SPA would work for one screen. Next.js is the default because this repo is a web skeleton that will grow routes.

## Request path

1. The UI loads `GET /v1/scene` with a bearer token.
2. Recompute sends `POST /v1/compute` with the same token.
3. Go validates JSON size, unknown fields, numeric bounds, and token, then calls Rust.
4. Rust validates resolution, frequency, and phase, samples a 3D scalar field, returns points.
5. Go stores `data/scene.json` and returns the scene.
6. three.js draws the points. Color maps value. Stats stay in HTML for non-canvas readers.

## Domain kept from the old tree

- Config for port and data directory
- CORS on the API
- `en` and `zh-TW` locales
- A data directory for persisted output

Dropped: Flutter shells, Ledis stub, unrestricted file download, world-writable folders.

## Failure

- Missing `APP_API_TOKEN` or `COMPUTE_TOKEN` stops process start.
- Compute down: `/readyz` is 503. Seed scene is skipped and logged.
- Invalid compute input: 400 with `INVALID_COMPUTE_INPUT`.
- Missing scene token: 401. The canvas stays empty until a valid token loads the scene.
