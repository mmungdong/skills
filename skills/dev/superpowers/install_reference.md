# Superpowers

- **来源**: https://github.com/obra/superpowers
- **类型**: git
- **版本**: 7.1.0

## 安装

**Claude Code**：可通过 Superpowers plugin marketplace 安装；如果本机未配置 marketplace，也可使用下面的 vendor 软链方式。

**个人 Codex**：按[独立安装策略](../../../INSTALL.md#codex)选择子技能。不要覆盖已有安装。

### Codex

在 7.1.0 上使用[本地补丁](../../../patches/superpowers-codex.patch)。调试时沿调用链定位原因，只在契约可能失效的位置增加校验。计划、TDD 和执行阶段按用户可见行为选择测试，优先复用，保留项目要求的检查。未修改上游仓库及其他宿主入口。

从本仓库根目录操作。先确认 Git 支持 worktree，且原版仓库已有指定提交。在 macOS 使用 Git，在 Windows 使用 Git for Windows。缺少对应能力或提交时先报告，不调整已有链接。

```sh
git -C vendor/superpowers worktree add --detach ../codex/superpowers 522986dabe61efd8bee711a6ffe30df679cf6195
git -C vendor/codex/superpowers apply --check ../../../patches/superpowers-codex.patch
git -C vendor/codex/superpowers apply ../../../patches/superpowers-codex.patch
```

逐条执行，任一步失败即停止。已有专用工作树时，先核对版本与差异。用 `git -C vendor/codex/superpowers apply --reverse --check ../../../patches/superpowers-codex.patch` 检查补丁是否已生效，不重复应用。

仅把 Codex 中的 `brainstorming`、`dispatching-parallel-agents`、`finishing-a-development-branch`、`systematic-debugging`、`test-driven-development`、`writing-plans`、`executing-plans`、`subagent-driven-development` 链接到 `vendor/codex/superpowers/skills` 下的对应目录。更新时在新目录核对上游差异并验证补丁后再切换。回滚时恢复备份的原版链接。

TDD 仅在用户或项目明确要求时启用。补丁包含新增的 `skills/test-driven-development/agents/openai.yaml`，重新生成时须包含此文件。总入口 `using-superpowers` 单独制作手动副本。验证方式见[维护指南](../../../docs/maintenance.md#codex-补丁)。

### 其他宿主

**OpenCode / 通用方式：vendor 软链**

克隆到本仓库 `vendor/` 目录（已被 `.gitignore` 排除），再把各子 skill 软链接到目标 Agent 的 skills 目录：

```bash
# 克隆源仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/obra/superpowers.git vendor/superpowers

mkdir -p ~/.opencode/skills
for skill in vendor/superpowers/skills/*; do
  ln -s "$(pwd)/$skill" ~/.opencode/skills/"$(basename "$skill")"
done
```

## Skills 列表

> 集合仓库，包含以下子 skill；“已集成”状态按本仓库当前安装情况维护。

| Skill | Description | 已集成 |
|-------|-------------|--------|
| brainstorming | You MUST use this before any creative work - creating features, building components, adding functionality, modifying behavior, or planning anything new, in software or out of it (a talk, a business, a renovation). | ✅ |
| diagnosing-superpowers | Use when a superpowers session went wrong and your human partner wants to know why — repeated work, ignored plans, stumbles, poor results, a skill that didn't fire, "it took too long", "why is it so expensive", "what is it doing" — or wants to build a bug report for the superpowers maintainers, for the current session or a past one identified by id or path, on any harness. | ✅ |
| dispatching-parallel-agents | Use when facing 2+ independent tasks that can be worked on without shared state or sequential dependencies | ✅ |
| executing-plans | Use when executing an implementation plan in the current session as the implementer yourself — your human partner chose inline execution, or no subagent tool is available | ✅ |
| finishing-a-development-branch | Use when implementation is complete, all tests pass, and you need to decide how to integrate the work | ✅ |
| receiving-code-review | Use when receiving code review feedback, before implementing suggestions, especially if feedback seems unclear or technically questionable - requires technical rigor and verification, not performative agreement or blind implementation | ✅ |
| requesting-code-review | Use when completing tasks, implementing major features, or before merging to verify work meets requirements | ✅ |
| subagent-driven-development | Use when executing implementation plans with independent tasks in the current session | ✅ |
| systematic-debugging | Use when encountering any bug, test failure, or unexpected behavior, before proposing fixes | ✅ |
| test-driven-development | Use when implementing any feature or bugfix, before writing implementation code | ✅ |
| using-git-worktrees | Use when starting feature work that needs isolation from current workspace or before executing implementation plans - ensures an isolated workspace exists via native tools or git worktree fallback | ✅ |
| using-superpowers | Use when starting any conversation - establishes how to find and use skills, requiring skill invocation before ANY response including clarifying questions | ✅ |
| verification-before-completion | Use when about to claim work is complete, fixed, or passing, before committing or creating PRs - requires running verification commands and confirming output before making any success claims; evidence before assertions always | ✅ |
| writing-plans | Use when you have a spec or requirements for a multi-step task, before touching code | ✅ |
| writing-skills | Use when creating new skills, editing existing skills, or verifying skills work before deployment | ✅ |
