# 从飞书 CLI 提炼的命令设计示例

以下用虚构的 `tool` 演示[个人 CLI 规则](../rules/frameworks/cli.md)。命令和字段是示例，已有工具保留兼容契约。

## 从发现到执行

| 目的 | 示例 | 调用者关心的信息 |
|---|---|---|
| 找入口 | `tool --help` | 如何查看自己的任务 |
| 查用法 | `tool tasks list --help` | 默认范围、分页上限、示例 |
| 查契约 | `tool scheme tasks list` | 参数类型、可选值、身份、结果字段 |
| 看列表 | `tool tasks list --mine --format table` | ID、标题、状态 |
| 读一页 | `tool tasks list --mine --limit 2 --format json` | 下一页游标 |
| 预览取消 | `tool tasks cancel --id t1 --dry-run` | 当前身份、目标、能否撤销 |

## 如何判断下一步

读取成功时退出码为 0，stdout 返回一份 JSON。下一次带上 `--cursor c2` 并保留原筛选条件。

```json
{"ok":true,"data":{"items":[{"id":"t1"},{"id":"t2"}]},"meta":{"count":2,"has_more":true,"next_cursor":"c2"}}
```

取消操作缺少确认时非零退出，stdout 为空，stderr 返回错误。Agent 应先核实目标和授权。

```json
{"ok":false,"error":{"type":"confirmation_required","action":"tasks.cancel","message":"取消任务 t1 需要确认","hint":"先预览影响，取得授权后再显式确认"}}
```

批量取消部分成功时非零退出，stdout 保留逐项结果。调用者应核对 t2 的权限，避免重复取消 t1。

```json
{"ok":false,"data":{"items":[{"id":"t1","ok":true},{"id":"t2","ok":false,"error":{"type":"permission_denied","message":"当前身份不能取消 t2"}}]},"meta":{"succeeded":1,"failed":1}}
```

## 上游依据

- [分层入口与格式](https://github.com/larksuite/cli/blob/abc17b7d7b1aa1b49b8b34e0e02271300000a66b/README.md)、[查询与补全](https://github.com/larksuite/cli/blob/abc17b7d7b1aa1b49b8b34e0e02271300000a66b/cmd/schema/schema.go) 用于设计命令发现流程。已有 scheme 入口可以直接复用。
- [确认错误](https://github.com/larksuite/cli/blob/abc17b7d7b1aa1b49b8b34e0e02271300000a66b/internal/cmdutil/confirm.go) 和 [预览测试](https://github.com/larksuite/cli/blob/abc17b7d7b1aa1b49b8b34e0e02271300000a66b/internal/cmdutil/dryrun_test.go) 展示了如何分离预览与确认，以及为什么不应在提示中重建用户的命令行。
- [错误契约](https://github.com/larksuite/cli/blob/abc17b7d7b1aa1b49b8b34e0e02271300000a66b/errs/ERROR_CONTRACT.md)、[输出测试](https://github.com/larksuite/cli/blob/abc17b7d7b1aa1b49b8b34e0e02271300000a66b/internal/output/emitter_contract_test.go) 和 [分页测试](https://github.com/larksuite/cli/blob/abc17b7d7b1aa1b49b8b34e0e02271300000a66b/extension/command/pagination_json_test.go) 用于核对部分失败、输出写入异常与空数组行为。
