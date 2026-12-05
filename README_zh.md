<div align="center">

# 🐾 Skills

**我常用、自制与维护的跨 Agent Skills 合集。**

[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](./LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Claude%20Code%20%7C%20Codex%20%7C%20DSH%20%7C%20OpenCode-7c3aed.svg)](#-安装使用)
[![Skills](https://img.shields.io/badge/Skills-14%2B-16a34a.svg)](#-已收集的-skills)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-ff69b4.svg)](https://github.com/mmungdong/skills/pulls)

[中文](./README_zh.md) · [English](./README.md)

</div>

---

## ✨ 简介

本仓库汇集了浮浮酱在 Claude Code、Codex、DeepSeek Harness 与 OpenCode 中日常使用的 Agent Skills——一部分自己编写，一部分引用自社区。每个 skill 都是自包含的，可通过软链安装到受支持 Agent 的 skills 目录。

- 🧩 **两种 skill 类型** — 自建（含 `SKILL.md` + `skill.json`）与引用（外部，仅 `install_reference.md`）
- 🔗 **软链友好** — 安装一次，处处同步
- 🛠️ **自托管工具** — 项目级 skill 用于管理仓库自身
- 🌐 **双语同步** — English & 中文 文档保持一致

---

## 📑 目录

- [目录结构](#-目录结构)
- [Skill 类型](#-skill-类型)
- [安装使用](#-安装使用)
- [项目 Skills](#-项目-skills)
- [已收集的 Skills](#-已收集的-skills)
- [协议](#-协议)

---

## 🗂 目录结构

```
skills/
├── README.md                # 当前文件
├── Agents.md                # Agent 通用规范
├── agent-config/            # 全局 Agent 规范（可软链）
├── .agents/skills/          # 仓库维护 skill
│   └── <skill-name>/
│       └── SKILL.md
├── github/                  # GitHub 来源（尚未集成）
│   └── <user>/<repo>/
│       └── install_reference.md
├── vendor/                  # 上游 skill 合集（只读）
└── skills/
    └── <category>/
        └── <skill-name>/
            ├── SKILL.md             # 自建 skill 主文件
            ├── skill.json           # 自建 skill 元数据
            ├── helpers/             # 辅助文件（可选）
            └── install_reference.md # 引用 skill 的来源说明
```

---

## 🧩 Skill 类型

### 自建 Skill（完整）

自己创建并维护的 skill，包含：

- **`SKILL.md`** *(必需)* — 含 frontmatter，定义 skill 的功能与触发时机
- **`skill.json`** *(必需)* — 由 `/create-skill-json` 生成
- **`helpers/`** *(可选)* — 辅助脚本、模板等

<details>
<summary><b>SKILL.md 格式</b></summary>

```markdown
---
name: skill-name
description: 一句话描述 skill 的用途和触发时机
metadata:
  version: 1.0.0
---

# Skill 标题

详细说明 skill 的功能、使用方式和注意事项。
```
</details>

<details>
<summary><b>skill.json 格式</b></summary>

```json
{
  "version": "1.0.0",
  "name": "category/skill-name",
  "title": "skill-name",
  "aliases": ["skill-name", "category/skill-name"]
}
```
</details>

### 引用 Skill（外部）

引用他人维护的 skill（GitHub、npm 等），不需要 `SKILL.md` 和 `skill.json`，只需：

- **`install_reference.md`** — 说明 skill 的来源和安装方式

<details>
<summary><b>install_reference.md 格式</b></summary>

```markdown
# Skill Name

- **来源**: <url>
- **类型**: git | npm | other

## 安装

安装命令...
```
</details>

---

## 📦 安装使用

```bash
# 自建 skill：选择一个 Agent 的全局 skills 目录
mkdir -p ~/.claude/skills ~/.codex/skills ~/.dsh/skills ~/.opencode/skills
ln -s "$(pwd)/skills/dev/my-skill" ~/.claude/skills/my-skill
ln -s "$(pwd)/skills/dev/my-skill" ~/.codex/skills/my-skill
ln -s "$(pwd)/skills/dev/my-skill" ~/.dsh/skills/my-skill
ln -s "$(pwd)/skills/dev/my-skill" ~/.opencode/skills/my-skill

# 引用 skill：按 install_reference.md 中的说明安装
```

> **小提示：** 软链请使用绝对路径——相对路径会在工作目录变化时失效。

---

## 🛠 项目 Skills

`.agents/skills/` 中的 skill 是维护和安装本合集的仓库级工具，Codex 与 DeepSeek Harness 都会直接发现这个共享项目目录。

| Skill | Description | Version |
|-------|-------------|---------|
| [skill-sync](.agents/skills/skill-sync/SKILL.md) | 检查外部 skill 引用是否最新，从 GitHub 获取更新并同步本地记录 | 1.2.0 |
| [skill-installer](.agents/skills/skill-installer/SKILL.md) | 检查安装状态，交互式安装 skill 到 Agent skills 目录 | 1.2.0 |
| [agent-config](.agents/skills/agent-config/SKILL.md) | 通过软链把个人全局规范安装到各 agent 全局配置；支持安装、状态检查、卸载、重装 | 1.1.0 |

---

## 📚 已收集的 Skills

### `dev`

| Skill | Description | Version |
|-------|-------------|---------|
| [superpowers](skills/dev/superpowers/install_reference.md) | 由可组合 Agent Skills 构成的规范化软件开发工作流 | 6.4.2 |
| [code-reviewer](skills/dev/code-reviewer/install_reference.md) | 综合代码审查 skill，支持 TypeScript/JavaScript/Python/Swift/Kotlin/Go，含自动分析、最佳实践检查、安全扫描和审查清单 | 1.29.6 |
| [ui-ux-pro-max](skills/dev/ui-ux-pro-max/install_reference.md) | UI/UX 设计智能，50 种风格、21 种配色、50 种字体搭配、20 种图表、9 种技术栈 | 1.29.6 |
| [gemini-frontend-design](skills/dev/gemini-frontend-design/install_reference.md) | 按 brief 设计与构建精致网站与 Web 应用——首屏版式、布局、色彩、排版、图像、文案与动效纪律 | 1.0.0 |
| [security-audit](skills/dev/security-audit/install_reference.md) | 多阶段安全审计 skill：威胁建模、攻击面枚举与独立验证，产出自验证的机器可读漏洞发现 | c1c8a8c |
| [grill-with-docs](skills/dev/grill-with-docs/install_reference.md) | 反复盘问以打磨计划或设计，过程中沉淀 ADR 和术语表等文档 | 1.3.2 |
| [ask-matt](skills/dev/ask-matt/install_reference.md) | 询问哪种 skill 或流程适合当前情境——本仓库技能的路由器 | 1.3.2 |
| [handoff](skills/dev/handoff/install_reference.md) | 将当前对话压缩成结构化交接文档，供另一个 Agent 接手继续工作 | 1.3.2 |
| [wait-what](skills/dev/wait-what/install_reference.md) | 当上一条信息未被理解时，停下来换一种方式重新说明 | 1.3.2 |
| [writing-for-agents](skills/dev/writing-for-agents/install_reference.md) | 为 Agent 编写文档，适用于 skills、AGENTS.md 与 CLAUDE.md | 1.3.2 |
| [grill-me](skills/dev/grill-me/install_reference.md) | 反复盘问以打磨计划或设计——轻量版，纯对话无文档沉淀 | 1.3.2 |
| [grilling](skills/dev/grilling/install_reference.md) | 反复盘问用户以打磨计划、决策或想法；'grill' 等触发词驱动 | 1.3.2 |
| [domain-modeling](skills/dev/domain-modeling/install_reference.md) | 构建并打磨项目领域模型——统一术语、维护 GLOSSARY.md、记录架构决策 | 1.3.2 |
| [diagnosing-bugs](skills/dev/diagnosing-bugs/install_reference.md) | 疑难 bug 与性能回归的诊断循环——先定位根因再修复 | 1.3.2 |
| [retro](skills/dev/retro/install_reference.md) | 对一次编码会话做复盘，从导航、自动化检查、编码规范等角度提出环境改进项 | 1.3.2 |
| [implement](skills/dev/implement/install_reference.md) | 按 spec 或一组 tickets 实现具体工作 | 1.3.2 |
| [implement-spec](skills/dev/implement-spec/install_reference.md) | 把 /to-spec 与 /to-tickets 的产出实现为代码——按任务图在集成分支上派子 Agent 并发实现 | 1.3.2 |
| [setup-matt-pocock-skills](skills/dev/setup-matt-pocock-skills/install_reference.md) | 为工程类 skills 配置当前仓库：issue tracker、分诊标签词汇、领域文档布局 | 1.3.2 |
| [to-spec](skills/dev/to-spec/install_reference.md) | 把当前对话综合成 spec 并发布到项目 issue tracker | 1.3.2 |
| [to-tickets](skills/dev/to-tickets/install_reference.md) | 把计划、spec 或对话拆成带阻塞边的 tracer bullet tickets | 1.3.2 |
| [tdd](skills/dev/tdd/install_reference.md) | 测试驱动开发——好测试的标准、接缝选择、反模式与红绿循环规则 | 1.3.2 |
| [yfb-write-plan](skills/dev/yfb-write-plan/SKILL.md) | 将需求转为可执行方案，并基于证据评审执行报告 | 1.0.0 |
| [yfb-execute-plan](skills/dev/yfb-execute-plan/SKILL.md) | 执行结构化方案、验证每项标准并返回带证据的反馈 | 1.0.0 |
| [dsh-orchestrator](skills/dev/dsh-orchestrator/SKILL.md) | Use when a supervisor model should direct implementation through local DeepSeek Harness (DSH), especially when DSH needs detailed instructions and the supervisor must perform checks and acceptance itself. | 1.1.0 |
| [project-map](skills/dev/project-map/SKILL.md) | 梳理项目功能流程、目录职责与逐文件函数用途，提供后续修改入口和影响范围 | 1.0.0 |
| [fix-one-by-cr-docs](skills/dev/fix-one-by-cr-docs/SKILL.md) | 按代码复审文档逐条修复问题——先核实每条结论、确认方案，再 TDD 修复并报告剩余条数 | 1.0.0 |

---

## 📄 协议

基于 [Apache License 2.0](./LICENSE) 发布。

<div align="center">

<sub>由 <a href="https://github.com/mmungdong">@mmungdong</a> 用心维护 · Skills 让猫咪呼噜呼噜 🐱</sub>

</div>
