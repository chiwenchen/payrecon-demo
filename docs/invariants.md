# 不變量（INV）草案

> **草案，待 Ivan 定案**。依 workflow，不變量由 Ivan 定義；以下是 agent 依舊 payrecon 的設計整理的起點。舊 repo 沒有現成的 INV 編號或 `internal/invariants`，所以全部重新編號。

INV checker 放在 `internal/invariants`，每個整合情境跑完後對資料庫逐條檢查，任何一條不成立就讓測試失敗。實作 PR 不能修改這個目錄（見 [workflow.md](workflow.md)）。

| 編號 | 不變量 | 來源（舊 payrecon） | 首次出現 |
|---|---|---|---|
| INV-1 | 金額一律存 int64 最小單位加幣別；金額大於 0；幣別在支援清單內；不同幣別不能相加；任何路徑不用浮點數 | PR-1 Money | T-02 |
| INV-2 | 同一個 `(merchant_id, idempotency_key)` 最多對應一筆付款 | PR-3 冪等鍵 | T-02 |
| INV-3 | 付款狀態只能 `pending → succeeded` 或 `pending → failed`；`succeeded`、`failed` 是終止狀態 | PR-2 狀態機（MVP 簡化） | T-02 / T-03 |
| INV-4 | `succeeded` 的付款一定有 `psp_reference`，且 `psp_reference` 全表唯一 | PR-5 假 PSP | T-03 |
| INV-5 | 對帳與 agent 不修改 `payments`：執行前後的付款資料完全相同 | PR-13「產生建議動作，不自動修改」 | T-04 |
| INV-6 | 每筆差異恰好屬於一個類別；同一次對帳內 `(type, psp_reference)` 不重複；相同輸入重跑得到相同結果 | PR-13 差異分類 | T-04 |
| INV-7 | 測試環境中，對帳找到的差異集合等於假 PSP 的標準答案（不多不少） | PR-13 驗證項 | T-04 |
| INV-8 | 每一筆建議都對應一筆 `status=ok` 的 `ai_calls` 紀錄；每次 provider 呼叫都有紀錄 | 新增 | T-06 |
| INV-9 | 差異狀態是 `resolved` 時一定有一筆人工決定紀錄；agent 流程不改差異狀態、類別與金額 | 新增 | T-06 |

## 沒有搬過來的舊設計

| 舊設計 | 為什麼 MVP 不搬 | 之後放在 |
|---|---|---|
| `authorize / capture / refund` 與 `*_unknown` 完整狀態機 | MVP 只有一步請款 | 後續 ticket |
| Recovery point、lease、worker 接手 | MVP 沒有多步驟流程 | 當機重啟接手 |
| 409（處理中）與 422（同 key 不同內容）的完整語意 | MVP 用等待加回放，衝突先回 400 | 409/422 |
| Webhook、outbox、TCC、saga、路由 | 跟對帳 MVP 無關 | 不排入 |
| 結算報表、手續費、時區截帳 | MVP 只比對金額 | 手續費與多幣別 |
