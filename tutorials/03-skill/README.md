# 文本去重技能

[打开开发指南](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-03-01)。在当前 README 所在目录打开 PowerShell。请先安装支持 `plugin install --path` 的 Mogick CLI。

默认使用 `agent-plugin`。若要验证 `mogick-plugin`，将 `mogick-plugin/plugin.json` 复制到 `my-skill-plugin` 中替换原清单，其他文件保持不变。每次只安装一种格式，切换前请备份并卸载原测试副本。

## 安装与验证

确认插件来源和权限后安装。

```powershell
mogick plugin install --path ./my-skill-plugin
mogick plugin list
```

确认目标插件已启用。在 TUI 的 `/skills` 中选择 `clean-lines`。输入 A、A、a 三行，应按顺序返回 A 和 a 两行。
