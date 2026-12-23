# payrecon-demo：給 agent 的工作說明

含 AI agent 的支付對帳系統 demo（Go + Postgres + htmx）。目標與架構見 [README.md](README.md)；完整流程見 [docs/workflow.md](docs/workflow.md)，本檔只列最重要的規則。

## 分工

- **Agent**：寫 ticket 文件、spec、失敗測試、實作，以及 PR 下半部的差異與證據。
- **Ivan**：定情境表與不變量；核准步驟 0 與四個關卡；review、approve 所有 PR（approve 後自動合併）。

## PR 規則

- **PR 一律由 bot 帳號 `ivan-chen-bot` 開**。
- **Ivan 負責 review、approve**。approve（加上 CI 加入後的 CI 通過）後，GitHub 會自動 squash 合併（T-19 的 `.github/workflows/auto-merge.yml`）；合併後的遠端分支由每日排程 workflow 刪除（`delete-merged-branches.yml`）。
- **Agent 不執行任何 merge 指令，也不 approve**；不要取消或重開 auto-merge。main 有 ruleset：必須透過 PR、至少 1 個 approve、新 commit 讓舊 approve 失效、最後一次 push 之後要有 approve、禁止 force push 與刪除，沒有任何人能 bypass。
- **開發 PR 先開 draft**，關卡 4 才轉 ready；關卡 2、3 的 Approve 只代表該關卡通過。
- **CI 紅燈不能合併**：每次推 commit 後檢查 CI，紅燈先修，綠燈才請 Ivan 做最後 review（關卡 3 的紅燈測試除外）。
- **Issue 管狀態與討論，`docs/tickets/T-xx.md` 放完整規格**；issue 只寫摘要並連到規格。開發 PR 的 description 第一行寫 `Closes #<issue 編號>`。
- 一張 ticket 一個分支、一個 PR；前一張 merge 並 pull main 之後才開下一張。

## 寫 ticket 之前：有問題先問

寫 `docs/tickets/T-xx.md` 之前，如果已經有需要跟 Ivan 確認的問題，**先問，等回答後再寫**。不要寫完才在文末列「待 Ivan 決定」。撰寫途中發現新問題也一樣，先停下來問。

## 每張票都要有「資料變更」

`docs/tickets/T-xx.md` 與開發 PR 的 description 都要有這個段落：新增表（欄位、型別、主鍵、唯一約束、索引）、修改既有表（標出前後差異），沒有就寫「無」；並附循序圖，標出每一步寫入哪張表、改了哪些欄位。從 T-03 開始，每個欄位都要有「備註」說明用途，不能留空。細則見 [docs/workflow.md](docs/workflow.md)。

## 測試與資料

- 關卡 3 鎖定後，實作 PR 不能改 `test/scenarios`、`test/integration`、`internal/invariants` 與該 ticket 鎖定的測試；測試寫錯就開獨立的修測試 PR 給 Ivan 核准。
- 金額一律 int64 最小單位加幣別，禁止浮點數。
- agent（AI 審核功能）只建議、不改資料；見 [docs/ai-agent.md](docs/ai-agent.md)。

## 帳號與機密

- 這個資料夾的 git 透過 repo-local credential helper 使用 bot token；gh 透過 `.envrc`（direnv）取得 bot token。在非互動 shell 中要用 `direnv exec . gh ...`，否則會用到 Ivan 本人的帳號。
- 不印出、不寫入、不 commit 任何 token 內容；`.envrc` 已在 `.gitignore`。
- 不設 GitHub secrets，不加呼叫外部服務的 workflow；AI 呼叫只在本機手動執行。

## Commit

- PR 標題與 commit 訊息格式：`[type][T-xx][category] 標題`，例如 `[feat][T-02][payment] Idempotent payment creation`。
  - `type`：Conventional Commits 的類型（`feat`、`fix`、`chore`、`docs`、`refactor`、`test`、`ci`、`perf`）。
  - `T-xx`：對應的 ticket 編號。
  - `category`：這張票主要改動的方向，讓系統變大後一眼看出改到哪一塊，例如 `database`、`payment`、`recon`、`ai-agent`、`admin`、`ci`。
  - squash 合併時，main 上的 commit 標題就是 PR 標題。
- 作者是 bot 帳號。
