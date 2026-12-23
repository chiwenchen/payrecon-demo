# payrecon-demo

含 AI agent 的支付對帳系統 demo。系統建立付款、向（假的）金流商 PSP 請款、每天拿 PSP 的結算檔跟內部紀錄對帳，找出差異；AI agent 讀每筆差異提出可能原因與建議處理，最後由人在 admin panel 決定接受或退回。

> 狀態：專案骨架（T-01），還沒有付款與對帳功能。開發順序與進度見 [docs/tickets/README.md](docs/tickets/README.md)。

## 快速開始

需要 Docker、Go 與 make。

```bash
make up                               # 啟動 Postgres 與 api，/healthz 回 200 後結束
curl -i http://localhost:8080/healthz
make down                             # 停止，保留資料
```

| 指令 | 用途 |
|---|---|
| `make check` | gofmt 檢查、`go vet`、單元測試 |
| `make integration` | 整合測試；沒有設定 `TEST_DATABASE_URL` 時會自動啟動 compose 的 Postgres |
| `make migrate-up` / `make migrate-down` | 套用全部 migration / 退回一個（api 啟動時也會自動套用） |
| `make reset` | 停止並**刪除本機資料庫的所有資料** |

預設值可以直接用；要改 port 或帳密，把 `.env.example` 複製成 `.env` 再修改；api 的 port 用 `API_PORT` 設定（預設 8080）。帳密會直接放進連線 URL，請只用英文字母和數字。

## 目標

1. **本機一個指令跑起來**：`make up` 啟動 Postgres、API、假 PSP 與 admin panel；`make demo` 從零產生資料並走完整個流程。
2. **admin panel 看得到**：
   - 付款列表與明細
   - 對帳執行紀錄與差異（缺結算、重複、金額不符）
   - agent 的審核建議，以及人工接受 / 退回的紀錄
   - 每次 AI 呼叫的輸入、輸出、token 與花費
3. **對帳正確可驗證**：假 PSP 可注入差異並提供標準答案，對帳結果要跟標準答案完全一致。
4. **agent 只建議、不改資料**：agent 的輸出只會變成「建議」，付款與差異的狀態只有人能改。
5. **agent 品質可量化**：用 eval 逐條評分，改 prompt 或換模型前後可以比較。

## MVP 不做

登入權限、手續費與多幣別換算、帳本與商戶餘額、webhook、退款與提領、多家 PSP、當機接手、監控告警。這些列在 [後續 ticket](docs/tickets/README.md#後續-ticket細節之後補)。

## 技術選擇

| 項目 | 選擇 | 理由 |
|---|---|---|
| 語言 | Go | 延續 payrecon 的練習；並發與型別適合金流 |
| 資料庫 | Postgres | 交易、唯一約束、`FOR UPDATE` 是冪等與對帳的基礎 |
| Admin panel | Go `html/template` + htmx | 不需要前端建置流程；htmx 檔案放在 repo 裡，不從 CDN 載入 |
| AI | Claude API（官方 Go SDK），透過 provider 介面 | 之後可換 Gemini / OpenAI，測試用 fake provider |
| 本機環境 | Docker Compose + Makefile | `make up` 一個指令 |

## 架構

```mermaid
flowchart LR
    client[客戶端 / demo 腳本] -->|POST /payments<br/>Idempotency-Key| api
    subgraph app[api（單一 Go 程式）]
        api[付款 API]
        recon[對帳引擎]
        agent[AI agent]
        panel[admin panel<br/>html/template + htmx]
    end
    api -->|POST /charges| fakepsp[假 PSP<br/>可注入差異]
    recon -->|GET /settlements| fakepsp
    api --> db[(Postgres)]
    recon --> db
    agent -->|只寫建議與呼叫紀錄| db
    agent -->|provider 介面| llm[Claude API<br/>或 fake provider]
    panel --> db
    admin[Ivan] -->|看資料、接受 / 退回| panel
```

## 文件

| 文件 | 內容 |
|---|---|
| [docs/workflow.md](docs/workflow.md) | Agent 與 Ivan 的分工、關卡與 PR 流程 |
| [docs/ai-agent.md](docs/ai-agent.md) | AI agent 設計：provider 介面、結構化輸出、呼叫紀錄、測試與 eval |
| [docs/invariants.md](docs/invariants.md) | 不變量（INV）草案 |
| [docs/tickets/README.md](docs/tickets/README.md) | Ticket 總表與依賴圖 |

## 預計目錄結構

```
cmd/api/            付款 API + 對帳 + agent + admin panel
cmd/fakepsp/        假 PSP
cmd/eval/           agent eval runner
internal/database/  Postgres 連線與 migration
internal/httpapi/   HTTP 路由與 handler
internal/money/     金額型別（int64 最小單位 + 幣別）
internal/payment/   付款與狀態轉換
internal/idem/      冪等鍵
internal/psp/       PSP client 與結算檔解析
internal/recon/     對帳引擎
internal/ai/        provider 介面與實作、agent
internal/admin/     panel handler 與模板
internal/invariants/ INV checker
migrations/         SQL migration
prompts/            版本化的 prompt
eval/cases/         eval 題目
test/integration/   整合測試
test/scenarios/     情境資料
```
