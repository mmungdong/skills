# Security Audit

- **来源**: https://github.com/cloudflare/security-audit-skill
- **类型**: git
- **版本**: ff8913c (main, 2026-12-17)
- **路径**: skills/security-audit

## 安装

仓库只托管这一个 skill，但仍按本仓库约定克隆到 `vendor/` 后软链接（`vendor/` 已被 `.gitignore` 排除）：

```bash
# 克隆源仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/cloudflare/security-audit-skill.git vendor/cloudflare-security-audit-skill

# 软链接 skill 到 Claude Code
ln -s "$(pwd)/vendor/cloudflare-security-audit-skill/skills/security-audit" ~/.claude/skills/security-audit
```

## 说明

用于解答安全问题、审查单次变更或进行专项安全审计。日常 PR 可使用变更审查流程。完整审计适用于明确要求全面审查或交付审计报告的任务。

## 依赖

报告和覆盖记录的校验脚本 `validate-findings.cjs`、`validate-coverage-ledger.cjs` 需要 Node.js。
