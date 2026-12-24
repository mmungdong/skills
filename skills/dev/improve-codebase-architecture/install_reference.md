# Improve Codebase Architecture

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/improve-codebase-architecture

## 安装

参见 [Matt 集合安装说明](../../../github/mattpocock/skills/install_reference.md)。已有 vendor 仓库时跳过克隆。以下以 macOS 下的 Claude Code 为例，在仓库根目录执行，目标已存在时先核对链接。

```bash
mkdir -p ~/.claude/skills
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/improve-codebase-architecture" ~/.claude/skills/improve-codebase-architecture
```

## 说明

Find refactoring opportunities, present an HTML report and explore a selected design

扫描重构机会，生成 HTML 报告并深入讨论选定方案。结合领域模型和 [codebase-design](../codebase-design/install_reference.md) 分析模块间的依赖，展示候选改进的收益和代价。选定候选项后，调用 grilling 和 domain-modeling 澄清约束、接口和测试。

## 选型定位

由用户主动调用。适合想改善架构但尚未确定从哪里开始时使用。先选定方案，再安排实现。

[返回 Matt 编码工作流](../../../docs/matt-workflow.md)
