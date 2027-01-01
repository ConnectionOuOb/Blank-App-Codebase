#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
export PATH="${HOME}/.local/node-v22.14.0/bin:${HOME}/.cargo/bin:${PATH}"

COMPUTE_TOKEN_VALUE="${COMPUTE_TOKEN:-smoke-compute-token-value}"
API_TOKEN_VALUE="${APP_API_TOKEN:-smoke-api-token-value}"
DATA_DIR="$(mktemp -d)"
COMPUTE_PID=""
API_PID=""

cleanup() {
  if [[ -n "${API_PID}" ]]; then kill "${API_PID}" 2>/dev/null || true; fi
  if [[ -n "${COMPUTE_PID}" ]]; then kill "${COMPUTE_PID}" 2>/dev/null || true; fi
  rm -rf "${DATA_DIR}"
}
trap cleanup EXIT

cd "${ROOT}/compute"
cargo build --locked --release >/tmp/blank-compute-build.log
COMPUTE_BIN="${CARGO_TARGET_DIR:-${ROOT}/compute/target}/release/blank-compute"
COMPUTE_TOKEN="${COMPUTE_TOKEN_VALUE}" COMPUTE_BIND="127.0.0.1:18090" \
  "${COMPUTE_BIN}" >/tmp/blank-compute.log 2>&1 &
COMPUTE_PID=$!

for _ in $(seq 1 50); do
  if curl -fsS "http://127.0.0.1:18090/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 0.1
done
curl -fsS "http://127.0.0.1:18090/healthz" >/dev/null

cd "${ROOT}/backend"
go build -o /tmp/blank-api ./cmd/api
HTTP_ADDR="127.0.0.1:18080" \
APP_API_TOKEN="${API_TOKEN_VALUE}" \
COMPUTE_URL="http://127.0.0.1:18090" \
COMPUTE_TOKEN="${COMPUTE_TOKEN_VALUE}" \
DATA_DIR="${DATA_DIR}" \
CORS_ORIGINS="http://127.0.0.1:3000" \
  /tmp/blank-api >/tmp/blank-api.log 2>&1 &
API_PID=$!

for _ in $(seq 1 50); do
  if curl -fsS "http://127.0.0.1:18080/healthz" >/dev/null 2>&1; then
    break
  fi
  sleep 0.1
done

curl -fsS "http://127.0.0.1:18080/healthz" | grep -q '"status":"ok"'
curl -fsS "http://127.0.0.1:18080/readyz" | grep -q '"status":"ready"'

UNAUTH_CODE="$(curl -sS -o /tmp/blank-unauth.json -w '%{http_code}' \
  -X POST "http://127.0.0.1:18080/v1/compute" \
  -H 'Content-Type: application/json' \
  -d '{"resolution":8,"frequency":1.2,"phase":0.1}')"
if [[ "${UNAUTH_CODE}" != "401" ]]; then
  echo "expected 401 without token, got ${UNAUTH_CODE}"
  cat /tmp/blank-unauth.json
  exit 1
fi

SCENE_UNAUTH="$(curl -sS -o /tmp/blank-scene-unauth.json -w '%{http_code}' \
  "http://127.0.0.1:18080/v1/scene")"
if [[ "${SCENE_UNAUTH}" != "401" ]]; then
  echo "expected scene 401 without token, got ${SCENE_UNAUTH}"
  cat /tmp/blank-scene-unauth.json
  exit 1
fi

BAD_INPUT="$(curl -sS -o /tmp/blank-bad.json -w '%{http_code}' \
  -X POST "http://127.0.0.1:18080/v1/compute" \
  -H "Authorization: Bearer ${API_TOKEN_VALUE}" \
  -H 'Content-Type: application/json' \
  -d '{"resolution":99,"frequency":1.2,"phase":0.1}')"
if [[ "${BAD_INPUT}" != "400" ]]; then
  echo "expected 400 for resolution 99, got ${BAD_INPUT}"
  cat /tmp/blank-bad.json
  exit 1
fi

curl -fsS -X POST "http://127.0.0.1:18080/v1/compute" \
  -H "Authorization: Bearer ${API_TOKEN_VALUE}" \
  -H 'Content-Type: application/json' \
  -d '{"resolution":8,"frequency":1.2,"phase":0.1}' >/tmp/blank-compute-resp.json

python3 - <<'PY'
import json
scene=json.load(open("/tmp/blank-compute-resp.json"))
assert scene["point_count"]==512, scene["point_count"]
assert len(scene["points"])==512
assert scene["value_min"]<=scene["value_max"]
print("compute points", scene["point_count"], "range", scene["value_min"], scene["value_max"])
PY

SCENE_COUNT="$(curl -fsS -H "Authorization: Bearer ${API_TOKEN_VALUE}" \
  "http://127.0.0.1:18080/v1/scene" | python3 -c 'import json,sys; print(json.load(sys.stdin)["point_count"])')"
if [[ "${SCENE_COUNT}" != "512" ]]; then
  echo "scene point_count ${SCENE_COUNT}"
  exit 1
fi

echo "smoke ok"
