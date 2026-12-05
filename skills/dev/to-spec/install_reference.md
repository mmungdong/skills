# To Spec

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/to-spec

## 安装

mattpocock/skills 是集合仓库，需克隆到本仓库 `vendor/` 目录后软链接单个 skill（`vendor/` 已被 `.gitignore` 排除）：

```bash
# 克隆集合仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/mattpocock/skills.git vendor/mattpocock-skills

# 软链接单个 skill 到 Claude Code
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/to-spec" ~/.claude/skills/to-spec
```

## 说明

把当前对话综合成一份 spec 并发布到项目 issue tracker——**不再访谈用户**，只整理已经讨论过的内容。

流程：探索代码库（用项目术语表、遵守 ADR）→ 先列出打算测试的接缝（seam）并与用户核对，优先复用既有接缝、尽量取最高层、接缝越少越好（理想是一个）→ 按模板写 spec 并发布，打 `ready-for-agent` 标签。

spec 模板包含：Problem Statement、Solution、**极长的编号 user stories**（`As a <actor>, I want a <feature>, so that <benefit>`）、Implementation Decisions、Testing Decisions、Out of Scope、Further Notes。不写具体文件路径与代码片段，例外是原型中承载关键决策的片段。

## 选型定位

**仅用户主动调用**（`disable-model-invocation: true`），入口为 `/to-spec`。

与相邻 skill 的关系：

- `to-tickets` — 下游：把 spec 拆成带阻塞边的 tracer bullet tickets。
- `writing-plans`（superpowers）— 产出的是执行计划文档；`to-spec` 产出的是发布到 issue tracker、面向后续 Agent 实现的需求文档。
- `brainstorming` / `grilling` — 在 `to-spec` 之前把问题问清楚；`to-spec` 本身刻意不提问。

依赖：需先运行 `/setup-matt-pocock-skills` 配好 issue tracker 与分诊标签词汇。
