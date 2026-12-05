# Google Gemini DemoLab Skills

- **来源**: https://github.com/google-gemini/demolab
- **类型**: git
- **版本**: main（无 tag；单 skill `metadata.version: 1.0.0`）
- **许可证**: Apache-2.0

## 安装

```bash
# 克隆集合仓库到 vendor/（已被 .gitignore 排除；仓库很小，完整克隆约 212K）
git clone https://github.com/google-gemini/demolab.git vendor/google-gemini-demolab

# 软链接单个 skill 到 Claude Code
ln -s "$(pwd)/vendor/google-gemini-demolab/skills/gemini-frontend-design" ~/.claude/skills/gemini-frontend-design
```

> 上游也提供 Vercel skills CLI（`npx skills add google-gemini/demolab --skill <name>`）与各 agent 插件安装方式；本仓库统一用 vendor + 软链，便于集中追踪版本。

## Skills 列表

> Description 使用简体中文；上游更新（`git -C vendor/google-gemini-demolab pull`）后同步本表。

| Skill | Description | 已集成 |
|-------|-------------|--------|
| deep-research | 通过并行子 Agent 对复杂主题做深度多智能体调研：各自检索、核验一手来源，最后综合成带引用的报告。 | ❌ |
| gemini-frontend-design | 按 brief 设计并构建精致的网站与 Web 应用，覆盖首屏版式、布局、色彩、排版、定制图像与动效。 | ✅ |

## 上游声明

上游 README 的盲评数据（Gemini 4 模型）：`gemini-frontend-design` 的输出在有 skill 时被用户偏好 67%（对比无 skill）、75%（对比流行第三方前端设计 skill）；`deep-research` 在数百次盲评中超过 90%。
