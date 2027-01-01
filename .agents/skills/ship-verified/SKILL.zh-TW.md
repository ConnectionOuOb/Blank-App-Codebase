---
name: ship-verified-zh-TW
description: 只有在獨立檢查對上目前 head 之後才落地 Blank-App-Codebase，且 dev 與 main 各推一次。
---

# 驗證後出貨

CI 全綠是輸入，不是判定。

## 落地前

1. 在候選 head 上執行 `.agents/skills/verify-stack/SKILL.md`。
2. 由未撰寫該變更的檢查，確認使用者看得到的路徑。
3. 確認判定仍指向目前 commit。有新推送就要重新判定。

## 分支路徑

1. 在 patch 分支提交。
2. 把 patch 分支合併進 `dev`。
3. 刪除 patch 分支。
4. 把 `dev` 合併進 `main`。
5. `dev` 推一次，`main` 推一次。
6. 等待兩個分支的 CI。回報執行網址與結論。

不要 force-push `main`。不要跳過 hook。不要改 git config。
