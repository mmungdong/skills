---
name: repo-skill-installer
description: 检查本项目中所有 skill 的安装状态并支持交互式安装。扫描 skills/<category>/ 下的可安装 skill，检查各 Agent 中已安装的情况，并通过创建符号链接或执行安装命令完成安装。适用于查看 skill 状态、安装 skill 或管理本地 skill 安装。
metadata:
  version: 1.3.0
---

# Repository Skill Installer

## Overview

Check installation status of all skills in this project and support interactive installation. Only manages skill directories under `skills/<category>/` — `github/` is not installable.

## Trigger

"看看 skill 安装状态", "安装 skill", "check skill status", "install skills"

## Agent Skills Directories

| Agent | Global | Project |
|-------|--------|---------|
| Claude Code | `~/.claude/skills/` | `<project>/.claude/skills/` |
| Codex | `~/.codex/skills/` | `<project>/.agents/skills/` |
| DeepSeek Harness | `~/.dsh/skills/` | `<project>/.dsh/skills/` or shared `<project>/.agents/skills/` |
| OpenCode | `~/.opencode/skills/` | `<project>/.opencode/skills/` |
| Other | Ask user for custom path | Ask user for custom path |

Honor CLAUDE_CONFIG_DIR, CODEX_HOME and DSH_HOME when set. Verify the actual host roots before changing anything.

## Third-Party Repo Directory

Keep external source checkouts under **`vendor/`**. Use absolute links for unmodified skills and host-local copies for Codex invocation overrides.

- Directory: `<this-repo>/vendor/`
- Git-ignored via `.gitignore` (`/vendor/`) — never committed
- One subdirectory per source repo, e.g. `vendor/mattpocock-skills/`, `vendor/claude-code-templates/`
- Symlinks always point into `vendor/`, never into `~/` or other scattered locations

## Process

Read [INSTALL.md](../../../INSTALL.md) first. For Codex follow its independent installation policy, including manual Matt skills and automatic verification. Never hand skills to Magpie. Inspect shared ~/.agents/skills as well. Expand collections into the selected child directories. Resolve the actual SKILL.md name, not the collection folder. Use the host file API or platform equivalents in INSTALL.md. Ask only for missing choices.

### Phase 1: Check Installation Status

#### 1. Scan Installable Skills

Enumerate directories immediately below each skills/<category> with the host file API. Skip documentation and generated output.

For each skill directory, determine its type:
- **Custom skill**: has `SKILL.md` → will be installed via symlink
- **Referenced skill**: has `install_reference.md` → will be installed per its instructions
- **Other directory**: has neither file → ignore it

#### 2. Check Status Per Agent

For each skill, check each Agent's skills directories:

Inspect the requested roots and shared locations with a link-aware file API. Report inaccessible paths separately from missing entries. A readable SKILL.md must declare the expected name. Never execute unreviewed source material during inspection.

For DeepSeek Harness project skills, `.dsh/skills` has higher discovery priority than `.agents/skills`. Default to `.agents/skills` for a skill shared with other compatible agents; use `.dsh/skills` only when the installation is intentionally DSH-specific. Report both locations separately during status checks.

**Status determination (priority order, evaluated separately for each requested scope):**
1. Symlink exists pointing to this repo's skill directory → ✅ 已安装（来自本仓库）
2. Valid symlink exists pointing elsewhere → ✅ 已安装（其他来源）
3. Same-name directory with readable matching SKILL.md → installed copy. Otherwise report a conflict, including unreadable or mismatched links.
4. Broken symlink exists → ⚠️ 损坏链接（安装前询问是否替换）
5. No filesystem entry exists → ❌ 未安装

A project-level installation does not satisfy a global installation request, and vice versa. Determine “missing” only from the target scope requested by the user.

#### 3. Display Status Table

Group by category, show status for each Agent:

```
### dev

| Skill | Description | Claude Code | Codex | DeepSeek Harness | OpenCode |
|-------|-------------|-------------|-------|------------------|----------|
| superpowers | Practical development workflow skills | ✅ 全局 | ✅ 全局 | ✅ 全局 | ❌ |
| my-skill | My custom skill | ✅ 项目:~/foo | ❌ | ✅ 项目 | ✅ 全局(其他来源) |
```

### Phase 2: Install Skills

#### 1. Ask What to Install

If the user did not select skills, show the inventory and ask:

> 要安装哪些 skill？
> 1. 全部安装
> 2. 部分安装（请列出要安装的 skill）

#### 2. For Each Skill, Ask Installation Parameters

Resolve the following once per batch. Ask only about missing information:

**a) 安装范围？**
- 全局 (global)
- 项目级 (project)

**b) 如果项目级，项目路径？**
> 请输入项目绝对路径：

**c) 安装到哪个 Agent？**
- Claude Code
- Codex
- DeepSeek Harness
- OpenCode
- 其他（请输入 skills 目录路径）

For a DeepSeek Harness project-level install, ask whether the skill is shared (`<project>/.agents/skills`, recommended) or DSH-only (`<project>/.dsh/skills`).

#### 3. Scan & Deduplicate Source Repos (Batch Clone Plan)

**Before cloning anything**, scan all selected skills' `install_reference.md` and build a deduplicated list of source repos to clone. This avoids re-cloning the same collection repo (e.g. `mattpocock/skills`) once per skill.

For each selected referenced skill, extract from its `install_reference.md`:
- `<source-url>` — the git remote (e.g. `https://github.com/mattpocock/skills.git`)
- `<source-repo-name>` — short name for the `vendor/` subdirectory (e.g. `mattpocock-skills`)
- `<path-to-skill-inside-repo>` — subdirectory within the source repo holding this skill

Group skills by `<source-url>` and build the clone plan table:

```
| source-url                         | vendor dir          | skills covered                          | already cloned? |
|------------------------------------|---------------------|-----------------------------------------|-----------------|
| https://github.com/mattpocock/skills.git | vendor/mattpocock-skills | grill-me, grilling, domain-modeling | yes / no        |
| https://github.com/davila7/claude-code-templates.git | vendor/claude-code-templates | ui-ux-pro-max | yes / no |
```

Inspect each checkout before reuse. Verify the upstream repository, revision, working tree and selected paths. Never pull or switch a checkout shared by other agents as a side effect of installation. When a pinned revision differs, report it and use a separate checkout if authorized. Clone missing sources once per repository using the verified source URL.

#### 4. Execute Installation

For each selected child, inspect the full skill and any helpers it calls. Match its name, source and release to the approved entry. Follow INSTALL.md for backup, link creation, Codex policy overrides and rollback. Do not link an index, collection root or reference document. Do not run a third-party installer merely because its command appears in a reference.

#### 5. Verify and Refresh

Verify the resolved destination, name, invocation policy and actual host discovery separately. For Codex follow INSTALL.md. Report the updated table, conflicts, backup paths and checks not performed. Keep prompt contents private.
