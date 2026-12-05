# Gemini Frontend Design

- **来源**: https://github.com/google-gemini/demolab
- **类型**: git
- **版本**: 1.0.0（`metadata.version`；仓库无 tag）
- **路径**: skills/gemini-frontend-design
- **许可证**: Apache-2.0（作者 Google Gemini）

## 安装

google-gemini/demolab 是集合仓库，需克隆到本仓库 `vendor/` 目录后软链接单个 skill（`vendor/` 已被 `.gitignore` 排除）：

```bash
# 克隆集合仓库到 vendor/（已克隆则跳过，pull 更新）
git clone https://github.com/google-gemini/demolab.git vendor/google-gemini-demolab

# 软链接单个 skill 到 Claude Code
ln -s "$(pwd)/vendor/google-gemini-demolab/skills/gemini-frontend-design" ~/.claude/skills/gemini-frontend-design
```

## 说明

Design and build polished websites and web apps tailored to the brief.

按 brief 设计并构建精致的网站与 Web 应用。纯提示词 skill（无脚本、无构建依赖），核心是五节设计纪律：

1. **锁定视觉方向**：有明确风格要求就全力贴合；没有就从主题的真实材质、环境、受众推导，避免模型条件反射式的米色/暖棕与深底霓虹紫。导航单行紧凑、品牌字标显著强于菜单链接；主题 token（背景、次级表面、正文、弱化文字需满足 WCAG AA 4.5:1、一个强调色）。
2. **首屏要匹配页面类型**：新闻、博客、仪表盘、文档、搜索/目录、工具、简历类页面**直接进入内容**，不做 100vh 营销首屏；需要 hero 的页面（品牌、产品、店铺、活动、作品集）禁止 50/50 分栏模板，标题与主视觉要占满整宽/居中/纵深。
3. **图像与动效**：有 `generate_image` 就按容器比例生成定制图并存进项目；没有则用手写 SVG/CSS/Canvas，绝不猜测外链图片。过渡 140–240ms、只动 `transform`/`opacity`/`clip-path`、尊重 `prefers-reduced-motion`。
4. **UI 与文案反模式**：不要 eyebrow 小标题、装饰性徽章/chip、hero 底部 KPI 条；每节最多一个主 CTA；不用「01/02」装饰性编号与假 LIVE/SCROLL 提示；文案直陈利益，禁哲学宣言与填充词，禁破折号。
5. **交付前检查**：逐项核对版式、排版（正文最多 3 个字号、最多 2 个字族、首屏无 <13px 文字）、装饰剔除、文案与动效卫生；有浏览器/截图工具时实际渲染桌面与 390×844 移动端并逐屏检查。

## 选型定位

模型可自动触发（无 `disable-model-invocation`）：创建或改版 Web 界面时会自动启用；也可手动点名调用。

与相邻 skill 的区别：

- `ui-ux-pro-max` — 提供 50 风格 / 21 配色 / 50 字族搭配等**素材库**；本 skill 提供**设计判断与反模式清单**，偏"怎么做对、别做什么"。
- `frontend-design`（Anthropic 同名类 skill）— 同类用途；本 skill 是 Gemini 团队针对 Gemini 模型的调校版本，上游盲评称对第三方前端设计 skill 有 75% 胜率。

注意：本 skill 只给设计指导，**引用的 `generate_image` 工具在 Claude Code 中不存在**，落到图像环节时按 skill 内的降级路径走（手写 SVG/CSS/Canvas 或用户素材）。
