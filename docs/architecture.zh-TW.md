# 架構

## 為何這樣切

舊骨架把 Flutter 客戶端和無法編譯的 Go 行程放在一起。這次重寫保留網路服務，客戶端改為瀏覽器介面。

| 層 | 選擇 | 原因 |
| --- | --- | --- |
| 網路 | Go `net/http` | 逾時、標準庫伺服器、表面積小 |
| 運算 | Rust 函式庫 + 本機 HTTP | 有界限的數值工作，獨立行程 |
| 介面 | Next.js App Router | 路由、metadata、正式建置 |
| 3D | three.js | 符合指定的渲染器 |

單頁其實也能用純 React SPA。預設選 Next.js，是因為這是會增加路由的 Web 骨架。

## 請求路徑

1. 介面帶 bearer 權杖讀取 `GET /v1/scene`。
2. 重新計算送出同一權杖的 `POST /v1/compute`。
3. Go 檢查 JSON 大小、未知欄位、數值範圍與權杖，再呼叫 Rust。
4. Rust 檢查解析度、頻率、相位，取樣三維純量場並回傳點。
5. Go 寫入 `data/scene.json` 並回傳場景。
6. three.js 繪製點。顏色對應數值。統計數字留在 HTML，方便不讀 canvas 的人。

## 從舊樹保留的概念

- 埠與資料目錄設定
- API 的 CORS
- `en` 與 `zh-TW` 語系
- 用來保存輸出的資料目錄

拿掉：Flutter 殼、Ledis 草稿、未限制的檔案下載、過寬的目錄權限。

## 失敗

- 缺少 `APP_API_TOKEN` 或 `COMPUTE_TOKEN` 時行程拒絕啟動。
- 運算服務中斷：`/readyz` 回 503。種子場景會略過並寫日誌。
- 運算輸入不合法：400 與 `INVALID_COMPUTE_INPUT`。
- 讀取場景缺少權杖：401。有效權杖載入前，畫布保持空白。
