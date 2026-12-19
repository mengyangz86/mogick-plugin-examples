# 接入 Python 程序

[打开开发指南](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-07-04)。在当前 README 所在目录打开 PowerShell。请先安装支持 `plugin install --path` 的 Mogick CLI。

## 构建服务

Windows x64，Go 1.25 或更高版本。首次构建需能获取 Go 模块。另需 `python` 指向 Python 3，保留程序同目录下的 `count.py`。

```powershell
"ABC" | python ./my-stdio-plugin/bin/count.py
```

独立运行应输出 3。

```powershell
Set-Location ./counter-adapter
go build -o ../my-stdio-plugin/bin/counter.exe .
Set-Location ..
```

程序由 Mogick 启动，无需单独运行。

默认使用 `agent-plugin`。若要验证 `mogick-plugin`，将 `mogick-plugin/plugin.json` 复制到 `my-stdio-plugin` 中替换原清单，其他文件保持不变。每次只安装一种格式，切换前请备份并卸载原测试副本。

## 安装与验证

确认插件来源和权限后安装。

```powershell
mogick plugin install --path ./my-stdio-plugin
mogick plugin list
```

确认目标插件已启用。重启 TUI，通过 `/mcp` 查看 `counter-stdio`。请求调用 `count_text` 处理 `A中文`。正常情况下应返回 3。空字符串应返回错误。请核对工具调用记录及实际参数。
