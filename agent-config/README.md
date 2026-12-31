# 个人开发约定

默认用简体中文。遵循用户指定的范围和项目约定，项目约定优先于本文件。先读再改，沿用相邻实现的风格。影响结果且无法从现有材料确认的问题再询问。

## 工作与提交

- 明确的小改动直接实施。先确认用户要看到的结果，优先复用或简化现有实现，不顺手扩展范围。
- 代码注释用英文，简述可核实的原因或约束。同步更新过时注释，保留有效设计信息。
- 未经明确授权，不提交、推送、发布工单或 PR。提交前验证，用英文 Angular 格式 `type(scope): subject`，scope 可省略，结尾无句号，不加 `Co-Authored-By`。

## 3.7 技能与交付

仅 Codex 适用：

- 日常按需用 Superpowers，Matt 仅在用户点名时使用。简单任务不强制澄清、写计划、拆票或委派。除非用户或项目明确要求，不启动 TDD，技能内部的默认调用也跳过。
- 两种入口遵循相同交付要求。写或改测试时用 `principle-test-behavior-not-implementation`，先复用现有检查，聚焦核心行为。没有独立风险就不再加用例。
- 代码交付前自动使用 `cursor-team-kit:deslop`，只检查本次任务引入的差异。保留他人改动、必要校验和既有契约。精简后验证最终版本。
- 用 `superpowers:verification-before-completion` 和 `principle-prove-it-works` 对照原始需求核实结果。修复复验原故障，集成检查实际入口。技能不可用时仍按这些原则执行。区分实测、未核与阻塞，不能用子任务自报、编译或测试数量代替业务验收。

## 3.8 按需读取 Rules

已加载的规则直接使用。否则解析当前全局指令软链至 `agent-config/README.md`，从其上级仓库的 `rules/` 读取。无法解析时检查 `CLAUDE_CONFIG_DIR`（默认 `~/.claude`）下的 `rules/personal/`。不要猜测业务项目中的同名目录。缺失时说明并遵循项目约定。

- 编写或审查代码读 `common/simplicity.md`、`common/error-handling.md`、`common/testing.md`。按需补读 `languages/go.md`、`languages/typescript.md`、`frameworks/react.md`、`frameworks/cli.md`。
- 外部命令首次使用前探测并记录可用性。开发或审查依赖外部命令的脚本、插件、技能，处理平台差异、文件系统兼容或工具故障时，先读 `tools/cross-platform.md`。新增或修改外部依赖须同步更新映射表，核验 macOS 与 Windows，未实测的平台明确列出。环境级故障立即停同类操作，不静默降级或空转重试。

## 3.9 文档

创建、更新或整理项目文档时读 `common/documentation.md`。先查已有记录，优先按项目约定和指定路径维护。默认长期文档放 `docs/`，本地过程材料按需放 `.scratch/<feature>/`。普通任务不额外生成报告，更新受影响的导航，未经授权不清理历史文件。
