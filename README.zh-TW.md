# Blank App Codebase

網路應用骨架：Go API、Rust CPU 運算、Next.js 前端、three.js 場景。

本倉庫**沒有 LICENSE 檔**。不要假設可以任意重製或散布。

## 架構

- `backend/` Go HTTP API。負責驗證邊界、CORS 允許清單、設定、健康檢查與結構化錯誤。
- `compute/` Rust 場取樣。只在本機 8090 埠提供 HTTP。不需要 GPU。
- `web/` Next.js App Router 介面。three.js 點雲來自 `GET /v1/scene`。

選擇 Next.js 而非純 React SPA，是因為 App Router 提供檔案路由、metadata 與正式建置，不必再另接一套路由。

```text
瀏覽器（Next.js + three.js）
        |  HTTP :3000
        v
Go API :8080  --本機迴路-->  Rust compute :8090
        |
        v
   data/scene.json
```

`GET /v1/scene` 與 `POST /v1/compute` 需要 `Authorization: Bearer $APP_API_TOKEN`。
Go 以 `X-Compute-Token: $COMPUTE_TOKEN` 呼叫 Rust。
API 與運算行程只綁定 loopback。

## 需求

- Go 1.22+
- Rust 1.98.0（見 `compute/rust-toolchain.toml`）
- Node.js 20.9+（CI 使用 22.14.0）

## 本機執行

```bash
cp .env.example .env
# 編輯 .env 內的權杖
set -a && source .env && set +a
./scripts/dev.sh
```

開啟 http://127.0.0.1:3000 。在權杖欄貼上 `APP_API_TOKEN`，再載入或重新計算。

正式介面：

```bash
cd web && npm ci && NEXT_PUBLIC_API_BASE=http://127.0.0.1:8080 npm run build && npm start
```

手動啟動：

```bash
cd compute && cargo build --locked && COMPUTE_TOKEN=... COMPUTE_BIND=127.0.0.1:8090 ./target/debug/blank-compute
cd backend && APP_API_TOKEN=... COMPUTE_TOKEN=... COMPUTE_URL=http://127.0.0.1:8090 go run ./cmd/api
cd web && npm ci && NEXT_PUBLIC_API_BASE=http://127.0.0.1:8080 npm run dev
```

## 驗證

```bash
cd compute && cargo test --locked
cd backend && go test -race ./...
cd web && npm ci && npm run typecheck && npm run build
bash scripts/smoke.sh
```

## API

| 方法 | 路徑 | 驗證 | 結果 |
| --- | --- | --- | --- |
| GET | `/healthz` | 無 | 存活 |
| GET | `/readyz` | 無 | 運算服務可連 |
| GET | `/v1/meta` | 無 | 限制與語系 |
| GET | `/v1/scene` | Bearer `APP_API_TOKEN` | 最近一次場景 |
| POST | `/v1/compute` | Bearer `APP_API_TOKEN` | 新場景 |

錯誤內容：

```json
{"error":{"code":"UNAUTHORIZED","message":"missing or invalid API token","requestId":"..."}}
```

運算輸入：`resolution` 為 4..24，`frequency` 為 0.1..8.0，`phase` 必須是有限數。未知 JSON 欄位會被拒絕。

## 安全

見 [docs/security.zh-TW.md](docs/security.zh-TW.md)。不要把密鑰提交進 git。

## Agents

工作 skill：`.agents/skills/`。提示範本：`docs/agents/prompts.zh-TW.md`。

## 分支

- `main` 正式
- `dev` 預覽

## 文件

- [架構](docs/architecture.zh-TW.md)
- [English README](README.md)
