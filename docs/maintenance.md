# 仓库维护指南

先确认用户要维护仓库内容、调整本机安装，还是两者都做。查看当前分支、工作区差异和目标文件历史。已链接的全局指令、规则和技能随源文件即时变化，切换分支也会影响它们。修改共享规则前确认涉及哪些宿主。

## 从哪里改

| 用户要改什么 | 先看哪里 | 同步检查 |
|---|---|---|
| 只约束本仓库 | [AGENTS.md](../AGENTS.md) | [CLAUDE.md](../CLAUDE.md) 引用的文件名大小写 |
| 全局偏好、Codex 触发条件 | [agent-config/README.md](../agent-config/README.md) | 保持入口简短，宿主差异写清适用范围 |
| 编码、测试、语言、框架 | [Rules 索引](../README_zh.md) | 通用规则与专项规则有无矛盾 |
| 命令依赖、平台与文件系统 | [跨平台规则](../rules/tools/cross-platform.md) | 更新工具映射、失败处理、两平台实测范围 |
| 新增、升级、移除技能 | `skills/<分类>/<名称>/`、`github/<作者>/<仓库>/` | 两份 README、来源版本、集合清单和宿主链接 |
| 仅本仓库使用的维护工具 | `.agents/skills/` | 避免与全局同名。仓库维护工具不计入个人技能总数 |
| 安装、宿主隔离、回滚 | [INSTALL.md](../INSTALL.md) | Codex 技能独立维护，Magpie 保留 codex 排除项 |
| 用法与长期决定 | [文档导航](README.md)、[日常开发与交付](development-workflow.md) | 更新原位置，历史变化用 Git 追溯 |

## 收录与清理

1. 先查同名、同用途条目及真实调用入口。检查上游来源、版本、许可、附带脚本、外部访问和自动触发条件。已有规则能表达的原则写回 Rules。用途重叠或来源不清时列为候选，说明影响，先保留现有内容。
2. 引用技能仅存 `install_reference.md`。记录版本或提交、上游相对路径、安装范围。集合列全子项、描述和 ✅/❌，共用索引可链接到同一份清单。自建技能同步 `SKILL.md` 和 `skill.json` 版本。第三方检出留在忽略的 `vendor/` 下。
3. 更新 [README.md](../README.md) 与 [README_zh.md](../README_zh.md) 的分类、链接、说明、版本、来源统计和徽标。总数按个人技能目录计，集合按收录条目计。✅ 表示仓库选择，当前机器是否启用另查宿主。
4. 移除前查引用、链接和其他宿主。只按授权范围解除链接或删除条目。保留可回退的旧目标。不要提交用户配置、原始提示、临时备份或下载的第三方目录。

## Codex 补丁

| 来源 | 版本依据 | 本地差异 |
|---|---|---|
| [Superpowers](../skills/dev/superpowers/install_reference.md#codex) | 7.1.0 · `522986d` | [专用补丁](../patches/superpowers-codex.patch) 限制重复防御和测试，保留手动 TDD |
| [Matt](../github/mattpocock/skills/install_reference.md) | 1.3.2 · `a4351dd` | [专用补丁](../patches/matt-codex.patch) 调整 implement 和 implement-spec，统一交付要求 |
| [pstack](../skills/dev/pstack/install_reference.md) 与 [Deslop](../skills/dev/deslop/install_reference.md) | cursor/plugins · `6806285` | 用同一份上游检出，按 [Codex 选择表](../INSTALL.md#codex) 区分副本和直链 |

先核对 Git、来源提交和工作区，macOS 用 Git，Windows 用 Git for Windows。Superpowers 按上表链接操作。首次创建 Matt 专用工作树时从本仓库根目录逐条执行，任一步失败先保留原入口。

```sh
git -C vendor/mattpocock-skills worktree add --detach ../codex/mattpocock-skills a4351dd7ce7ab86cc94a183efb05abaccbae2470
git -C vendor/codex/mattpocock-skills apply --check ../../../patches/matt-codex.patch
git -C vendor/codex/mattpocock-skills apply ../../../patches/matt-codex.patch
```

只把 Codex 的 `implement` 和 `implement-spec` 链到专用工作树的 `skills/engineering/` 对应目录。保留上游的手动调用策略。已有工作树用 `git apply --reverse --check` 对相应补丁检查，避免重复应用。

升级在新工作树核对上游差异，先删掉上游已经解决的补丁。保留许可和新增的调用策略文件。确认干净上游能正向应用，专用工作树能反向检查，才切换相应入口。不要覆盖其他宿主使用的原版。

## 怎么知道已经生效

- **仓库**。检查 `git diff --check`、变更涉及的链接和索引。查某处上次改到哪里用 `git log -5 -- <路径>`。授权提交后再核对分支与远端提交。
- **注册**。按 [INSTALL.md](../INSTALL.md#codex) 核对链接实际目标、覆盖文件和 Magpie 分发。用 Codex app-server 的 `skills/list` 强制刷新，检查错误、启用状态和来源。手动技能也应在这里。
- **默认可见**。在仓库外的空目录用 `codex debug prompt-input "修复保存后重复显示并验证"` 检查普通请求。在本仓库再核对维护入口。只保留检查结论。确认 Deslop、两条 pstack 原则和 Superpowers 交付检查可见，Matt 与 TDD 未进入默认技能列表，跨平台正文按需读取。
- **行为**。涉及调用策略时，用有已知问题的小任务观察是否核实了原故障、保留必要边界、避免重复测试。若只核对了注册和输入，明确说明尚未观察独立会话中的执行。
