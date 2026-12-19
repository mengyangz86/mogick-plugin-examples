# 连接已有 MCP 服务

[打开开发指南](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-07-03)。在当前 README 所在目录打开 PowerShell。请先安装支持 `plugin install --path` 的 Mogick CLI。

默认连接本机 HTTP 服务，请先按[服务说明](../04-http/README.md)启动程序。改用 stdio 时，用 `stdio/mcp.json` 替换 `my-connector/mcp.json`，将[本地程序](../05-stdio/README.md)构建结果复制为 `my-connector/bin/server.exe`。

## 安装与验证

确认插件来源和权限后安装。

```powershell
mogick plugin install --path ./my-connector
mogick plugin list
```

确认目标插件已启用。在 TUI 的 `/mcp` 核对服务名，调用 `count_text` 处理 ABC，应返回 3。
