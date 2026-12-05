# To Tickets

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/to-tickets

## 安装

mattpocock/skills 是集合仓库，需克隆到本仓库 `vendor/` 目录后软链接单个 skill（`vendor/` 已被 `.gitignore` 排除）：

```bash
# 克隆集合仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/mattpocock/skills.git vendor/mattpocock-skills

# 软链接单个 skill 到 Claude Code
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/to-tickets" ~/.claude/skills/to-tickets
```

## 说明

把计划、spec 或当前对话拆成一组 **tracer bullet tickets** 并发布到已配置的 issue tracker。每个 ticket 是一条打通 schema → API → UI → 测试的完整垂直切片，声明自己依赖哪些 ticket（阻塞边）。

流程：从上下文取料 → 可选探索代码库（用项目术语表、遵守 ADR、寻找 prefactor 机会）→ 拆垂直切片 → 把拆分与阻塞边列表化交用户确认 → 按依赖序发布。

关键约束：

- 每个切片要能独立演示、能塞进一个全新上下文窗口；prefactor 排在最前。
- 宽范围重构例外，按 **expand–contract** 拆：先加新形态不破坏旧调用，再按爆炸半径分批迁移，最后删除旧形态。
- 本地 tracker 写 `.scratch/<feature-slug>/issues/<NN>-<slug>.md`（一票一文件，从 `01` 按依赖序编号）；真实 tracker 按依赖序建 issue，能用原生阻塞关系就用，并打 `ready-for-agent` 标签。
- 不写具体文件路径与代码片段（易过期），只保留原型中承载关键决策的片段。
- 不关闭、不修改父 issue。

## 选型定位

**仅用户主动调用**（`disable-model-invocation: true`），入口为 `/to-tickets`。

与相邻 skill 的关系：

- `to-spec` — 上一步：先把对话综合成 spec；`to-tickets` 再把 spec 拆成票。
- `implement-spec` — 下一步：把签发的任务图在集成分支上派子 Agent 并发实现。
- `wayfinder` — 用于超出单会话承载能力的超大型工作，先在地图上逐项解决决策，再谈实现。

依赖：需先运行 `/setup-matt-pocock-skills` 配好 issue tracker 与分诊标签词汇；否则 skill 会提示先跑该命令。
