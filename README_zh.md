<div align="center">

# 🐾 Skills

**个人开发脚手架，统一管理 Agent 指令、编码规则和技能。**

[让 Agent 安装开发脚手架](INSTALL.md)

[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](./LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Claude%20Code%20%7C%20Codex%20%7C%20DSH%20%7C%20OpenCode-7c3aed.svg)](#-安装使用)
[![Skills](https://img.shields.io/badge/Skills-29-16a34a.svg)](#-已收集的-skills)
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
- [编码规则](#编码规则)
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
├── AGENTS.md                # Agent 通用规范
├── agent-config/            # 全局 Agent 规范（可软链）
├── docs/                    # 开发与维护指南
├── patches/                 # Codex 专用上游补丁
├── examples/go-review/      # 可运行的 Go 服务示例
├── rules/                   # 通用、语言和框架规则
├── .agents/skills/          # 仓库维护 skill
│   └── <skill-name>/
│       ├── SKILL.md
│       └── skill.json
├── github/                  # 上游集合与集成记录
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

## 编码规则

[文档导航](docs/README.md) · [文档管理规则](rules/common/documentation.md)

[日常开发与交付](docs/development-workflow.md) · [仓库维护指南](docs/maintenance.md) · [跨平台工具](rules/tools/cross-platform.md)

[全局指令](agent-config/README.md) 定义通用编码规范。Claude Code 从个人 Rules 目录加载下列规则，Codex 和 DSH 按全局指令读取同一份源文件。

- 通用规则包括 [简洁性](rules/common/simplicity.md)、[错误与边界校验](rules/common/error-handling.md)、[行为验证](rules/common/testing.md)。
- [Codex 的 Superpowers 调整](skills/dev/superpowers/install_reference.md#codex)按实际风险校验，优先复用能覆盖核心行为的测试。
- 按改动选用 [Go](rules/languages/go.md)、[TypeScript](rules/languages/typescript.md)、[React](rules/frameworks/react.md) 和 [CLI](rules/frameworks/cli.md)。
- [Go 规则来源与工程示例](docs/go-style-sources.md) 记录 OneX 源码路径、Harness 规范和适用范围。
- [Go 可运行示例](examples/go-review/README.md) 用取消审核任务展示 HTTP、状态转换与并发写入。
- [面向人和 Agent 的 CLI 示例与飞书源码依据](docs/cli-design.md)
- [CRWU 项目先例](docs/coding-examples-crwu.md) 仅供查阅。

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

[Codex 独立管理与验收](INSTALL.md#codex) · 日常使用 Superpowers，Matt 手动调用，Deslop 精简改动，pstack 核实交付。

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
| [skill-sync](.agents/skills/skill-sync/SKILL.md) | 检查外部 skill 引用是否最新，从 GitHub 获取更新并同步本地记录 | 1.2.1 |
| [repo-skill-installer](.agents/skills/repo-skill-installer/SKILL.md) | 检查安装状态，交互式安装 skill 到 Agent skills 目录 | 1.3.0 |
| [agent-config](.agents/skills/agent-config/SKILL.md) | 通过软链把个人全局规范安装到各 agent 全局配置；支持安装、状态检查、卸载、重装 | 1.1.1 |

---

## 📚 已收集的 Skills

### 外部来源

| 来源 | 已收录 / 总数 | 版本 |
|-------|-------------|---------|
| [mattpocock/skills](github/mattpocock/skills/install_reference.md) | 21 / 39 | 1.3.2 ([`a4351dd`](https://github.com/mattpocock/skills/commit/a4351dd7ce7ab86cc94a183efb05abaccbae2470) / main) |
| [cursor/plugins · cursor-team-kit](skills/dev/deslop/install_reference.md) | 1 / 18 | 1.2.0 |
| [cursor/plugins · pstack](skills/dev/pstack/install_reference.md) | 3 / 60 | 0.15.51 |
| [obra/superpowers](skills/dev/superpowers/install_reference.md) | 15 / 15 | 7.1.0 |
| [cloudflare/security-audit-skill](skills/dev/security-audit/install_reference.md) | 1 / 1 | ff8913c |

上表记录集合、安装器或仓库提交版本。下表优先使用单个 skill 的版本。Matt 的 main 提交链接表示已核对的上游源码，不代表发布新版本或已验证本机安装。

### `dev`

| Skill | Description | Version |
|-------|-------------|---------|
| [superpowers](skills/dev/superpowers/install_reference.md) | 由可组合 Agent Skills 构成的规范化软件开发工作流 | 7.1.0 |
| [deslop](skills/dev/deslop/install_reference.md) | 清理本次改动中多余的防御分支、注释、类型绕过和嵌套，沿用周围代码风格。 | 1.2.0 |
| [pstack](skills/dev/pstack/install_reference.md) | 验证实际交付物、从用户可见行为设计测试，并按需将重复错误转化为工程约束。 | 0.15.51 |
| [ui-ux-pro-max](skills/dev/ui-ux-pro-max/install_reference.md) | UI/UX 设计智能，50 种风格、21 种配色、50 种字体搭配、20 种图表、9 种技术栈 | 1.35.0 |
| [security-audit](skills/dev/security-audit/install_reference.md) | 多阶段安全审计 skill：威胁建模、攻击面枚举与独立验证，产出自验证的机器可读漏洞发现 | ff8913c |
| [grill-with-docs](skills/dev/grill-with-docs/install_reference.md) | 反复盘问以打磨计划或设计，过程中沉淀 ADR 和术语表等文档 | 1.3.2 |
| [ask-matt](skills/dev/ask-matt/install_reference.md) | 询问哪种 skill 或流程适合当前情境——本仓库技能的路由器 | 1.3.2 |
| [code-review](skills/dev/code-review/install_reference.md) | 从指定基线审查改动，分别核对仓库规范和原始需求 | 1.3.2 |
| [codebase-design](skills/dev/codebase-design/install_reference.md) | 设计深模块，明确公共接口和可测试边界 | 1.3.2 |
| [improve-codebase-architecture](skills/dev/improve-codebase-architecture/install_reference.md) | 扫描重构机会，生成 HTML 报告（Mermaid 默认严格模式）并深入讨论选定方案 | 1.3.2 |
| [prototype](skills/dev/prototype/install_reference.md) | 用一次性原型验证状态逻辑或界面设计 | 1.3.2 |
| [wayfinder](skills/dev/wayfinder/install_reference.md) | 将大型项目的待决问题整理为有依赖关系的决策工单，跨会话逐项解决 | 1.3.2 |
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
| [dsh-orchestrator](skills/dev/dsh-orchestrator/SKILL.md) | Use when a supervisor model should direct implementation through local DeepSeek Harness (DSH), especially when DSH needs detailed instructions and the supervisor must perform checks and acceptance itself. | 1.1.0 |
| [project-map](skills/dev/project-map/SKILL.md) | 梳理项目功能流程、目录职责与逐文件函数用途，提供后续修改入口和影响范围 | 1.1.0 |
| [fix-one-by-cr-docs](skills/dev/fix-one-by-cr-docs/SKILL.md) | 按复审文档逐条核实问题，确认方案后修复，复验受影响的行为并报告剩余条数 | 1.5.0 |

---

## 📄 协议

基于 [Apache License 2.0](./LICENSE) 发布。

<div align="center">

<sub>由 <a href="https://github.com/mmungdong">@mmungdong</a> 用心维护 · Skills 让猫咪呼噜呼噜 🐱</sub>

</div>
