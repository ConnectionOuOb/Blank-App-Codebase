# Security notes

## Secrets

- Tokens live in environment variables. `.env` is gitignored.
- `.env.example` contains placeholders only.
- The UI keeps the API token in `sessionStorage` for the current tab.

## Authn / authz

- `POST /v1/compute` fails closed without a matching bearer token.
- Token compare hashes both sides with SHA-256, then uses a constant-time compare.
- Rust compute requires `X-Compute-Token`. The compute port is loopback only.
- Read routes are public in this skeleton. Add auth before exposing private scenes.

## HTTP

- CORS allows only origins listed in `CORS_ORIGINS`. The API does not reflect arbitrary `Origin` values.
- Request bodies are capped at 16 KiB.
- Compute URL must be loopback HTTP. Redirects are not followed.
- Server timeouts and `MaxHeaderBytes` are set.
- JSON errors do not include stack traces.

## Injection and browser

- The API parses JSON. It does not interpolate input into shell commands.
- Next.js sets `X-Frame-Options`, `nosniff`, and a CSP. `unsafe-eval` remains because the Next.js dev/runtime currently needs it.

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
