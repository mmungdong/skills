# Retro

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/retro

## 安装

mattpocock/skills 是集合仓库，需克隆到本仓库 `vendor/` 目录后软链接单个 skill（`vendor/` 已被 `.gitignore` 排除）：

```bash
# 克隆集合仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/mattpocock/skills.git vendor/mattpocock-skills

# 软链接单个 skill 到 Claude Code
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/retro" ~/.claude/skills/retro
```

## 说明

Conduct a retrospective on a coding session.

对一次编码会话做复盘，但复盘对象不是"这次任务做得怎样"，而是 **Agent 的运行环境**：从导航指引、自动化检查、编码规范、全局 AGENTS.md、工具开销、无效指令（no-ops）、信息可及性七个角度，找出可改进项并按严重程度排序呈现。产出是环境改造建议（补导航指针、加 lint/CI/hook、收紧或精简 AGENTS.md），而非事后总结。

## 选型定位

**仅用户主动调用**（`disable-model-invocation: true`），模型不会自动触发。

与相邻 skill 的区别：

- `diagnosing-superpowers` — 排查**某次会话为何走偏**（重复劳动、忽略计划、skill 未触发），偏故障归因与缺陷报告。
- `retro` — 对会话做**建设性复盘**，落点是环境改进项，偏持续优化。
- `writing-for-agents` — 本 skill 第 1 步会主动调用它获取写作规范，因此安装前需确保该 skill 已集成。

典型用法：一次长会话结束后说 "retro"，或指定某个会话 ID / 会话日志路径。
