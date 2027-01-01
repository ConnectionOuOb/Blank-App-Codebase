---
name: verify-stack
description: Prove Blank-App-Codebase by building and running Go, Rust, and the Next.js app, then hitting the live HTTP path and the WebGL page.
---

# Verify stack

Compile success is not proof. Run the real binaries.

## Checks

From the repo root:

```bash
cd compute && cargo test --locked && cargo build --locked --release
cd ../backend && go test -race ./... && go build -o bin/api ./cmd/api
cd ../web && npm ci && npm run typecheck && npm run build
bash scripts/smoke.sh
```

`scripts/smoke.sh` starts compute on `127.0.0.1:18090` and the API on `127.0.0.1:18080`. It must show:

- `GET /healthz` returns `{"status":"ok"}`
- `GET /readyz` returns `{"status":"ready"}`
- `POST /v1/compute` without a bearer token returns 401
- `GET /v1/scene` without a bearer token returns 401
- resolution 99 returns 400
- authorized compute with resolution 8 returns `point_count` 512
- authorized `GET /v1/scene` returns the same count

## UI

Build and start the production Next.js server. Open `http://127.0.0.1:3000`.

Confirm:

- HTTP 200
- zero JavaScript console errors
- the three.js canvas draws a point cloud after a valid token loads the scene
- language switch works
- recompute fails closed without a valid token
- orbit buttons and arrow keys move the camera

Stop every process you started.

## Report

Paste the commands and the relevant output. If a check could not run, say inconclusive and why.
