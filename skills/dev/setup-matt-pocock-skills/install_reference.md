# Setup Matt Pocock Skills

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/setup-matt-pocock-skills

## 安装

mattpocock/skills 是集合仓库，需克隆到本仓库 `vendor/` 目录后软链接单个 skill（`vendor/` 已被 `.gitignore` 排除）：

```bash
# 克隆集合仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/mattpocock/skills.git vendor/mattpocock-skills

# 软链接单个 skill 到 Claude Code
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/setup-matt-pocock-skills" ~/.claude/skills/setup-matt-pocock-skills
```

## 说明

为工程类 skills 配置当前仓库，一次性写入它们共同假设的三件事：

- **Issue tracker**：issues 存在哪里（GitHub / GitLab / 本地 markdown / 其他），写入 `docs/agents/issue-tracker.md`
- **Triage 标签词汇**：五个规范角色的标签字符串，写入 `docs/agents/triage-labels.md`（仅当 `triage` skill 已安装时才有此节）
- **领域文档布局**：`GLOSSARY.md` 与 ADR 的位置和消费规则，写入 `docs/agents/domain.md`

这是**提示驱动的 skill 而非确定性脚本**：先探查仓库现状（git remote、CLAUDE.md/AGENTS.md、GLOSSARY、docs/adr、.scratch 等），逐节给出推荐答案让用户一次一句话确认，再写文件；最后把 `## Agent skills` 区块写进已有的 `CLAUDE.md` 或 `AGENTS.md`（两者都存在时编辑 `CLAUDE.md`，绝不新建另一个），已有同名区块则就地更新。

## 选型定位

**仅用户主动调用**（`disable-model-invocation: true`），入口为 `/setup-matt-pocock-skills`。每个仓库**只需跑一次**；之后可手改 `docs/agents/*.md`，只有要切换 tracker 或推倒重来才需重跑。

是 `to-spec`、`to-tickets`、`implement-spec`、`triage` 等工程类 skill 的前置配置。GitHub/GitLab tracker 需 `gh` / `glab` 可用且能在仓库内 `repo view`；本地 markdown 方案适合个人项目。
