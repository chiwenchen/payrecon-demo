# 開發流程與分工

沿用 payrecon v2.1（12/19 定版）的分工，並在最前面加一步：**ticket 細節先寫成文件、經 Ivan review 通過才開發**。

## 角色

**Agent 負責**
- 列 ticket，把 ticket 細節寫進 `docs/tickets/T-xx.md`（驗收條件用 EARS 格式）。
- 寫開發 spec，放在 PR description 上半部；依風險分 A/B/C 三級，只畫影響決策的圖。
- 依 Ivan 的情境表草擬 Go 單元測試和整合情境，先放空的型別和函式，對空實作跑出紅燈。
- 寫實作到全綠。
- PR 說明下半部補「實際做法與 spec 的差異」和證據（`go test -race`、`make integration` 先紅後綠、mutation、INV checker）。
- 開所有 PR（用 bot 帳號）。

**Ivan 負責**
- 讀票提問，定情境表和不變量定義。
- 核准各關卡：步驟 0 的 ticket 文件，以及後面四個關卡。
- 招牌情境的測試由 Ivan 自己逐行改。
- Review、approve 所有 PR；approve 後自動合併（見下方「自動合併」）。

## 流程

| 步驟 | 誰做 | 產出 | 通過條件 |
|---|---|---|---|
| 0. Ticket 文件 | Agent 寫，Ivan review | `docs/tickets/T-xx.md`（純文件 PR） | Ivan approve 並 merge |
| 1. Ticket 草稿 | —（步驟 0 的 PR merge 即視為通過） | 開發 PR 建立後，Ivan 讀票提問、給情境表 | 步驟 0 merge |
| 2. Spec | Agent | PR description 上半部（draft PR） | Ivan 在 draft PR 上按 Approve |
| 3. 失敗測試 | Agent 草擬，Ivan 核准 | 測試 commit：空型別與函式 + 測試，跑出紅燈 | Ivan 確認紅的原因是**斷言失敗**，不是編譯或測試資料錯誤，在 draft PR 上按 Approve；agent 留言記下鎖定的 commit SHA |
| 4. Merge | Agent 實作，Ivan approve | 實作 commit + PR 下半部的差異與證據 | CI 綠、Ivan approve 後自動合併 |

> 步驟 0 的 ticket 文件已經包含 EARS 驗收條件，所以**步驟 0 merge 即視為關卡 1 通過**；之後關卡 1 只剩「Ivan 讀票提問、給情境表」，不需要再另外核准一次。

```mermaid
flowchart TD
    s0[Agent 寫 docs/tickets/T-xx.md<br/>開純文件 PR] --> r0{Ivan review<br/>ticket 文件}
    r0 -- 提問 / 退回 --> s0
    r0 -- approve + merge<br/>= 關卡 1 通過 --> g1[Ivan 讀票提問<br/>給情境表]
    g1 --> s2[Agent 開開發 PR<br/>description 上半部寫 spec]
    s2 --> g2{關卡 2：spec}
    g2 -- 退回 --> s2
    g2 -- 核准 --> s3[Agent 依情境表寫測試<br/>空實作跑出紅燈]
    s3 --> g3{關卡 3：失敗測試<br/>紅的原因是斷言失敗？}
    g3 -- 不是 / 要改 --> s3
    g3 -- 是，鎖定 SHA --> s4[Agent 實作到全綠<br/>補差異與證據]
    s4 --> g4{關卡 4：Ivan review}
    g4 -- 要改 --> s4
    g4 -- approve --> m[自動 squash 合併]
```

### Issue 與規格文件的分工

- **Issue 管「有哪些事、做到哪」**：每張票一個 issue，放摘要、依賴、討論與優先順序，並用標籤分類（`feature`、`infra`、`config`、`mvp`）。
- **`docs/tickets/T-xx.md` 放完整規格**：範圍、資料變更、驗收條件、情境表。規格要經 Ivan 在 PR 上 approve，修改紀錄也留在 git。
- issue 只寫摘要並連到規格文件，不複製規格內容，避免兩邊不一致；有出入時以規格文件為準。
- 開發 PR 的 description 第一行寫 `Closes #<issue 編號>`，合併時 issue 自動關閉。
- 不需要規格的小事（例如工具設定）只開 issue。

### Draft PR 與 CI

- 開發 PR 先開成 **draft**，到關卡 4 才轉為 ready for review。draft 不會開啟 auto-merge，所以 Ivan 在關卡 2、3 按 Approve 不會合併。
- Ivan 的 Approve 對應當時等待核准的關卡；在對話中說同意也算。之後推新 commit，舊的 approve 會失效，關卡 4 一定要重新 approve。
- **CI 紅燈不能合併**。每次推 commit 後 agent 都要檢查 CI；紅燈先修，綠燈才轉 ready、請 Ivan 做關卡 4 的 review。
- 唯一例外是關卡 3：只有測試、還沒有實作，CI 紅燈是預期的，Ivan 確認的是紅的原因。

### 步驟 0 細則：有問題先問，再寫

- 開始寫 `docs/tickets/T-xx.md` 之前，先列出所有需要 Ivan 確認的問題（範圍、設計選擇、門檻、命名等），**在撰寫之前就問**，等 Ivan 回答後再寫。
- 不要先把 ticket 寫完，才在文末列「待 Ivan 決定」。
- 撰寫途中才發現新的問題時，先停下來問，不要先假設一個答案寫進去。
- ticket 文件裡只寫已經確認的內容；若 Ivan 決定某項之後再定，在文件中標明「之後決定」與原因。

