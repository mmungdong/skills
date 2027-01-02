# Improve Codebase Architecture

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2（插件版本；上游 main 已核对 [`a4351dd`](https://github.com/mattpocock/skills/commit/a4351dd7ce7ab86cc94a183efb05abaccbae2470)，尚未发布新版本）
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

上游 [#1652](https://github.com/mattpocock/skills/pull/1652) 已从 `HTML-REPORT.md` 中移除 Mermaid 的 `securityLevel: "loose"`，采用默认严格模式，减少不必要的交互能力。旧版模板不应因此被视为已自动修复；检查 vendor 源文件确认实际版本。

## 选型定位

由用户主动调用。适合想改善架构但尚未确定从哪里开始时使用。先选定方案，再安排实现。

[返回 Matt Skills 索引](../../../github/mattpocock/skills/install_reference.md)
