# Deslop

- **来源**: https://github.com/cursor/plugins
- **类型**: git
- **版本**: 1.2.0（[6806285](https://github.com/cursor/plugins/tree/6806285baa693aa11896f68bdb1b9d12d54ff779/cursor-team-kit)）
- **路径**: cursor-team-kit/skills/deslop

## 说明

Remove AI-generated code slop and clean up code style

清理本次改动中多余的防御分支、注释、类型绕过和嵌套，沿用周围代码风格。

## 安装

与 [pstack](../pstack/install_reference.md) 共用 `vendor/cursor-plugins`。核对版本后，若已使用锥形稀疏检出，执行 `git -C vendor/cursor-plugins sparse-checkout add cursor-team-kit` 保留既有目录。只将上面的 deslop 目录链接为 [Codex](../../../INSTALL.md#codex) 的 `skills/deslop`，保留上游 LICENSE。

Codex 注册名为 `cursor-team-kit:deslop`。上游建议比较 main。个人配置限定为从本次任务开始新引入的差异，保留其他改动、外部边界校验和现有契约。清理后复验受影响的行为。

## Skills 列表

仅列 Cursor Team Kit，描述取自该版本的 SKILL.md。

| Skill | Description | 已集成 |
|---|---|---|
| check-compiler-errors | Run compile and type-check commands and report failures | ❌ |
| control-cli | Build or adapt a local harness to drive, inspect, and profile an interactive CLI or TUI without external services. Use for CLI UX checks, startup regressions, memory leaks, hangs, prompt flows, or terminal demos. | ❌ |
| control-ui | Build or adapt a local browser/CDP harness to drive and inspect a web, IDE, or Electron UI. Use for local UI verification, screenshots, accessibility snapshots, perf profiles, visual diffs, or reproducing UI bugs. | ❌ |
| deslop | Remove AI-generated code slop and clean up code style | ✅ |
| fix-ci | Find failing PR checks, inspect logs or external check links, and apply focused fixes | ❌ |
| fix-merge-conflicts | Resolve merge conflicts non-interactively, validate build and tests, and finalize conflict resolution | ❌ |
| get-pr-comments | Fetch and summarize review comments from the active pull request | ❌ |
| loop-on-ci | Monitor PR checks and fix failures until green. Uses gh pr checks as the source of truth for PR-attached checks. | ❌ |
| make-pr-easy-to-review | Prepare PRs for review by cleaning noisy history, improving PR descriptions, and adding reviewer guidance without changing code behavior. Use for "make this easy to review", "tidy this PR", "clean up commits", or "annotate the diff". | ❌ |
| new-branch-and-pr | Create a fresh branch, complete work, and open a pull request | ❌ |
| pr-review-canvas | Generate an interactive PR review walkthrough as an HTML page. Fetches PR data via gh API, categorizes files into core vs mechanical changes, adds reviewer annotations, and renders diffs with moved-code detection. Use when the user pastes a GitHub PR URL and asks for a review, walkthrough, or summary, or says "review this PR". | ❌ |
| review-and-ship | Review the current branch for bugs, intent fit, and test coverage; run or write tests; commit focused work; open or update a PR. | ❌ |
| run-smoke-tests | Run Playwright smoke tests, debug failures, and verify fixes | ❌ |
| thermo-nuclear-code-quality-review | Run an extremely strict maintainability review for abstraction quality, giant files, and spaghetti-condition growth. Use for a thermo-nuclear code quality review, thermonuclear review, deep code quality audit, or especially harsh maintainability review. | ❌ |
| verify-this | Verify a claim with fresh local evidence: restate it falsifiably, capture baseline and treatment, compare artifacts, and return VERIFIED, NOT VERIFIED, or INCONCLUSIVE. | ❌ |
| weekly-review | Produce a weekly synthesis of authored commits with highlights by bugfix, tech debt, and net-new work | ❌ |
| what-did-i-get-done | Summarize authored commits over a user-specified time period into a concise update | ❌ |
| workflow-from-chats | Extract durable working preferences from recent Cursor chats and convert them into skills, rules, or workflow docs. Use when asked to learn preferences, mine feedback, personalize workflows, or generate team/person-specific agent guidance. | ❌ |

## License

MIT License

Copyright (c) 2026 Cursor

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
