# Ticket 總表

狀態：`草稿`（寫好待 review）→ `已核准`（ticket 文件已 merge）→ `開發中` → `已合併`。流程見 [workflow.md](../workflow.md)。

依序開發：前一張 merge 之後才開下一張。

## MVP

| 編號 | 標題 | 狀態 | PR | 依賴 | 風險 |
|---|---|---|---|---|---|
| [T-01](T-01.md) | 專案骨架、CI、`make up` | 已合併 | [#9](https://github.com/chiwenchen/payrecon-demo/pull/9) | 無 | C |
| [T-02](T-02.md) | 建立付款與冪等（transaction_id） | 開發中 | [#11](https://github.com/chiwenchen/payrecon-demo/pull/11) | T-01 | A |
| [T-03](T-03.md) | 假 PSP 與結算檔（可注入差異） | 草稿 | — | T-02 | A |
| [T-04](T-04.md) | 對帳引擎：缺結算、重複、金額不符 | 草稿 | — | T-03 | A |
| [T-05](T-05.md) | Admin panel：付款、對帳、差異 | 草稿 | — | T-04 | B |
| [T-06](T-06.md) | AI agent 審核差異與 panel 接受 / 退回 | 草稿 | — | T-05 | A |
| [T-07](T-07.md) | Agent eval | 草稿 | — | T-06 | B |
| [T-08](T-08.md) | `make demo` | 草稿 | — | T-06 | C |

「PR」欄在開發 PR 建立後填入。

```mermaid
flowchart LR
    T01[T-01 骨架 / CI / make up] --> T02[T-02 付款與冪等]
    T02 --> T03[T-03 假 PSP 與結算檔]
    T03 --> T04[T-04 對帳引擎]
    T04 --> T05[T-05 admin panel]
    T05 --> T06[T-06 AI agent 審核]
    T06 --> T07[T-07 agent eval]
    T06 --> T08[T-08 make demo]

    T03 -.-> T09[T-09 pending 付款查證]
    T04 -.-> T11[T-11 不變量檢查]
    T04 -.-> T12[T-12 更多差異類別]
    T04 -.-> T13[T-13 手續費與多幣別]
    T13 -.-> T14[T-14 帳本與商戶餘額]
    T05 -.-> T15[T-15 登入權限]
    T06 -.-> T16[T-16 監控告警]
    T07 -.-> T17[T-17 多家 AI 比較]
    T07 -.-> T18[T-18 prompt 最佳化]
```

實線是 MVP，虛線是後續 ticket。

## 流程與 repo 設定

| 編號 | 標題 | 類別 | 狀態 | PR | 依賴 | 風險 |
|---|---|---|---|---|---|---|
| [T-19](T-19.md) | Ivan approve 後自動合併（auto-merge） | ci | 已合併 | [#6](https://github.com/chiwenchen/payrecon-demo/pull/6)、[#7](https://github.com/chiwenchen/payrecon-demo/pull/7)、[#8](https://github.com/chiwenchen/payrecon-demo/pull/8) | 無 | C |

跟 MVP 的開發順序無關，可以在任何一張 MVP ticket 之前或之間做。

## 後續 ticket（細節之後補）

| 編號 | 標題 | 為什麼 |
|---|---|---|
| T-09 | `pending` 付款查證 | 呼叫 PSP 時逾時或當機，付款會停在 `pending`，同一訂單也因此不能再付款；需要定期向 PSP 查證並更新成最終狀態。只處理付款狀態，沒有冪等紀錄要接手（T-02 已改用 `transaction_id`） |
| T-10 | ~~409/422~~ | 已併入 T-02（422 同一 `transaction_id` 不同內容；409 處理中已取消）；編號保留不再使用 |
| T-11 | 不變量檢查 | 除了測試，也要定期對實際資料跑 INV checker，資料一壞就發現 |
| T-12 | 更多差異類別 | 補上 PSP 有內部沒有、狀態不符、跨日結算等實務常見的差異 |
| T-13 | 手續費與多幣別 | 結算淨額要扣手續費，不同幣別不能直接相加或比對 |
| T-14 | 帳本與商戶餘額 | 用複式帳本記錄資金流向，才算得出商戶可提領餘額 |
| T-15 | 登入權限 | panel 目前沒有登入，接受 / 退回需要知道是誰、有沒有權限 |
| T-16 | 監控告警 | 差異數或 AI 失敗率異常時要主動通知，不能等人打開 panel 才發現 |
| T-17 | 多家 AI 比較 | 用同一份 eval 比較 Claude、Gemini、OpenAI 的品質與花費 |
| T-18 | prompt 最佳化 | 根據 eval 結果迭代 prompt，量化每次修改的效果 |
