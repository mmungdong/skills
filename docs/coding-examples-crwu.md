# 项目先例与适用范围

以下路径均相对各自仓库根目录。提交号用于定位取样时的代码，实际修改先核对当前分支的 AGENTS.md、测试与构建入口。迁移到其他项目时，只取适用的设计原则。

## crwu · main · 3a3510a

- **一个字段贯穿多层。** 提交 `f78cf40` 同时涉及 handler、路由清单、可见性、前端 mock 和浏览器测试。对照 `internal/task/report_serial.go` 与 `web/src/lib/reportSerial.ts`，两端都去首尾空白、拒绝内部空白、允许清空。上限 64 个 Unicode 码点，Go 用 `utf8.RuneCountInString`，JS 用 `Array.from(value).length`。建议补测 64 和 65 个非 BMP 字符，能识别误用 JS 字符串长度的回归。
- **按角色分配责任。** `internal/api/handler/task.go` 定义消费方接口并传递请求上下文。`internal/task/service.go` 的余额错误带金额且能匹配原错误类别。`web/src/lib/taskFailure.ts` 把稳定原因转成用户下一步操作。提交 `db6b5c4` 同时修改资源解析、详情页和两端测试。
- **浏览器行为由入口决定。** `web/src/pages/Tasks.tsx` 用 hash 表示新建面板，历史状态决定关闭时后退还是替换。页面组合任务组件，样式作用域见 `web/src/lib/scopedCss.ts`。
- **服务启动器有自己的惯例。** `cmd/crwu-admin/app/server.go` 使用 OneXStack 装配选项与运行函数。面向 Agent 的命令目录不适用于这里。

本项目的 Go 规范索引在 `.claude/skills/harness-conventions.md`。静态检查见 `.golangci.yaml` 和 `web/eslint.config.js`。路由契约见 `internal/contract/routes_test.go`，迁移见 `deploy/mysql/README.md`。

按范围选择仓库已有验证入口。直接运行 Go 测试需设置环境变量 `GOLANG_PROTOBUF_REGISTRATION_CONFLICT=warn`。`make test` 为短测，`make verify` 需要两套测试 DSN。Web 在 `web/` 运行 `npm run lint`、`npm run typecheck`、`npm test`、`npm run build`，构建后运行 `npm run check:no-mock`。

## crwu-ai · 本地 origin/main · 51a286f

- **人和 Agent 共用命令定义。** `internal/transport/cli/cli.go` 从 Cobra 树收集叶子命令，`crwu scheme` 返回版本与命令数组。每条有 name、description、usage 和 examples。测试见同目录 `cli_test.go` 的 `TestSchemeCatalogFiltersByGroup` 和 `TestSessionBindStdinTokenNeverAppearsInOutput`。
- **装配和行为分开。** 提交 `47b06a7` 按职责拆分浏览器命令，`637fe78` 将服务装配移出应用层。CLI 与 MCP 复用应用服务。
- **宿主界面。** `plugins/dsh-crwu-workbench/AGENTS.md` 和同包 `docs/ui-design-guidelines.md` 要求复用宿主主题、集中判断环境状态、区分员工操作与管理员操作。该分支的设计变量不约束独立 Web 项目。

## crwu-ai · feat/worker-slim · a11c73b

该分支已移除桌面端和 CLI，勿按上节恢复。读取根目录、`plugins/` 和插件目录的 AGENTS.md。插件的 `src/host/` 管运行逻辑，`src/shared/` 放环境无关契约。任务声明来自 `tasks/<type>/task.yaml`，生成索引，未知类型明确失败。交付物上传由容器入口负责。

修改插件时核对 `make plugin-check`，跨模块边界核对插件内的 `npm run arch:check`，活动文档核对 `make docs-check`。这些是该分支的验证入口，本页不代表已执行。