### 步驟 0 細則：每張票都要有「資料變更」

每份 `docs/tickets/T-xx.md` 都要有固定段落 `## 資料變更`，放在「範圍」之後、「驗收條件」之前，包含三個部分：

1. **新增表**：每張表列出欄位、型別、主鍵、唯一約束與索引。
2. **修改既有表**：新增、修改、刪除了哪些欄位或約束，標出修改前與修改後。
3. **循序圖**：用 mermaid `sequenceDiagram` 標出每一步寫入哪張表、改了哪些欄位；沒有寫入的步驟也要標明。

從 T-03 開始，資料表的每個欄位都要有「備註」欄，說明這個欄位是做什麼用的，不能留空；ticket 與開發 PR 的 description 都適用。

「新增表」或「修改既有表」沒有內容時寫「無」，不能省略。開發 PR 的 description 也要包含資料變更與循序圖。

## 規則

- **一張 ticket 一個分支、一個 PR**；前一張 merge、pull main 之後才開下一張，不平行開分支。
- **鎖定的測試不能在實作中修改**：關卡 3 鎖定後，實作 commit 不能改 `test/scenarios`、`test/integration`、`internal/invariants`，也不能改該 ticket 鎖定的單元測試檔。檢查方式：`git diff <鎖定 SHA>..HEAD -- test/scenarios test/integration internal/invariants` 必須為空。
- **測試寫錯就開獨立的修測試 PR** 給 Ivan 核准，不在實作 PR 裡改。
- **PR 一律由 Agent 用 bot 帳號開**；Ivan 負責 review、approve。
- **Agent 不執行任何 merge 指令**，也不 approve。

## 自動合併（T-19）

- PR 開啟時，`.github/workflows/auto-merge.yml` 會為它開啟 GitHub 的 auto-merge（squash）。
- 合併仍然要滿足 main 的 ruleset：至少 1 個 approve、approve 後若有新 commit 要重新 approve、沒有 bypass；CI 加入後也要 CI 通過。所以 **Ivan approve 就等於合併**。
- 合併後的遠端分支由每日排程 workflow（`delete-merged-branches.yml`）刪除，最晚隔天清掉；分支在合併後若又有新 commit、或仍被 open PR 使用，就不會刪。main 上的 commit 標題是 PR 標題。
- 不想讓某個 PR 在 approve 後立刻合併：在 PR 頁面按「Disable auto-merge」，之後再手動合併。workflow 不會在推新 commit 時重新開啟。
- draft PR 與來自 fork 的 PR 不會開啟 auto-merge。
- CI 只在 PR 執行，合併後不再跑。之後加入部署時，在部署前對 main 再跑一次 CI，確認合併後的結果沒有壞。
- 不要求 PR 合併前先跟上最新的 main：開發的人一多，每合併一個 PR，其他 PR 都要更新並重跑 CI，重複更新的次數太多。
- 不設 secrets，不加呼叫外部服務的 workflow；AI 呼叫只在本機手動執行（見 [ai-agent.md](ai-agent.md)）。

## 風險等級

| 等級 | 什麼情況 | Spec 要寫到什麼程度 | 證據 |
|---|---|---|---|
| A | 動到金額、付款或差異狀態、冪等、並發、AI 寫入資料庫的流程 | 完整 spec；狀態圖或序列圖（只畫影響決策的）；列出失敗情境 | `go test -race`、`make integration` 先紅後綠、mutation、INV checker |
| B | 新功能但不改核心資料的正確性（假 PSP、panel 顯示、eval 工具） | 精簡 spec，必要時一張圖 | `go test -race`、`make integration`（有影響時） |
| C | 骨架、設定、腳本、文件 | 一段說明 | CI 綠 |

## PR description 格式

```markdown
Closes #<issue 編號>

## Spec（關卡 2 前寫好）
- 風險等級：A / B / C
- 要做什麼、不做什麼（對應 docs/tickets/T-xx.md）
- 設計與取捨（必要時附圖）
- 資料變更（新增表、修改既有表；沒有就寫「無」）與循序圖
- 情境表（Ivan 提供）與對應測試
- 影響的 INV

## 實際做法與 spec 的差異（實作後補）
- ...

## 證據
- go test -race：...
- make integration：先紅（附關卡 3 的輸出）後綠
- mutation：...
- INV checker：...
```

## Commit 與分支

- 分支：`t-xx/<短描述>`，文件 PR 用 `docs/<短描述>`。
- PR 標題與 commit 訊息格式：`[type][T-xx][category] 標題`，例如 `[feat][T-02][payment] Idempotent payment creation`。
  - `type`：Conventional Commits 的類型（`feat`、`fix`、`chore`、`docs`、`refactor`、`test`、`ci`、`perf`）。
  - `T-xx`：對應的 ticket 編號。
  - `category`：這張票主要改動的方向，讓系統變大後一眼看出改到哪一塊，例如 `database`、`payment`、`recon`、`ai-agent`、`admin`、`ci`。
  - squash 合併時，main 上的 commit 標題就是 PR 標題。
- Commit 作者是 bot 帳號（見下一節）。

## Bot 帳號

PR 由 bot 帳號開，Ivan 才能 approve（GitHub 不允許作者 approve 自己的 PR）。bot 只有 Write 權限，不在 ruleset 的 bypass 名單裡。bot 的 token 只存在本機，不進版控。
