# 创建第一个插件

[打开开发指南](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-02-01)。在当前 README 所在目录打开 PowerShell。请先安装支持 `plugin install --path` 的 Mogick CLI。

本插件只使用两个文本文件，按输入顺序给非空行编号。

## 安装与验证

确认插件来源和权限后安装。

```powershell
mogick plugin install --path ./my-first-plugin
mogick plugin list
```

确认目标插件已启用。重新启动 TUI，在 `/skills` 中选择 `number-lines`。输入 A、空行、A 三行，预期保留两个 A，编号为 1 和 2。
