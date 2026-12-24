# Go 示例 · 取消审核任务

从一个动作读懂 [Go 规则](../../rules/languages/go.md)。本例按 OneX 的职责分层，使用 Go 1.22+ 标准库和手动装配。独立模块，无需数据库、外部服务或下载其他模块。

**只在本机演示。** 本地进程默认绑定 127.0.0.1:8080，可用 REVIEW_ADDR 覆盖，所有请求都模拟已登录的 alice。任何可访问端口的进程都能操作模拟数据。重启后恢复初始数据。取消只改变任务记录，不控制真实工作进程。

## 给 Agent 的阅读顺序

先找目标项目中的同类实现，再按需要选读以下文件。先读对应测试，再沿实现追踪结果。复用职责和约束，沿用目标项目的包名、协议、鉴权、依赖注入和存储方式。

| 关注点 | 从这里读 | 应保留的行为 |
|---|---|---|
| 接口 | [HTTP 测试](internal/review/handler/http_test.go) → [路由与响应](internal/review/handler/http.go) | 从可信身份取用户，忽略伪造的 X-Owner。只返回显式定义的字段 |
| 业务 | [状态表测试](internal/review/biz/v1/task/service_test.go) → [取消策略与 Store 接口](internal/review/biz/v1/task/service.go) | 运行中可以取消，重复请求成功，已完成或未知状态拒绝变更 |
| 一致性 | [并发与拒绝写入测试](internal/review/store/memory_test.go) → [内存存储](internal/review/store/memory.go) → [模型](internal/review/model/task.go) | 归属检查、状态决策和写入在同一个临界区内。仅状态改变时递增版本 |
| 装配 | [入口](cmd/review/main.go) → [启动与退出](cmd/review/app/server.go) | 在入口组装依赖。监听成功后报告就绪，中断时限时排空请求 |

## Make 与 Docker

进入 `examples/go-review`。先确认 `make --version` 为 GNU Make，核实 `go version`。在 Docker 构建前用 `docker version` 确认客户端与 Linux 引擎可用。以下目标都不需要 Harness。Windows 使用 GNU Make 或 WSL，未安装 Make 时可直接使用下节 Go 命令及 `go build -o bin/ ./cmd/review`。

| [Makefile](Makefile) 目标 | 结果 |
|---|---|
| `make build` | 生成宿主平台的 bin/review，Windows 为 bin/review.exe |
| `make check` | 依次执行 vet、单元测试和本机编译 |
| `make race` | 单独运行竞态检测 |
| `make linux ARCH=amd64` | 静态编译到 bin/linux-amd64/review，也支持 arm64 |
| `make run` | 启动本地进程 |
| `make image TAG=demo-local` | 构建本地镜像 go-review:demo-local |
| `make docker-run TAG=demo-local PORT=18080` | 只读运行，宿主访问 127.0.0.1:18080，Ctrl+C 停止并移除容器 |

[Dockerfile](Dockerfile) 使用 BuildKit 在构建机架构执行测试，再为目标 Linux 架构编译。运行层基于 scratch，以非 root 身份启动。容器内监听 :8080，宿主只发布到回环地址。镜像不含 shell 或 CA 证书。移植到需要外部 HTTPS 的项目时检查证书要求。

镜像参数默认为 `IMAGE=go-review TAG=dev`。跨架构构建可用 `make image ARCH=amd64 TAG=linux-amd64`。无本机 Go 时显式传 ARCH，或直接用 `docker build --network=none -t go-review:dev .`。首次构建或缓存不完整时需要获取 golang:1.27.1 的元数据和镜像层。构建步骤关闭网络，示例无第三方 Go 依赖。移植后如有外部模块，需单独规划依赖下载与缓存。没有目标会推送镜像。

## 本地验证

在本目录执行，先确认 Go 版本满足 go.mod。常规测试通过 httptest 调用真实路由，不占用端口。

```sh
go version
go test ./...
go vet ./...
go test -race ./...
go run ./cmd/review
```

竞态检测需要受支持的架构、CGO 和 C 工具链。环境不满足时仍运行普通测试和 vet，列明竞态检测未验证。启动失败时检查 8080 是否占用，勿结束其他服务。看到 listening 后在另一终端向下列地址发送两次空 POST 请求，结束演示按 Ctrl+C。

```http
POST /v1/tasks/demo/cancel HTTP/1.1
Host: 127.0.0.1:8080
Content-Length: 0

```

两次均应返回 HTTP 200 和 `{"id":"demo","status":"cancelled","revision":1}`。替换路径中的 demo 可验证以下情况。

| 任务 ID | HTTP | 原因 |
|---|---|---|
| done | 409 | 已完成，禁止取消 |
| private | 404 | 属于 bob，不能透露是否存在 |
| unknown | 404 | 任务不存在 |

## 移植前检查

- 用真实身份中间件替换固定身份。空身份返回 401 的分支由测试注入。请求上下文已取消时测试验证 408，实际断开的客户端可能无法接收响应。
- 多实例部署应在数据库事务或条件更新中同时约束归属、当前状态和版本。进程内互斥锁只能保护本实例。锁内决策函数必须短小且无 I/O。
- 若需要真正中止执行，另行定义取消请求、执行器确认、并发完成与重试的语义。不要从本例推断生产系统的状态集合。
- 变更示例时同时更新测试和 [规范依据](../../docs/go-style-sources.md)。无需为保持目录外观补空的 options、Wire 或协议生成层。
