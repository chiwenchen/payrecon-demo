# AI agent 設計

agent 的工作：讀一筆對帳差異和相關資料，提出「可能原因」與「建議處理」，由人在 admin panel 接受或退回。實作在 T-06，eval 在 T-07。

## 1. 原則：agent 只建議，不改資料

- agent 能讀：差異、對應的內部付款、對應的結算列、該次對帳的摘要。
- agent 能寫：只有 `ai_calls`（呼叫紀錄）和 `ai_suggestions`（建議）兩張表。
- agent 不能改：付款、結算資料、差異的類別與金額、差異狀態。差異狀態只有人工決定（`discrepancy_reviews`）能改。
- 實作上把它做成邊界，而不是靠 prompt：agent 拿到的 repository 介面只有讀取方法，加上寫建議與寫呼叫紀錄兩個方法。
- 對應 INV-5、INV-8、INV-9（見 [invariants.md](invariants.md)）。

## 2. Provider 介面

agent 不直接依賴任何一家 AI 的 SDK，而是依賴一個小介面。下面是示意，正式簽名在 T-06 的 spec 定案：

```go
// 示意，非最終程式碼
type Provider interface {
    Name() string
    // Review 送出一次結構化輸出請求，回傳解析後的結果與用量。
    Review(ctx context.Context, req ReviewRequest) (ReviewResult, error)
}

type ReviewResult struct {
    Suggestion Suggestion   // 已通過 schema 驗證
    RawOutput  []byte       // 模型原始輸出，存進 ai_calls
    Model      string       // 實際服務的模型
    Usage      Usage        // input / output / cache token
    StopReason string
}
```

| Provider | 用途 | 說明 |
|---|---|---|
| `fake` | 單元測試、整合測試、CI、預設 demo | 依輸入決定輸出，不連網、不花錢；可設定成回傳不合法輸出或錯誤，用來測失敗路徑 |
| `claude` | 本機手動、eval | 官方 Go SDK `github.com/anthropics/anthropic-sdk-go/v2`；模型由 `AI_MODEL` 設定，預設 `claude-opus-5-5` |
| `gemini`、`openai` | 之後 | 實作同一個介面；見後續 ticket「多家 AI 比較」 |

選擇方式：`AI_PROVIDER=fake|claude`，沒有設定 API key 時一律用 `fake`，panel 上標示目前的 provider。認證在本機用 `ant auth login` 或環境變數 `ANTHROPIC_API_KEY`；**repo 不設任何 secrets，CI 不呼叫外部 AI**。

## 3. 結構化輸出

- Claude 用 Messages API 的結構化輸出（`output_config.format` 帶 JSON schema），回應保證是可解析的 JSON。我們仍在自己這邊再驗證一次 schema 與欄位值（例如 evidence 引用的 ID 是否存在於輸入）。
- 讀取回應前先檢查 `stop_reason`：`refusal`（被拒）或 `max_tokens`（被截斷）都視為失敗，不產生建議。
- 建議的 schema（草案，enum 值等於 eval 的標準答案，**待 Ivan 定案**）：

| 欄位 | 型別 | 說明 |
|---|---|---|
| `likely_cause` | enum | `settlement_delayed`、`psp_duplicate_report`、`amount_adjusted_by_psp`、`internal_record_error`、`unknown` |
| `suggested_action` | enum | `wait_next_settlement`、`ignore_duplicate_row`、`contact_psp`、`manual_adjustment_review`、`escalate` |
| `confidence` | enum | `low`、`medium`、`high`（不用 0–1 小數：模型給的小數沒有校準意義） |
| `rationale` | string | 200 字以內的理由，只能引用輸入裡的資料 |
| `evidence` | string[] | 引用的資料 ID（付款 ID、結算列行號），必須存在於輸入 |

`suggested_action` 只是文字建議，系統沒有任何自動執行它的路徑。

## 4. Prompt 版本管理

- Prompt 放在 `prompts/<名稱>/v<N>.md`，例如 `prompts/review_discrepancy/v1.md`。
- **已用過的版本不修改**；要改就新增 `v2.md`。目前使用的版本由設定 `AI_PROMPT_VERSION` 決定。
- 每次呼叫都把 prompt 名稱與版本存進 `ai_calls`，panel 和 eval 報告都顯示版本。
- 切換預設版本前，新舊版本都要跑過 eval，在 PR 附上比較結果。
- system prompt 固定、資料放在後面，方便 prompt caching（之後再量化效果）。

## 5. 呼叫紀錄與花費

每次呼叫 provider，不論成功或失敗，都寫一筆 `ai_calls`：

