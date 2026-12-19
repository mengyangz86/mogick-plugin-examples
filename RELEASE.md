## 下载与安装

安装支持 `mogick plugin install --path` 的 [Mogick CLI](https://mogick.tongyuan.cc/docs/cli/install)。请选择下方 Assets 中的 ZIP。GitHub 自动生成的 Source code 仅含源码，缺少本地程序。

### 完整示例市场（Windows x64）

下载并解压 **mogick-examples-windows-x64.zip**。保留解压目录，在包含 `marketplace` 和 `dist` 的目录打开 PowerShell。以下命令登记本地市场、列出插件，并安装 Modelica 规范检查技能。

```powershell
mogick plugin marketplace add ./marketplace
mogick plugin browse --marketplace simulation-lab
mogick plugin install modelica-model-review@simulation-lab
mogick plugin list
```

确认已启用后，在新的 TUI 会话中输入 `/skills` 查看技能。安装其他示例时，将命令中的 `modelica-model-review` 替换为列表中的插件名。相同功能的两个版本建议一次只启用一个。

### 单独安装一个插件

按下表选择插件 ZIP，解压到单独的空目录。在直接包含 `plugin.json` 的目录打开 PowerShell，运行 `mogick plugin install --path .`，核对来源和权限后确认。运行 `mogick plugin list` 查看安装状态。目录安装和市场安装任选一种。

| 示例 | ZIP 文件名（不含扩展名） | 使用条件 |
|---|---|---|
| 算法性能优化专家 | `engineering-expert` | 在 Mogick App 中选择专家，TUI 不支持 |
| Modelica 规范检查 | `modelica-model-review`、`modelica-model-review-mogick` | 无需编译 |
| 工程材料参数查询 | `material-query`、`material-query-mogick` | 另行启动 HTTP 服务 |
| 仿真数据分析 | `simulation-data-analyzer`、`simulation-data-analyzer-mogick` | Windows x64，已包含 EXE |
| 仿真对比报告 | `simulation-report` | Windows x64，已包含 EXE |

工程材料查询的独立插件只含连接配置和说明。使用默认地址时，请下载完整示例市场，在解压目录另开 PowerShell 运行 `./dist/material-server.exe`，保持窗口打开。请求查询 6061-T6 的密度，核对工具返回的演示值 2700 kg/m³。按 Ctrl+C 停止服务。

可在解压前运行 `Get-FileHash ./mogick-examples-windows-x64.zip -Algorithm SHA256`，与同一版本的 `SHA256SUMS.txt` 对照。单独下载时请替换文件名。
