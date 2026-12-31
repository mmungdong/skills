# Code Review

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/code-review

## 安装

参见 [Matt 集合安装说明](../../../github/mattpocock/skills/install_reference.md)。已有 vendor 仓库时跳过克隆。以下以 macOS 下的 Claude Code 为例，在仓库根目录执行，目标已存在时先核对链接。

```bash
mkdir -p ~/.claude/skills
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/code-review" ~/.claude/skills/code-review
```

## 说明

Review changes against both repository standards and the originating spec

从指定基线审查改动，分别核对仓库规范和原始需求。给出比较基线和需求来源。上游安排两个子 Agent 并行检查，分别列出规范偏差和需求遗漏。若宿主无法并行，可在同一会话分两轮核对，并说明实际审查方式。

## 选型定位

上游支持模型按任务匹配调用。个人 Codex 安装按 [Matt 手动调用策略](../../../INSTALL.md#codex) 处理。审查时说明具体触发场景，区分已复现缺陷和未验证风险。

[返回 Matt 技能索引](../../../github/mattpocock/skills/install_reference.md)