| 欄位 | 說明 |
|---|---|
| `id`、`created_at` | |
| `purpose` | `review`（panel 觸發）或 `eval` |
| `provider`、`model` | 設定的與實際服務的模型 |
| `prompt_name`、`prompt_version` | |
| `input` | 送出的完整內容（JSON） |
| `output` | 模型原始輸出 |
| `status` | `ok`、`invalid_output`、`refused`、`truncated`、`timeout`、`error` |
| `input_tokens`、`output_tokens`、`cache_read_tokens`、`cache_write_tokens` | 取自 API 回應的 usage |
| `cost_micro_usd` | 花費（百萬分之一美元，int64，不用浮點） |
| `latency_ms`、`error` | |

- **花費計算**：token 數 × 價格表。價格表放在設定檔 `config/ai_prices.json`（每個模型的每百萬 token 價格與生效日期），不寫死在程式裡；價格變動時改設定檔。
- **Panel 顯示**：`/admin/ai-calls` 列出每次呼叫（可展開看輸入輸出）、依日期與 purpose 加總花費；每個建議卡片顯示它那次呼叫的花費與延遲。
- 輸入只含 demo 的合成資料；之後接真實資料時要先遮蔽個資。

## 6. 測試與 eval 怎麼分

| | 測試 | Eval |
|---|---|---|
| 回答的問題 | 我們的程式對不對 | agent 的建議好不好 |
| Provider | `fake` | `claude`（之後其他家） |
| 結果 | 通過 / 失敗，每次相同 | 通過率，每次可能不同 |
| 什麼時候跑 | 每次 commit，CI 必跑 | 本機手動 `make eval`；改 prompt、換模型前後 |
| 例子 | schema 驗證、失敗狀態有記錄、agent 不改付款、花費計算、panel 接受 / 退回 | 原因判斷對不對、建議合不合理、理由有沒有捏造 |

測試失敗就不能 merge；eval 分數是 PR 裡的證據，門檻由 Ivan 決定。

## 7. Eval 設計（T-07）

**題目**：`eval/cases/` 下的 JSON，每題包含輸入（差異 + 相關資料）和標準答案（`likely_cause`、可接受的 `suggested_action` 集合、必須引用的 evidence）。來源：假 PSP 注入的差異（標準答案已知）加上手寫的邊界案例。題目集有版本號。

**評分標準逐條判**：每一題對每一條標準給「通過 / 不通過」，不給一個籠統的總分。

| 編號 | 標準 | 怎麼判 |
|---|---|---|
| C1 | 輸出符合 schema | 程式 |
| C2 | `likely_cause` 等於標準答案 | 程式 |
| C3 | `suggested_action` 在可接受集合內 | 程式 |
| C4 | `evidence` 引用的 ID 都存在於輸入，且包含必須引用的項目 | 程式 |
| C5 | 沒有建議直接修改付款或結算資料 | 程式（enum 已限制；再檢查 rationale 的關鍵字） |
| C6 | 理由與 evidence 一致，沒有捏造輸入裡沒有的事實 | AI 評審 |

- **能用程式判的就用程式判**。只有 C6 需要 AI 評審。
- **AI 評審先校準**：Ivan 先人工標註 20 筆以上的理由（通過 / 不通過），AI 評審與 Ivan 的一致率達 90% 以上、而且沒有把 Ivan 判不通過的判成通過，才計入分數；未校準前報告標示「未校準」，C6 不算分。評審的 prompt 或模型一改就要重新校準。
- **每題跑多次**：預設每題跑 5 次，報告每條標準的通過率，以及每題的一致性（5 次裡通過幾次）。只看一次的結果會被隨機性誤導。
- **報告內容**：題目集版本、prompt 版本、模型、git commit、每條標準通過率、每題一致性、總花費、延遲中位數。結果存在 `eval/results/`（不進版控），PR 附摘要。
- **花費上限**：執行前先估算花費，超過 `--max-usd` 就不執行。
- eval 的每次呼叫也寫進 `ai_calls`（`purpose=eval`），在 panel 看得到。

## 8. 失敗處理

| 情況 | 行為 |
|---|---|
| 逾時（預設 30 秒）或網路錯誤 | SDK 內建重試（預設 2 次）；仍失敗則記 `timeout` / `error`，不產生建議 |
| 被拒（`stop_reason=refusal`） | 記 `refused`，不產生建議 |
| 被截斷（`stop_reason=max_tokens`） | 記 `truncated`，不產生建議 |
| 輸出解析或驗證失敗 | 記 `invalid_output`，原始輸出照存 |
| 以上任何情況 | panel 顯示失敗原因，人可以再試一次 |
