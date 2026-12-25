---
name: fix-one-by-cr-docs
description: Use when fixing findings from a code review document, audit report, or bug list one item at a time — especially when the user asks to go issue by issue from a CR doc, confirm each plan before editing, or track the remaining count.
metadata:
  version: 1.4.0
---

# Fix One by One from CR Docs

## Overview

A review finding is a **hypothesis**, not an instruction. Write the findings down first, confirm each against the code, report it as a business scenario, get approval, then fix it under TDD and prove nothing else broke.

**Core principle:** One issue → one persisted finding → one verified claim → one approved report (operation → fix steps → effect → derived problems → prevention → scope) → one red test → one minimal fix → one blast-radius check → one full verification.

A fix that passes its own test but silently breaks a sibling path is **not done**.

The analysis is exhaustive; the report is short. The reader owns the product and approves the fix from the report alone, so the report describes operations and outcomes, not code.

## The Shape of a Fix Session

Every issue goes through this loop, in order, and stops for approval between plan and code:

```dot
digraph fix_loop {
    rankdir=LR;
    persist [label="Persist findings\nfile", shape=box];
    verify [label="Verify claim\nagainst code", shape=box];
    plan [label="Report 6 items:\n操作/修法/效果/\n衍生问题/防再犯/范围", shape=box];
    wait [label="Wait for\n\"ok\"", shape=diamond];
    red [label="Write failing\ntest, run it", shape=box];
    green [label="Fix, run\ntargeted tests", shape=box];
    blast [label="Blast-radius check\n+ derived-bug hunt", shape=box];
    full [label="Full suite,\nreport evidence", shape=box];
    sync [label="Update file,\nsync docs,\nreport remaining", shape=box];

    persist -> verify -> plan -> wait;
    wait -> red [label="approved"];
    wait -> plan [label="revised"];
    red -> green -> blast -> full -> sync;
    sync -> verify [label="next finding"];
}
```

One issue per turn. "顺带" fixes belong in the next issue, not this diff.

## Step 0 — Persist the Findings File

The findings file is the session's single source of truth; conversation memory does not survive compaction, and a summary silently distorts paths and counts.

