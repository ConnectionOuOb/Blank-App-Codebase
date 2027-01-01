# Blank App Codebase

Networked app skeleton: Go API, Rust CPU compute, Next.js frontend, three.js scene.

This repository has **no LICENSE file**. Do not assume reuse rights.

## Architecture

- `backend/` Go HTTP API. Auth boundary, CORS allowlist, config, health, structured errors.
- `compute/` Rust field sampler. Loopback HTTP on port 8090. No GPU.
- `web/` Next.js App Router UI. three.js point cloud from `GET /v1/scene`.

Next.js is used instead of a plain React SPA because the App Router gives file routing, metadata, and production builds without adding a separate router.

```text
Browser (Next.js + three.js)
        |  HTTP :3000
        v
Go API :8080  --loopback-->  Rust compute :8090
        |
        v
   data/scene.json
```

`GET /v1/scene` and `POST /v1/compute` require `Authorization: Bearer $APP_API_TOKEN`.
The Go process calls Rust with `X-Compute-Token: $COMPUTE_TOKEN`.
The API and compute processes bind only to loopback.

## Requirements

- Go 1.22+
- Rust 1.98.0 (`compute/rust-toolchain.toml`)
- Node.js 20.9+ (22.14.0 used in CI)

## Local run

```bash
cp .env.example .env
# edit tokens in .env
set -a && source .env && set +a
./scripts/dev.sh
```

Open http://127.0.0.1:3000. Paste `APP_API_TOKEN` into the token field, then load or recompute.

Production UI:

```bash
cd web && npm ci && NEXT_PUBLIC_API_BASE=http://127.0.0.1:8080 npm run build && npm start
```

Manual start:

```bash
cd compute && cargo build --locked && COMPUTE_TOKEN=... COMPUTE_BIND=127.0.0.1:8090 ./target/debug/blank-compute
cd backend && APP_API_TOKEN=... COMPUTE_TOKEN=... COMPUTE_URL=http://127.0.0.1:8090 go run ./cmd/api
cd web && npm ci && NEXT_PUBLIC_API_BASE=http://127.0.0.1:8080 npm run dev
```

## Verify

```bash
cd compute && cargo test --locked
cd backend && go test -race ./...
cd web && npm ci && npm run typecheck && npm run build
bash scripts/smoke.sh
```

## API

| Method | Path | Auth | Result |
| --- | --- | --- | --- |
| GET | `/healthz` | none | liveness |
| GET | `/readyz` | none | compute reachable |
| GET | `/v1/meta` | none | limits and locales |
| GET | `/v1/scene` | Bearer `APP_API_TOKEN` | last scene |
| POST | `/v1/compute` | Bearer `APP_API_TOKEN` | new scene |

Error body:

```json
{"error":{"code":"UNAUTHORIZED","message":"missing or invalid API token","requestId":"..."}}
```

Compute input: `resolution` 4..24, `frequency` 0.1..8.0, finite `phase`. Unknown JSON fields are rejected.

## Security

See [docs/security.md](docs/security.md). No secrets belong in git.

## Agents

Working skills: `.agents/skills/`. Prompt templates: `docs/agents/prompts.md`.

## Branches

- `main` production
- `dev` preview

## Docs

- [Architecture](docs/architecture.md)
- [繁體中文 README](README.zh-TW.md)
