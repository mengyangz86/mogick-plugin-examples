# 接入企业 API

[打开开发指南](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-07-05)。在当前 README 所在目录打开 PowerShell。请先安装支持 `plugin install --path` 的 Mogick CLI。

## 构建服务

Windows x64，Go 1.25 或更高版本。首次构建需能获取 Go 模块。此工程为本机联调模板，默认地址为不可访问的保留域名。先将 `counter-api/main.go` 中的 `https://api.example.invalid/count` 替换为已授权的 HTTPS 测试端点，再通过受控环境给服务进程提供 `COUNT_API_TOKEN`。请勿将凭据写入文件或提交。

接口接受 POST，使用 Bearer 鉴权。请求 `{"text":"A中文"}`，成功时返回 HTTP 200 与 `{"count":3}`。未配置凭据时应返回“缺少服务凭据”。

```powershell
Set-Location ./counter-api
go build -o counter.exe .
Set-Location ..
```

另开终端，从本章目录执行以下命令并保持窗口打开。测试结束按 Ctrl+C。两个 HTTP 工程共用本机 18769 端口，请勿同时启动。

```powershell
./counter-api/counter.exe
```



默认使用 `agent-plugin`。若要验证 `mogick-plugin`，将 `mogick-plugin/plugin.json` 复制到 `my-http-plugin` 中替换原清单，其他文件保持不变。每次只安装一种格式，切换前请备份并卸载原测试副本。

## 安装与验证

确认插件来源和权限后安装。

```powershell
mogick plugin install --path ./my-http-plugin
mogick plugin list
```

确认目标插件已启用。重启 TUI，通过 `/mcp` 查看 `counter-http`。请求调用 `count_text` 处理 `A中文`。正常情况下应返回 3。空字符串应返回错误。请核对工具调用记录及实际参数。
