# Implement

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2（插件版本；上游 main 已核对 [`a4351dd`](https://github.com/mattpocock/skills/commit/a4351dd7ce7ab86cc94a183efb05abaccbae2470)，尚未发布新版本）
- **路径**: skills/engineering/implement

## 安装

个人 Codex 使用[独立补丁](../../../docs/maintenance.md#codex-补丁)，仅点名时使用 Matt，TDD 需用户或项目明确要求。下文安装示例及流程描述针对上游原版。

mattpocock/skills 是集合仓库，需克隆到本仓库 `vendor/` 目录后软链接单个 skill（`vendor/` 已被 `.gitignore` 排除）：

```bash
# 克隆集合仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/mattpocock/skills.git vendor/mattpocock-skills

# 软链接单个 skill 到 Claude Code
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/implement" ~/.claude/skills/implement
```

## 说明

Implement a piece of work based on a spec or set of tickets.

按用户给出的 spec 或 tickets 执行具体实现：用户传入 ticket 引用时先从 issue tracker 取回并报出标题（引用有歧义则先问）；修改行为前明确调用 `tdd`，由其确认测试边界，再实施改动；过程中频繁跑类型检查和单个测试文件，最后跑一次完整测试。上游流程先提交到当前分支，再调用 `code-review` 审查本会话的提交，并提交必要修复；实际提交、推送仍须遵守项目授权。

依据上游 [#1654](https://github.com/mattpocock/skills/pull/1654)，避免旧指令中的可选措辞让 Agent 无声跳过 TDD。

## 选型定位

**仅用户主动调用**（`disable-model-invocation: true`），模型不会自动触发，入口为 `/implement`。

与相邻 skill 的区别：

- `implement-spec` — 面向 `/to-spec` + `/to-tickets` 的完整产出，把 tickets 当任务图，用多个子 Agent 在集成分支上并发实现。体量大、需要已配置 issue tracker。
- `implement` — 单会话内按 spec 或 ticket 直接写代码，不做子 Agent 编排。适合范围明确、一个上下文能装下的实现。
- `writing-plans` / `executing-plans`（superpowers）— 先产计划再执行；`implement` 不负责计划，直接实现。

依赖：本 skill 会调用 `tdd` 与 `code-review` 两个 skill，安装前确认它们可用；若未安装 matt 版本，`code-review` 可能落到 Claude Code 内置的同名命令。
