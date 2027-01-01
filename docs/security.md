# Security notes

## Secrets

- Tokens live in environment variables. `.env` is gitignored.
- `.env.example` contains placeholders only.
- The UI keeps the API token in `sessionStorage` for the current tab.

## Authn / authz

- `GET /v1/scene` and `POST /v1/compute` fail closed without a matching bearer token.
- Token compare hashes both sides with SHA-256, then uses a constant-time compare. Length differences do not short-circuit the digest compare.
- Rust compute requires `X-Compute-Token` and uses the same hash-then-compare pattern.
- `/healthz`, `/readyz`, and `/v1/meta` stay public.

## HTTP

- CORS allows only origins listed in `CORS_ORIGINS`. The API does not reflect arbitrary `Origin` values.
- Request bodies are capped at 16 KiB. Compute responses are capped at 8 MiB.
- `HTTP_ADDR` and `COMPUTE_URL` must be loopback. Redirects are not followed.
- Server timeouts and `MaxHeaderBytes` are set.
- JSON errors do not include stack traces.
- Compute resolution is capped at 24, so one request samples at most 13824 points.

## Injection and browser

- The API parses JSON. It does not interpolate input into shell commands.
- Next.js sets `X-Frame-Options`, `nosniff`, and a CSP.
- Production CSP omits `unsafe-eval`. Development keeps `unsafe-eval` because React uses `eval` for debug stacks.

## Supply chain

- `compute/Cargo.lock` and `web/package-lock.json` are committed.
- GitHub Actions are pinned to commit SHAs.
- CI tokens are read-only (`contents: read`).
- Jobs set `timeout-minutes`. Concurrency cancels in-progress runs.

## Old skeleton issues that this rewrite removes

- Invalid Go import paths and missing `go.mod`
- CORS that echoed any Origin
- Download helper with no URL allowlist
- Ignored database open errors
- Empty translation files and placeholder icon colors
