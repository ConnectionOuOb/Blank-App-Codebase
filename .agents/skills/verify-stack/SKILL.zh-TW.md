---
name: verify-stack-zh-TW
description: 建置並執行 Go、Rust 與 Next.js，再打真實 HTTP 路徑與 WebGL 頁面，以證明 Blank-App-Codebase。
---

# 驗證堆疊

編譯成功不算證明。要跑真實執行檔。

## 檢查

在倉庫根目錄：

```bash
cd compute && cargo test --locked && cargo build --locked --release
cd ../backend && go test -race ./... && go build -o bin/api ./cmd/api
cd ../web && npm ci && npm run typecheck && npm run build
bash scripts/smoke.sh
```

`scripts/smoke.sh` 會在 `127.0.0.1:18090` 啟動運算，在 `127.0.0.1:18080` 啟動 API。必須看到：

- `GET /healthz` 回傳 `{"status":"ok"}`
- `GET /readyz` 回傳 `{"status":"ready"}`
- 無 bearer 權杖的 `POST /v1/compute` 回 401
- 無 bearer 權杖的 `GET /v1/scene` 回 401
- 解析度 99 回 400
- 帶權杖且解析度 8 的運算回傳 `point_count` 512
- 帶權杖的 `GET /v1/scene` 回傳相同點數

## 介面

建置並啟動正式 Next.js 伺服器。開啟 `http://127.0.0.1:3000`。

確認：

- HTTP 200
- JavaScript 主控台零錯誤
- 有效權杖載入場景後，three.js 畫布畫出點雲
- 語言切換可用
- 無有效權杖時重新計算會拒絕
- 環繞按鈕與方向鍵會移動相機

停止你啟動的每一個行程。

## 回報

貼上指令與相關輸出。若某項檢查無法執行，寫 inconclusive 與原因。
