# Prototype

- **来源**: https://github.com/mattpocock/skills
- **类型**: git
- **版本**: 1.3.2
- **路径**: skills/engineering/prototype

## 安装

参见 [Matt 集合安装说明](../../../github/mattpocock/skills/install_reference.md)。已有 vendor 仓库时跳过克隆。以下以 macOS 下的 Claude Code 为例，在仓库根目录执行，目标已存在时先核对链接。

```bash
mkdir -p ~/.claude/skills
ln -s "$(pwd)/vendor/mattpocock-skills/skills/engineering/prototype" ~/.claude/skills/prototype
```

## 说明

Test a design question with a disposable logic or UI prototype

用一次性原型验证状态逻辑或界面设计。先写清要验证的问题。状态和逻辑用可交互的单页演示，界面方案用可切换的原型对比。记录验证结论，让正式实现只采用已验证的设计。

## 选型定位

支持模型按任务匹配调用。适合讨论仍无法定案的具体问题。上游建议另存原型分支并回填工单，提交、推送和外部发布须遵守项目授权。

[返回 Matt Skills 索引](../../../github/mattpocock/skills/install_reference.md)
