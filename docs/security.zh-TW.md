# 安全說明

## 密鑰

- 權杖放在環境變數。`.env` 已被 gitignore。
- `.env.example` 只有佔位字。
- 介面把 API 權杖放在目前分頁的 `sessionStorage`。

## 驗證與授權

- `POST /v1/compute` 在 bearer 權杖不符時直接拒絕。
- 權杖比對先做 SHA-256，再做常數時間比較。
- Rust 運算需要 `X-Compute-Token`。運算埠只綁 loopback。
- 此骨架的讀取路由是公開的。若場景含私有資料，上線前要補驗證。

## HTTP

- CORS 只允許 `CORS_ORIGINS` 列出的來源。API 不會反射任意 `Origin`。
- 請求本文上限 16 KiB。
- 運算 URL 必須是 loopback HTTP。不跟隨重新導向。
- 伺服器設有逾時與 `MaxHeaderBytes`。
- JSON 錯誤不含堆疊。

## 注入與瀏覽器

- API 解析 JSON，不會把輸入拼進 shell。
- Next.js 設定 `X-Frame-Options`、`nosniff` 與 CSP。開發與目前執行期仍需要 `unsafe-eval`。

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