- For read-only requests, report in chat and stop before writing files or starting the repair loop.
- Reuse the designated findings file or project tracker. When the input is a chat report, audit paste or another agent's output, follow the project's layout. Otherwise reuse or create `.scratch/<feature>/review.md` alongside the spec and tickets.
- Match existing findings by ID and claim before appending. Preserve previous status and evidence. Keep one row per finding with ID, claim, `file:line` and status `todo | fixed | rejected`.
- Update the row after each fix.
- Keep the working analysis beside each row (or in the repo's fix-log section): impacted artifacts, how each was checked, derived problems, search evidence. Step 4 walks this list; the Step 2 report shows only its conclusions.

**Done when** the remaining count is readable from the file alone, without this conversation.

## Step 1 — Verify Before Believing

- Read every file:line the findings file cites, plus callers/consumers and current migrations/config.
- Reviews go stale: a role may have been renamed, a table dropped, a duplicate item invented. **If the claim is wrong, say so and change no code.**
- If the finding may be systemic, audit every parallel path before choosing a fix. Ask: "是只有这一处漏了，还是整个架构都没有？" Report the audit result, then offer options.
- Reproduce the defect when possible (test, log, screenshot) so 什么操作会出事 states observed behavior, not review wording.
- The suggested fix (`建议修复方向`) is a hypothesis too. Before reporting, trace what it would change beyond the finding: which callers take a different branch, which stored data no longer matches the new rule, which screens start showing something else. These traces become 改完可能带出的问题.

## Step 2 — Report in Business Terms, Then Stop

The report for one issue is six items, in this order, written in the conversation's language. 怎么修 is a numbered list of steps. Each item stays within the size in the table: check the count before sending and trim what exceeds it. What does not fit moves to the findings file beside the finding — line ranges, grep counts, test names, extra steps, extra list entries — and the report keeps the conclusion and the count.

```markdown
### 问题 N：<标题，用业务语言>（P1/P2/P3）

**什么操作会出事**：<谁>在<哪个页面/入口>做<什么动作>，本应 <正确结果>，实际 <错误结果>。
**怎么修**：
1. 在<哪个环节>，把<原来的做法>改成<新的做法>。
2. …
**修完的效果**：<重做上面的动作，现在会怎样>。
**改完可能带出的问题**：<什么操作下> → <可能的新问题>；兜底：<怎么处理>。
**以后怎么防**：<系统本该守住的规则>，但<这次是哪一环没守住>；<加什么闸门>。
**改动范围**：<文件名…>；连带检查：<接口/页面 — 验了什么>。
```

Filled in, from a real review:

```markdown
### 问题 7：审核报告里有的问题只写了半句话（P1）

**什么操作会出事**：评估师打开审核报告，看到有的问题标题或描述只有半句话，比如"因凭证金额与"。本应是完整的标题和一段完整的话。
**怎么修**：
1. 模型写问题时单独写一个"标题"，不再从描述的第一句里截标题。
2. 问题描述整段保留，不再切成"第一句 + 两行明细"。
3. 交付前加一道检查：描述必须是完整的句子（6–420 字、括号引号成对、句末有标点），不通过就不交付。
4. 网页弹窗、HTML、DOCX 统一为：有标题就显示标题，没有标题直接显示描述。
**修完的效果**：重新生成报告，每条问题都是完整的标题加一段完整的描述；没写完整的描述在交付前就被拦下。
**改完可能带出的问题**：模型偶尔不写标题，这条问题就没有标题；兜底：第 4 步，标题改为可选，没有标题时直接显示描述。
**以后怎么防**：系统本该保证"进报告的话是完整的"，但标题是从描述里切出来的、描述又被按行数截断，没人检查切完还成不成句。把第 3 步的检查固定成交付门禁，再补上回归测试。
**改动范围**：`audit-fanout.ts`、`audit_review.py`、`audit_delivery.py`；连带检查：网页问题弹窗、HTML 报告、DOCX 问题清单 —— 各验一遍没有标题时的显示。
```

Size and bar for each item:

| Item | Must contain | Size | Passes when |
|---|---|---|---|
| 什么操作会出事 | who does what where, expected vs actual | ≤ 80 字 | the reader recognizes the situation from using the product |
| 怎么修 | steps in the order they will be done, each naming the stage, the behaviour it replaces, and the new behaviour | 1–4 steps, ≤ 50 字 each | every step is specific enough to be wrong: the reader could point at one and say "第 2 步不对" |
| 修完的效果 | the same operation repeated, the new observable result | ≤ 60 字 | a test or a manual step can check it |
| 改完可能带出的问题 | per item: the operation that triggers it → the new problem → the countermeasure | ≤ 3 items, ≤ 60 字 each | every countermeasure is part of this fix or is stated as deferred |
| 以后怎么防 | the rule the system should have kept, the link that failed, the gate that would have caught it | ≤ 100 字 | the gate has a name: a test, a constraint, a lint rule, a doc |
| 改动范围 | files by name; each sibling artifact with what was verified | file names only, ≤ 5 sibling checks | it matches the analysis in the findings file |

Writing rules:

- Name things the way the product names them. Code identifiers, library names and internal format names appear on the 改动范围 line; elsewhere say what the thing is for the user (表格库, not openpyxl; Word 还是 Excel, not `word/` 还是 `xl/`).
- **什么操作会出事** is what the user does and what the user sees. The internal chain behind it — which script, which field, which branch — is placed in 以后怎么防 as one clause and in the findings file in full.
- **怎么修** states the change, not the direction. "不再硬截断" is a direction; "标题由模型单独写，不再从描述的第一句里截" is a change. Each step names the stage it touches, what it used to do, and what it will do now — thresholds, fields and pages included, in product terms.
- **改完可能带出的问题** comes from the Step 1 trace, in the form "X 现在走另一条分支，所以 <操作> 下会 <结果>". Rank by likelihood × impact and show the three that matter most, certain changes first because the reader will meet them; the rest are rows in the findings file, and the item ends with "另有 N 条见 findings 文件".
- **"未发现"** is acceptable only with what was traced: "逐项查过 <A>、<B>，未发现".
- **以后怎么防** is reasoned from first principles, not from the patch: state the rule in business terms (谁负责，谁就能看), name the layer that failed to keep it (missing validation, duplicated state, a stale default, an unguarded boundary, a missing test), then name the gate. The gate that belongs to this fix — normally the red test from Step 3 — lands now; anything larger is a new row in the findings file, named here in one clause.
- An item that cannot be written yet — no step can be stated as a concrete change, or no sibling artifact can be named — means the analysis is unfinished. Keep analyzing; the report stays six items.

Then **stop**. Do not edit until the user says "ok". Offer A/B only when there is a genuine architectural fork; otherwise recommend one path. An alternative is the last entry under 怎么修: one sentence starting with "备选：". When Step 1 shows the claim does not hold, the report is 什么操作会出事 plus the evidence that refutes the claim, and the row becomes `rejected`.

## Step 3 — TDD the Fix

- **Backend (Go):** add a test that fails for the right reason, run it red, implement, run green. Follow repo style (plain `t.Fatalf`, table tests where natural). MySQL integration tests read `CRWU_TEST_MYSQL_DSN` (bootstrap per the repo README) and clean up their rows (`t.Cleanup`); verify zero residue.
- **Frontend (Vitest + Testing Library):** assert user-visible behavior; watch the test fail first. If a test hangs, suspect an unstable mock dependency (a fresh object from a mocked hook re-triggers effects) — fix the mock, not the timeout.
- **Root fix over symptom patch.** If one page reveals a shared-helper bug, fix the helper and update its unit tests; do not add page-local overrides. Reuse existing patterns (e.g. `AbortController` + `isAbortError`) instead of inventing a parallel one.

## Step 4 — Check the Blast Radius

The green test only proves the issue you aimed at. Now walk the analysis recorded in the findings file, and re-check every item of 改完可能带出的问题 from the approved report: confirm each countermeasure holds, or report that it does not. Hunt for derived bugs along these dimensions:

| 维度 | 检查动作 |
|---|---|
| 调用方/消费方 | grep 改动符号、路由、字段的全部引用，逐个确认行为仍符合预期 |
| 接口契约 | 请求/响应字段、错误码、状态码、权限中间件顺序是否变化 |
| 双端一致 | 后端权限/状态改了，前端菜单、路由守卫、按钮、文案是否要同步 |
| 数据层 | 迁移、索引、唯一键、历史数据兼容、幂等键维度 |
| 状态机/并发 | 重试、租约、事务边界、通知去重是否被新分支破坏 |
| 配置/部署 | env、manifest、镜像 tag、overlay 是否与新默认值一致 |
| 相邻路径 | 同类代码是否存在同样缺陷（系统性问题），尤其共享 helper |

**Derived-bug rule:** for every condition or guard you changed, write down which previously-passing inputs now take the other branch, and test at least one of them. If you cannot name one, you have not looked hard enough.

Minimum evidence for "没有衍生 bug": grep hit counts, tests run for each impacted feature, and any manual/visual check. A conclusion without that evidence is not a conclusion.

## Step 5 — Verify Fully, Then Claim

Run the project's real suite, not just the targeted test. Find the repo's documented full-suite entry and use it; in this repo that is `make verify` (DB bootstrap in README「Testing」):

```bash
# backend
go build ./... && go vet ./... && gofmt -l <changed files>
make verify

# web
cd web && npm run lint && npm run typecheck && npm run test -- --run && npm run build
```

For UI/layout claims, verify visually (headless screenshot before/after), not only by reading CSS. If the user wants to inspect locally, rebuild binaries and restart the dev services; never leave a stale build running.

Keep the evidence for the result report in Step 6: test counts, command outcomes, and the blast-radius checks from Step 4. "改好了" without output is not a report.

## Step 6 — Report the Result, Sync the Artifacts

The result report repeats the shape of Step 2, so the reader sees one operation before and after:

```markdown
**修完了**：重做"<那个操作>"，现在 <正确结果>（证据：<测试/命令 — 结果>）。
**连带检查**：<接口/页面>：<结论>（证据）；…
**改完带出的问题**：<出现的：怎么兜住的>；<没出现的：靠什么确认>。
**防再犯**：<本次落地的闸门>；<更大的根治项 → 已记入 findings 文件>。
**剩余**：N 条（读自 findings 文件）。
```

- Mark each finding `fixed` in the findings file **only after** full verification, following the repo's fix-log convention; correct the file's own misstatements as you go.
- Update handoff docs, migration READMEs, and design notes in the same change when a contract, schema, or behavior changed.

## Commit Discipline

- English Angular format: `<type>(<scope>): <subject>`; no `Co-Authored-By`.
- Commit only when asked. Never push unless asked.
- Code comments in English and sparse; explain *why*, not *what*.

## Red Flags — STOP

| Thought | Reality |
|---|---|
| "这几条都简单，一起改了吧" | Batching hides which fix broke what, and skips per-issue approval. |
| "Review 写得很具体，应该没错" | Verify anyway — reviews contain stale paths and wrong counts. |
| "Review 在对话里，我记得住" | Compaction 后路径和计数都会失真；先写 findings 文件。 |
| "修改建议是复审文档给的，照做就行" | It is a hypothesis like the finding — trace what it would break before reporting it. |
| "方向写清楚就行，细节实现时再说" | The reader approves steps, not a direction — a step nobody could object to is not a plan. |
| "情况复杂，写不进这么短" | Complexity becomes more steps or more list entries in the findings file; each step is still ≤ 50 字, and the report carries the count. |
| "先改完，测试随后补" | Delete it. Write the failing test first. |
| "我只跑刚写的测试就够了" | Run the full suite; unrelated red is still your report's job. |
| "顺手把这个也优化一下" | Out of scope. Note it, stay on the issue. |
| "改完就勾选 review 文档" | Tick only after full verification. |
| "用户没说别的，我继续下一题" | Only after reporting the current result and remaining count. |
| "这个改动只影响这一行" | 影响面必须列调用方与消费方；grep 过再下结论。 |
| "测试绿了就没有衍生 bug" | 测试只覆盖你想到的路径；按影响面清单逐项回归。 |
| "改完不会带出问题" | 没有 trace 证据的"未发现"不算结论；写明查过什么。 |
| "分析做了这么多，不写进报告可惜了" | The report is six items; the analysis is already in the findings file. |

**All of these mean: stop, return to the loop.**
