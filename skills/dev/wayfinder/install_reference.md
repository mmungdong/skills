# Wayfinder

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/wayfinder

## 安装

参见 [Matt 集合安装说明](../../../github/mattpocock/skills/install_reference.md)。已有 vendor 仓库时跳过克隆。以下以 macOS 下的 Claude Code 为例，在仓库根目录执行，目标已存在时先核对链接。

```bash
mkdir -p ~/.claude/skills
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/wayfinder" ~/.claude/skills/wayfinder
```

## 说明

Map large projects into linked decision tickets and resolve them across sessions

将大型项目的待决问题整理为有依赖关系的决策工单，跨会话逐项解决。先记录目标、已有决定、未知项和范围，再按依赖关系安排调研、原型或访谈。每次解决一个关键问题，将结论写回决策地图。

## 选型定位

由用户主动调用。先按 [setup-matt-pocock-skills](../setup-matt-pocock-skills/install_reference.md) 确定工单位置。调研类工单依赖尚未收录的 research。方向明确后再用 [to-tickets](../to-tickets/install_reference.md) 拆实现工单。

[返回 Matt Skills 索引](../../../github/mattpocock/skills/install_reference.md)
