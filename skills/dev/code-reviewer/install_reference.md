# Code Reviewer

- **来源**: https://www.npmjs.com/package/claude-code-templates
- **类型**: npm
- **版本**: 2.0.0（skill）
- **安装器**: [claude-code-templates 1.35.0](https://www.npmjs.com/package/claude-code-templates/v/1.35.0)
- **路径**: cli-tool/components/skills/development/code-reviewer

## 安装

**方式一：官方 npm 安装器**

```bash
npx claude-code-templates@latest --skill development/code-reviewer
```

**方式二：vendor 回退（npm 安装器遇 GitHub API 限流时使用）**

`npx` 安装器依赖 GitHub API 匿名调用，易触发 403 限流。回退方案：克隆上游源仓库到本仓库 `vendor/`（已被 `.gitignore` 排除）后软链接，绕过 API：

```bash
# 克隆源仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/davila7/claude-code-templates.git vendor/claude-code-templates

# 软链接 skill 到 Claude Code
ln -s "$(pwd)/vendor/claude-code-templates/cli-tool/components/skills/development/code-reviewer" ~/.claude/skills/code-reviewer
```

## 说明

审查 PR、分支、提交或本地改动，结合上下文核实问题，按严重程度列出触发场景和修复建议。适用于各种编程语言，重点检查正确性、安全性、数据丢失、并发、调用方兼容性和测试遗漏，区分已确认和待验证的问题。
