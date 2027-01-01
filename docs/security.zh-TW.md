# 安全說明

## 密鑰

- 權杖放在環境變數。`.env` 已被 gitignore。
- `.env.example` 只有佔位字。
- 介面把 API 權杖放在目前分頁的 `sessionStorage`。

## 驗證與授權

- `GET /v1/scene` 與 `POST /v1/compute` 在 bearer 權杖不符時直接拒絕。
- 權杖比對先做 SHA-256，再做常數時間比較。長度不同也不會提早結束摘要比對。
- Rust 運算需要 `X-Compute-Token`，並使用相同的先雜湊再比較。
- `/healthz`、`/readyz`、`/v1/meta` 維持公開。

## HTTP

- CORS 只允許 `CORS_ORIGINS` 列出的來源。API 不會反射任意 `Origin`。
- 請求本文上限 16 KiB。運算回應上限 8 MiB。
- `HTTP_ADDR` 與 `COMPUTE_URL` 必須是 loopback。不跟隨重新導向。
- 伺服器設有逾時與 `MaxHeaderBytes`。
- JSON 錯誤不含堆疊。
- 運算解析度上限為 24，單次最多取樣 13824 點。

## 注入與瀏覽器

- API 解析 JSON，不會把輸入拼進 shell。
- Next.js 設定 `X-Frame-Options`、`nosniff` 與 CSP。
- 正式環境 CSP 不含 `unsafe-eval`。開發環境保留 `unsafe-eval`，因為 React 用 `eval` 重建除錯堆疊。

## 供應鏈

- 提交 `compute/Cargo.lock` 與 `web/package-lock.json`。
- GitHub Actions 釘選 commit SHA。
- CI 權杖唯讀（`contents: read`）。
- 每個 job 設定 `timeout-minutes`。concurrency 會取消進行中的執行。

## 這次重寫拿掉的舊骨架問題

- 無效的 Go import 路徑，且沒有 `go.mod`
- CORS 回映任意 Origin
- 下載輔助函式沒有 URL 允許清單
- 忽略資料庫開啟錯誤
- 空白翻譯檔與佔位圖示色碼
