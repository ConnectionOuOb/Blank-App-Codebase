#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="${HOME}/.local/node-v22.14.0/bin:${HOME}/.cargo/bin:${PATH}"

if [[ -f "${ROOT}/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "${ROOT}/.env"
  set +a
fi

: "${APP_API_TOKEN:?set APP_API_TOKEN in .env}"
: "${COMPUTE_TOKEN:?set COMPUTE_TOKEN in .env}"

cleanup() {
  jobs -p | xargs -r kill 2>/dev/null || true
}
trap cleanup EXIT

cd "${ROOT}/compute"
cargo build --locked
COMPUTE_BIN="${CARGO_TARGET_DIR:-${ROOT}/compute/target}/debug/blank-compute"
COMPUTE_BIND="${COMPUTE_BIND:-127.0.0.1:8090}" "${COMPUTE_BIN}" &

cd "${ROOT}/backend"
go run ./cmd/api &

cd "${ROOT}/web"
if [[ ! -d node_modules ]]; then
  npm ci
fi
NEXT_PUBLIC_API_BASE="${NEXT_PUBLIC_API_BASE:-http://127.0.0.1:8080}" npm run dev
