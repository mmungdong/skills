# Implement Spec

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/implement-spec

## 安装

个人 Codex 使用[独立补丁](../../../docs/maintenance.md#codex-补丁)，仅点名时使用 Matt，TDD 需用户或项目明确要求。下文安装示例及流程描述针对上游原版。

mattpocock/skills 是集合仓库，需克隆到本仓库 `vendor/` 目录后软链接单个 skill（`vendor/` 已被 `.gitignore` 排除）：

```bash
# 克隆集合仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/mattpocock/skills.git vendor/mattpocock-skills

# 软链接单个 skill 到 Claude Code
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/implement-spec" ~/.claude/skills/implement-spec
```

## 说明

Implement the result of /to-spec and /to-tickets in code.

把 `/to-spec` 与 `/to-tickets` 的产出落到代码：tickets 不是步骤清单而是带阻塞关系的**任务图**，任何时刻都有一批可开工的 **frontier**。目标是在单个**集成分支**上实现整份 spec，每个 ticket 按 issue tracker 的关闭方式结清。

执行要点：

- 每个子 Agent 从全新上下文窗口启动；通信以**上下文指针**（spec、tickets、研究笔记、已有 commit）为主，不复制信息。
- 实现型子 Agent 尽量后台并行，各自在独立 worktree 与分支上工作：开工前确认 worktree 基于集成分支；用 `tdd` 构建；报完成前把集成分支最新提交合入自己分支。
- 合并由 merger 子 Agent 完成；合并改变 frontier 就继续拉起新的实现子 Agent，最大化并发。
- 全部完成后在集成分支上调用 `code-review`，由一个实现子 Agent 统一修复；最后清理所有 worktree。

## 选型定位

**仅用户主动调用**（`disable-model-invocation: true`），模型不会自动触发，入口为 `/implement-spec`。

与相邻 skill 的区别：

- `implement` — 单会话轻量实现，不派子 Agent。
- `implement-spec` — 多子 Agent + worktree + 集成分支的任务图编排，适合已拆成 tickets 的完整 spec。

依赖：需要先运行 `/setup-matt-pocock-skills` 配好 issue tracker 与领域文档布局；会调用 `tdd` 与 `code-review` 两个 skill，安装前确认它们可用。
