# Ticket 總表

- **狀態、討論與優先順序**在 [GitHub issues](https://github.com/chiwenchen/payrecon-demo/issues)：issue 開著就是還沒完成，合併開發 PR 時自動關閉。
- **完整規格**在這個資料夾的 `T-xx.md`，由 Ivan 在 PR 上核准。
- 標籤：`feature`（產品功能）、`infra`（測試、CI、監控等基礎工作）、`config`（工具或環境設定）、`mvp`（MVP 必做）。

流程見 [workflow.md](../workflow.md)。依序開發：前一張 merge 之後才開下一張。

## MVP

| 編號 | 標題 | Issue | PR | 依賴 | 風險 |
|---|---|---|---|---|---|
| [T-01](T-01.md) | 專案骨架、CI、`make up` | — | [#9](https://github.com/chiwenchen/payrecon-demo/pull/9) | 無 | C |
| [T-02](T-02.md) | 建立付款與冪等 | — | [#11](https://github.com/chiwenchen/payrecon-demo/pull/11) | T-01 | A |
| [T-03](T-03.md) | 假 PSP 與結算檔（可注入差異） | [#13](https://github.com/chiwenchen/payrecon-demo/issues/13) | [#29](https://github.com/chiwenchen/payrecon-demo/pull/29) | T-02 | A |
| [T-20](T-20.md) | api 向 PSP 請款、解析結算檔 | [#28](https://github.com/chiwenchen/payrecon-demo/issues/28) | — | T-03 | A |
| [T-04](T-04.md) | 對帳引擎：缺結算、重複、金額不符 | [#14](https://github.com/chiwenchen/payrecon-demo/issues/14) | — | T-20 | A |
| [T-05](T-05.md) | Admin panel：付款、對帳、差異 | [#15](https://github.com/chiwenchen/payrecon-demo/issues/15) | — | T-04 | B |
| [T-06](T-06.md) | AI agent 審核差異與 panel 接受 / 退回 | [#16](https://github.com/chiwenchen/payrecon-demo/issues/16) | — | T-05 | A |
| [T-07](T-07.md) | Agent eval | [#17](https://github.com/chiwenchen/payrecon-demo/issues/17) | — | T-06 | B |
| [T-08](T-08.md) | `make demo` | [#18](https://github.com/chiwenchen/payrecon-demo/issues/18) | — | T-06 | C |

「PR」欄在開發 PR 建立後填入。T-01、T-02 在改用 issue 之前就完成，所以沒有 issue。

```mermaid
flowchart LR
    T01[T-01 骨架 / CI / make up] --> T02[T-02 付款與冪等]
    T02 --> T03[T-03 假 PSP 與結算檔]
    T03 --> T20[T-20 api 請款與結算檔解析]
    T20 --> T04[T-04 對帳引擎]
    T04 --> T05[T-05 admin panel]
    T05 --> T06[T-06 AI agent 審核]
    T06 --> T07[T-07 agent eval]
    T06 --> T08[T-08 make demo]

    T20 -.-> T09[T-09 pending 付款查證]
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

| 編號 | 標題 | Issue | PR |
|---|---|---|---|
| [T-19](T-19.md) | Ivan approve 後自動合併（auto-merge） | — | [#6](https://github.com/chiwenchen/payrecon-demo/pull/6)、[#7](https://github.com/chiwenchen/payrecon-demo/pull/7)、[#8](https://github.com/chiwenchen/payrecon-demo/pull/8) |
| — | Claude Code 權限模式改成 auto | [#12](https://github.com/chiwenchen/payrecon-demo/issues/12) | — |

## 後續 ticket（細節之後補）

內容在各自的 issue；開始做之前先寫 `T-xx.md`。

| 編號 | 標題 | Issue |
|---|---|---|
| T-09 | `pending` 付款查證 | [#19](https://github.com/chiwenchen/payrecon-demo/issues/19) |
| T-10 | ~~409/422~~ 已併入 T-02，編號保留不再使用 | — |
| T-11 | 不變量檢查 | [#20](https://github.com/chiwenchen/payrecon-demo/issues/20) |
| T-12 | 更多差異類別 | [#21](https://github.com/chiwenchen/payrecon-demo/issues/21) |
| T-13 | 手續費與多幣別 | [#22](https://github.com/chiwenchen/payrecon-demo/issues/22) |
| T-14 | 帳本與商戶餘額 | [#23](https://github.com/chiwenchen/payrecon-demo/issues/23) |
| T-15 | 登入權限 | [#24](https://github.com/chiwenchen/payrecon-demo/issues/24) |
| T-16 | 監控告警 | [#25](https://github.com/chiwenchen/payrecon-demo/issues/25) |
| T-17 | 多家 AI 比較 | [#26](https://github.com/chiwenchen/payrecon-demo/issues/26) |
| T-18 | prompt 最佳化 | [#27](https://github.com/chiwenchen/payrecon-demo/issues/27) |
