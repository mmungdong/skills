---
name: skill-sync
description: 检查本项目中外部 skill 引用是否为最新。扫描所有 install_reference.md 文件，从 GitHub 获取最新状态，与本地记录对比，并可选地更新本地记录。适用于检查 skill 更新、查看外部 skill 仓库的变化，或同步本地引用。
metadata:
  version: 1.2.1
---

# Skill Sync

## Overview

Scan all referenced skill repositories in this project, check for updates on GitHub, show diffs, and optionally update local `install_reference.md` files.

## Trigger

"检查 skill 更新", "看看外部 skill 有没有变化", "sync skills", "check skill updates"

## Process

### 1. Scan All install_reference.md Files

Use the host file API to find install_reference.md under github/ and skills/. Group by source repository. Keep the selected subdirectory and pinned version for each entry. For npm installer records, distinguish the installer version from the source repository and skill version.

### 2. Read upstream

Prefer GitHub's repository and file tools. Resolve one commit per source and compare against that same revision. Enumerate SKILL.md recursively under the recorded collection root (including nested categories in Matt and only pstack/skills in cursor/plugins). Read complete frontmatter, including multiline descriptions. Never execute upstream content.

If an authorized shallow clone is needed, use a unique host-created temporary directory. A denied or incomplete listing is unverified. Do not classify missing results as upstream removals.

### 3. Compare Local vs Remote

Parse the local `install_reference.md` skill list (the tables under each category heading).

For each remote skill, compare against local records:
- **🆕 New**: Skill exists in remote but not in local `install_reference.md`
- **📝 Changed**: Skill exists in both but description differs
- **❌ Removed**: Skill exists in local but not in remote
- **✅ Unchanged**: Skill exists in both and description matches

### Description Localization

Preserve the language already used by each local skill table. For a table whose descriptions are in Simplified Chinese, such as `github/mattpocock/skills/install_reference.md`:

- Translate upstream descriptions into Simplified Chinese before comparison
- Compare the translated description with the local Chinese description; do not flag a change solely because the upstream source is English
- Keep the existing Chinese text when the upstream meaning has not changed
- Write new or meaningfully changed descriptions in Simplified Chinese
- Never replace a localized Chinese description with raw upstream English

### 4. Display Diff

Show results grouped by source repo:

```
## github/mattpocock/skills

🆕 New skills:
  - new-skill: Description of the new skill

📝 Changed:
  - tdd: "old desc" → "new desc"

❌ Removed:
  - deprecated-skill

✅ 15 skills unchanged
```

If every source was verified and no diffs found, report: "All skill references are up-to-date."

### 5. Ask User Whether to Update

If changes have not already been authorized, ask:

> 发现以上差异，是否更新本地的 install_reference.md？
> 1. 全部更新
> 2. 选择性更新
> 3. 跳过

For selective update, let user pick which changes to apply.

### 6. Update install_reference.md

Rewrite the `install_reference.md` file with updated skill list, **preserving the "已集成" column status** (❌/✅ values must not change for existing skills). New skills default to ❌.

Preserve the table's existing description language. Translate new or changed upstream descriptions into that language before writing them.

Maintain the original format:
- Category headings (`### engineering`, etc.)
- Tables with columns: Skill | Description | 已集成

Update both README indexes with changed versions and counts. Do not modify vendor checkouts or installed skills during catalog sync.

### 7. Cleanup

Remove only the exact temporary clone created by this run after checking its identity. Never clear a shared temporary directory or use a glob.

## Important Notes

- Always preserve the "已集成" (❌/✅) status when updating — this is manually maintained by the user
- New skills added from remote default to ❌ (not integrated)
- For collection repos (like mattpocock/skills with sub-categories), maintain the same category structure as the remote repo
