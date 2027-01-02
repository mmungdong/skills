# Codebase Design

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/codebase-design

## 安装

参见 [Matt 集合安装说明](../../../github/mattpocock/skills/install_reference.md)。已有 vendor 仓库时跳过克隆。以下以 macOS 下的 Claude Code 为例，在仓库根目录执行，目标已存在时先核对链接。

```bash
mkdir -p ~/.claude/skills
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/codebase-design" ~/.claude/skills/codebase-design
```

## 说明

Design deep modules with small public interfaces and testable boundaries

设计深模块，明确公共接口和可测试边界。将复杂行为封装在小而稳定的接口后面。评估模块拆分时，考虑调用方需要了解多少细节、变更会波及多少位置，以及能否通过公开接口测试。

## 选型定位

支持模型按任务匹配调用。设计新接口或与 [tdd](../tdd/install_reference.md) 一起选择测试边界时使用。需要全仓扫描时用 [improve-codebase-architecture](../improve-codebase-architecture/install_reference.md)。

[返回 Matt Skills 索引](../../../github/mattpocock/skills/install_reference.md)
