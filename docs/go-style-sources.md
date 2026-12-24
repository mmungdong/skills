# Go 规则的来源与取舍

日常编码使用 [Go 规则](../rules/languages/go.md)。本页用于维护和查证，不随每个 Go 文件加载。路径相对本地 OneX 仓库根目录。

[取消审核任务示例](../examples/go-review/README.md) 使用标准库演示分层和并发测试，独立于 OneX 源码。

## 取样范围

- OneX 本地 master 的提交 `1011950`，模块 `github.com/onexstack/onex`，go.mod 声明 Go 1.26.0。其他项目按自己的模块和 CI 版本选用语言特性。
- 用 Git 清单统计 cmd、internal、pkg 中的 1,246 个 Go 文件。按文件头前 1200 字符中的 Code generated、generated 目录及 .gen.go、.pb.go、_gen.go 后缀粗筛，排除 579 个生成候选后还有 16 个测试文件和 651 个其余文件。其余文件中 150 个出现 context.Context，68 个出现 var _，28 个出现 wire.NewSet，7 个出现 errgroup.WithContext。统计用于选择阅读样本，不代表所有文件都经过人工逐行审查。
- 本机 Harness 报告 v0.0.0、提交 `8ff2519`、dirty、darwin/arm64。使用 version、convention overview 和下列 45 项规范卡片。平台查询需要联网记账。日常套用本仓库规则无需查询平台。
- 卡片中 data-structures、errorsx、grpc、semver、onexstack、performance、cobra、dev-system、testify 没有压缩规则，多份其他卡片也只有摘要或截断内容。本文依据可见内容与源码归纳，并补充个人工程建议。不要将建议当作 Harness 强制条款。

## 按任务追踪代码

| 主题 | OneX 源码定位 | 值得沿用的决定 |
|---|---|---|
| 启动链 | `cmd/onex-usercenter/main.go`、`cmd/onex-usercenter/app/server.go` 的 NewApp、run | 进程入口薄，应用创建、运行分开 |
| 配置 | `cmd/onex-usercenter/app/options/options.go` 的 NewServerOptions、Flags、Complete、Validate、Config | 默认值、参数绑定、补全、校验、构造各有位置，聚合配置错误 |
| 装配 | `internal/usercenter/wire.go`、`internal/usercenter/server.go`、`internal/gateway/server.go` | 在组合入口连接服务和中间件。Wire 源与生成文件分开 |
| 接口与版本 | `pkg/api/usercenter/v1/usercenter.proto`、`pkg/api/usercenter/v1/errors.proto` | RPC、HTTP 映射和错误状态有可追溯的协议源 |
| 请求与模型 | `internal/usercenter/handler/user.go`、`internal/usercenter/pkg/validation/user.go`、`internal/usercenter/pkg/conversion/user.go` | handler 转发请求，转换逻辑集中，业务与持久化表示分离 |
| 分层 | `internal/usercenter/biz/README.md`、`internal/usercenter/store/README.md`、`internal/usercenter/store/user.go` | 业务按版本和资源分包，store 按资源分文件，复用 genericstore |
| 事务 | `internal/usercenter/biz/v1/user/user.go` 的 Create、`internal/usercenter/store/store.go` 的 TX 和 DB | 跨资源写入使用回调事务，所有操作传回调上下文 |
| 并发 | 同一 user.go 的 List 和 ListWithBadPerformance、`internal/usercenter/biz/v1/secret/secret.go` 的 List | 比较串行与有界并发，核实查询次数、输出顺序和取消语义 |
| 缓存与幂等 | `pkg/cache/loadable.go`、`pkg/cache/cache_test.go`、`pkg/idempotent/idempotent.go` | 缓存抽象、加载函数、TTL、生命周期和令牌校验有独立边界 |
| 控制器 | `internal/controller/blockchain/miner/controller.go` 的 Reconcile、reconcileDelete 和同目录 miner_controller_phases.go | 将调谐、阶段变化和删除流程分开，复核重复事件 |
| 可观测性 | `internal/usercenter/server.go` 的 NewMiddlewares、`internal/pkg/middleware/tracing/tracing.go` | 在入口统一连接追踪、指标、错误恢复与认证 |
| CLI 和测试 | `internal/onexctl/cmd/completion/completion.go` 与同目录 completion_test.go、`internal/pkg/contract/types_test.go`、`pkg/apis/batch/install/roundtrip_test.go` | 输出可注入，表驱动子测试，协议往返验证 |
| 工具链 | `Makefile` 中 gen、format、test、lint 和 `.golangci.yaml` | 核实目标展开、版本和排除项。此版本 format 会批量写文件，lint 配置排除测试文件，不能代替测试 |

## 三个容易误用的例子

**新增用户和初始凭据。** Create 中两次写入属于同一事务。复核时模拟第二次写入失败，检查第一条记录也未落库。保留事务设计，避免照搬对数据库错误文本做正则匹配、忽略复制错误的写法。优先在适配层识别驱动错误，向业务层返回稳定类别。

**列表展示关联计数。** List 的 SetLimit 限制在途请求，逐行查询仍会随记录数增加。先评估按用户分组的批量计数。确需并行时检查取消分支，不能跳过结果写入后把未命中直接断言成指针。覆盖空页、乱序完成、部分失败和父请求取消。这些是静态阅读后的测试建议，未实际复现。

**已有服务采用生成错误。** OneX 用户中心通过 ErrorReason 映射状态码，部分代码使用已有日志包装。Harness 的新服务规范推荐在相应体系中复用 errorsx、slog 或 klog。维护已有项目应保留客户端可见契约，避免一次普通业务变更同时迁移日志库和错误协议。注释语言和 Git 提交遵循个人全局指令与项目约定。

## Harness 核对索引

| 范围 | convention 子命令 |
|---|---|
| 基本风格与设计 | coding、directory、architecture、dependency-injection、structs-interfaces、design-patterns、documentation、misc、refactoring |
| 数据与运行时 | context、concurrency、data-structures、database、id-generation、safety、security |
| 边界与诊断 | error-return、errorsx、rest-api、grpc、api-docs、api-docs-resource、logging、slog、klog、observability、troubleshooting |
| 测试与交付 | testing、testify、lint、benchmark、performance、ci、modernize、dependency-management、commit、version、semver |
| 工具与生态 | cli、cobra、viper、onexstack、onexstack-reuse、dev-system、scaffold |

维护时先确认当前安装的 Harness 版本和平台访问条件。按任务选读卡片。只有工具标出 check 的部分可由 convention check 执行，默认退出成功可能仍有发现。检查输出并按项目 CI 需求选择 fail-on-findings。代码评审仍要核对业务契约和运行证据。
