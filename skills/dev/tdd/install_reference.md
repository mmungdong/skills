# TDD

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/tdd

## 安装

mattpocock/skills 是集合仓库，需克隆到本仓库 `vendor/` 目录后软链接单个 skill（`vendor/` 已被 `.gitignore` 排除）：

```bash
# 克隆集合仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/mattpocock/skills.git vendor/mattpocock-skills

# 软链接单个 skill 到 Claude Code
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/tdd" ~/.claude/skills/tdd
```

## 说明

TDD 的红 → 绿循环参考手册：什么是好测试、测试放在哪、反模式、循环规则。每一轮循环都适用，应在循环中持续对照。

- **好测试**：只通过公共接口验证行为，不碰实现细节；测试读起来像规格说明，重构不碎。示例见同目录 `tests.md`，mock 规范见 `mocking.md`。
- **接缝（seam）**：测试只写在事先与用户确认过的公共边界上；未确认的接缝不写测试。
- **反模式**：与实现耦合（mock 内部协作者、测私有方法、通过数据库侧面验证）、同义反复（断言用与实现相同的方式重算出期望值）、水平切片（先写完所有测试再实现）。
- **循环规则**：红先于绿；一次一个切片（一个接缝、一个测试、一个最小实现）；重构不属于循环，归审查阶段。

## 选型定位

**模型可自动触发**（与同集合其他 engineering skill 不同，本 skill 没有 `disable-model-invocation`）：用户提到 TDD、"红—绿—重构"、测试优先或集成测试时会自动启用。

与相邻 skill 的关系：

- `test-driven-development`（superpowers）— 同样是 TDD 流程，但更偏"必须先写测试"的执行纪律；本 skill 更偏测试质量与接缝选择的参考。
- `code-review` — 重构与审查归它；`tdd` 明确把重构排除在红绿循环外。
- `codebase-design` — 接口形状本身有疑问时调用，获取模块/接缝/深度的共享词汇。

被 `implement` 与 `implement-spec` 显式调用，是这条实现链路的核心依赖。
