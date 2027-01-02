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

支持模型按任务匹配调用。适合实现后的验收。与 [code-reviewer](../code-reviewer/install_reference.md) 分工使用，后者更关注具体缺陷和触发场景。

[返回 Matt Skills 索引](../../../github/mattpocock/skills/install_reference.md)
