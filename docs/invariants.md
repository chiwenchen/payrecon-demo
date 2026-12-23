# 不變量（INV）

> **已由 Ivan 定案。** 內容由 agent 依舊 payrecon 的設計整理；舊 repo 沒有現成的 INV 編號或 `internal/invariants`，所以全部重新編號。之後新增或修改不變量，一律由 Ivan 決定。

不變量是「不管執行了什麼，資料都必須成立」的規則。情境測試檢查一個動作的結果對不對，不變量抓的是沒有特別檢查到的副作用。

## 怎麼保證

- **資料庫擋得住的，用資料庫約束**：違反的資料寫不進去，再用一般測試確認約束有效，不另外寫檢查程式。
- **資料庫擋不住的，才寫 INV checker**：放在 `internal/invariants`，每個整合情境跑完後逐條檢查，任何一條不成立就讓測試失敗。實作 PR 不能修改已鎖定的檢查（見 [workflow.md](workflow.md)）。

| 編號 | 不變量 | 怎麼保證 | 來源（舊 payrecon） | 首次出現 |
|---|---|---|---|---|
| INV-1 | 金額一律存 int64 最小單位加幣別；金額大於 0；幣別在支援清單內；不同幣別不能相加；任何路徑不用浮點數 | 資料庫約束 + 單元測試 | PR-1 Money | T-02 |
| INV-2 | 同一個 `(merchant_id, merchant_order_id)` 最多對應一筆付款，包含失敗的付款 | 資料庫約束 | PR-3 冪等鍵 | T-02 |
| INV-3 | 付款狀態只能 `pending → succeeded` 或 `pending → failed`；`succeeded`、`failed` 是終止狀態 | 資料庫約束（狀態值）+ 單元測試（轉換） | PR-2 狀態機（MVP 簡化） | T-02 / T-20 |
| INV-4 | `succeeded` 的付款一定有 `psp_reference`，且 `psp_reference` 全表唯一 | 資料庫約束 | PR-5 假 PSP | T-20 |
| INV-5 | 對帳與 agent 不修改 `payments`：執行前後的付款資料完全相同 | INV checker | PR-13「產生建議動作，不自動修改」 | T-04 |
| INV-6 | 每筆差異恰好屬於一個類別；同一次對帳內 `(type, psp_reference)` 不重複；相同輸入重跑得到相同結果 | 資料庫約束 + 單元測試（重跑） | PR-13 差異分類 | T-04 |
| INV-7 | 測試環境中，對帳找到的差異集合等於假 PSP 的標準答案（不多不少） | INV checker | PR-13 驗證項 | T-04 |
| INV-8 | 每一筆建議都對應一筆 `status=ok` 的 `ai_calls` 紀錄；每次 provider 呼叫都有紀錄 | INV checker | 新增 | T-06 |
| INV-9 | 差異狀態是 `resolved` 時一定有一筆人工決定紀錄；agent 流程不改差異狀態、類別與金額 | INV checker | 新增 | T-06 |
| INV-10 | 已併入 INV-2，編號保留不再使用 | — | — | — |

## 沒有搬過來的舊設計

| 舊設計 | 為什麼 MVP 不搬 | 之後放在 |
|---|---|---|
| `authorize / capture / refund` 與 `*_unknown` 完整狀態機 | MVP 只有一步請款 | 後續 ticket |
| Recovery point、lease、worker 接手 | MVP 沒有多步驟流程 | T-09 |
| Webhook、outbox、TCC、saga、路由 | 跟對帳 MVP 無關 | 不排入 |
| 結算報表、手續費、時區截帳 | MVP 只比對金額 | 手續費與多幣別 |
