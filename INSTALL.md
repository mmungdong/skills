# 给 Agent 的开发脚手架安装指南

在本仓库根目录把下面这句话发给 Agent，按需要改动宿主名称。

> 请按 INSTALL.md 给 Claude Code 安装个人开发脚手架。先查现状，只补缺失项，保留已有配置。完成后列出实际链接、冲突、未验证项和回滚方法。

只检查时说“按 INSTALL.md 检查 Claude Code、Codex 和 DSH 的脚手架，不修改文件”。需要 Matt 原版子技能时另外指定名称或“安装已收录的 Matt 子技能”。

## 1. 核实范围和来源

默认基础包包含全局指令、8 份个人规则（含[文档管理](rules/common/documentation.md)）和 [matt-workflow](skills/dev/matt-workflow/SKILL.md)。这些配置影响当前用户的多个项目。只操作用户指定的宿主，未指定且无法从上下文判断时先确认。检查模式全程只读。

- 使用当前仓库的真实绝对路径作为源目录。新机器先将 [仓库](https://github.com/mmungdong/skills) 放到长期保留的本地目录。已有副本先查分支与本地修改，不强制更新。缺少下表源文件时报告版本或检出问题，不能创建空链接。
- 先读 [全局指令](agent-config/README.md)、规则和待装技能。只使用可信来源。无需安装运行时或下载整个第三方集合即可使用基础包。
- 记录系统、宿主配置根目录、源路径和链接能力。优先用宿主文件接口。使用命令前先检查可用性，在临时目录验证可创建、读回和移除文件软链及目录软链。Windows 显式使用 UTF-8。区分命令缺失、执行失败和探测失败。
- 核对配置根目录是否被环境变量重定向。检查 Codex 的 `AGENTS.override.md`，若存在则提示全局指令可能被覆盖，保留原文件。

## 2. 建立链接

每行左侧为仓库内源，右侧为宿主配置根下的目标。Claude Code 用 `CLAUDE_CONFIG_DIR` 或默认 `~/.claude`，Codex 用 `CODEX_HOME` 或 `~/.codex`，DSH 用 `DSH_HOME` 或 `~/.dsh`。

| 源 | Claude Code | Codex | DSH |
|---|---|---|---|
| `agent-config/README.md` | `CLAUDE.md` | `AGENTS.md` | `AGENTS.md` |
| `rules/` | `rules/personal` | 按全局指令 3.8 读取 | 按全局指令 3.8 读取 |
| `skills/dev/matt-workflow/` | `skills/matt-workflow` | `skills/matt-workflow` | `skills/matt-workflow` |

Claude Code 使用 [个人 Rules](https://code.claude.com/docs/en/memory#user-level-rules)。只链接个人子目录，保留其他规则。Codex 和 DSH 从全局指令的真实源路径定位同一份规则，不改动 Codex 的命令权限文件。仅安装 Codex 或 DSH 时无需安装 Claude Code。OpenCode 如需接入，先按全局指令第 1 节核实其配置和现有技能管理方式，避免重复安装。

对每个目标依次处理，先检查父目录是否指向其他受管目录。

1. 目标含断链也要检查。已指向同一源且可读就跳过，保留 Magpie 等管理的间接链接。
2. 普通文件、其他来源的链接、同名目录和断链都列为冲突。默认跳过，继续独立项。仅在用户同意替换后将原对象移至同目录唯一备份名，记录原路径与备份路径。保留原有自定义指令，未经许可不要写回共享仓库。
3. 目标缺失时创建父目录，使用源的绝对路径创建符号链接。macOS 可用 `ln -s "$source" "$target"`，Windows PowerShell 可用 `New-Item -ItemType SymbolicLink -Path $target -Target $source`。禁止强制覆盖。Windows 缺少链接权限时停止同类操作，提示检查开发者模式或由具备权限的账户安装。不要自行提权或改成复制。
4. 每项建好立即读回，失败时只撤销本次创建且仍指向预期源的链接，恢复该项备份。遇到环境级失败停止同类操作，报告已完成项和恢复方法。

Go 规则的[示例](examples/go-review/README.md)随仓库保留。解析规则软链后检查仓库根目录下的 `examples/go-review/go.mod` 可读。无需将示例复制到业务项目或全局 Rules，也无需启动服务。

## 3. 可选安装 Matt 原版技能

用户明确选择后，从 [Matt 索引](github/mattpocock/skills/install_reference.md) 读取已收录的 ✅ 条目，按每项 `skills/dev/<名称>/install_reference.md` 中的来源与路径定位上游目录。需要时只克隆一次到 `vendor/mattpocock-skills`，核实来源、版本与实际 SKILL.md 的 name。按上表相同的冲突处理方式，把包含 SKILL.md 的完整目录链接到所选宿主的 `skills/<名称>`。不要链接引用文档、整个集合或所有 ❌ 条目。遇到同名内置命令时核实实际加载来源。

基础工作流可独立运行。工单系统和领域文档属于具体项目，另有授权时再运行 setup-matt-pocock-skills。不要在安装阶段创建业务工单、提交或推送。

## 4. 验收和回滚

- 逐个解析目标，确认全局指令包含 3.7、3.8 和 3.9，工作流 SKILL.md 的 name 为 matt-workflow，规则可读且来自同一个仓库。重新执行检查应无重复链接。不要在用户目录输出密钥或配置全文。
- 新会话中用只读任务验证。检查一个 Go 文件应涉及 Go 和通用规则，检查 React 的 TSX 应涉及 TypeScript 和 React。要求“只审查，不修改”时应保持只读。Claude Code 可用 `/memory` 辅助检查加载来源。将实际会话结果与文件检查分开报告。
- 报告每个宿主的新增、复用、冲突、备份、未验证项。更新时复核源变化，正确链接不重建。卸载时仅解除经核实属于本次安装的链接，保留仓库源文件、其他规则和原有链接。原路径腾空后恢复对应备份。若目标已被更换，停止该项并报告。
