# Mogick 插件示例仓库

**直接安装**　打开 [GitHub Releases](https://github.com/mengyangz86/mogick-plugin-examples/releases/latest)，下载 `mogick-examples-windows-x64.zip` 或单个插件包，参阅[安装说明](RELEASE.md)。无需安装 Go、Python 或 Task。工程材料查询需另行启动完整包中的材料服务。

**从零开发**　进入 [tutorials 教学工程](tutorials/README.md)，按开发指南逐步创建插件。

**查看业务示例**　下表列出 `examples/` 下的八个插件。

按开发目标选择示例。创建专属会话角色时选择专家，复用检查规则时选择技能，调用外部服务或本地程序时选择 MCP。组合插件演示如何用技能组织工具返回的数据并生成报告。

同一功能的两个版本使用相同的输入和预期结果。`agent-plugin` 按约定目录加载，`mogick-plugin` 在 `plugin.json` 中显式声明 `skills` 或 `mcp`。对照试用时，请先停用同一功能的另一个版本。

| 类型 | 示例 | 插件格式 | 传输方式 |
|---|---|---|---|
| 专家 | [算法性能优化专家](examples/01-engineering-expert/README.md) | `mogick-plugin` | — |
| 技能 | [Modelica 建模规范检查](examples/04-modelica-model-review/README.md) | `agent-plugin` | — |
| 技能 | [Modelica 建模规范检查](examples/06-modelica-model-review-mogick/README.md) | `mogick-plugin` | — |
| MCP | [仿真数据分析工具](examples/03-simulation-data-analyzer/README.md) | `agent-plugin` | stdio |
| MCP | [工程材料参数查询](examples/02-material-query/README.md) | `agent-plugin` | HTTP |
| MCP | [仿真数据分析工具](examples/07-simulation-data-analyzer-mogick/README.md) | `mogick-plugin` | stdio |
| MCP | [工程材料参数查询](examples/08-material-query-mogick/README.md) | `mogick-plugin` | HTTP |
| 组合插件 | [仿真结果对比与报告生成](examples/05-simulation-report/README.md) | `agent-plugin` | stdio |

## 从源码开始

安装 Git 和 [Mogick CLI](https://mogick.tongyuan.cc/docs/cli/install) 后，在 PowerShell 中运行以下命令。

```powershell
git clone https://github.com/mengyangz86/mogick-plugin-examples.git
cd mogick-plugin-examples
mogick plugin --help
```

确认客户端提供 `plugin install --path`。GitHub 的 **Download ZIP** 也可获取相同源码，解压后在包含 `Taskfile.yml` 的目录执行后续命令。

### 直接试用技能，无需编译

```powershell
mogick plugin install --path ./examples/04-modelica-model-review
mogick plugin list
```

新建会话，输入“使用 modelica-model-review 检查以下模型的物理单位和参数说明”，并粘贴[待检查模型](examples/04-modelica-model-review/examples/incorrect.mo)的完整内容。预期指出输入、输出缺少单位及增益参数缺少说明，可与[修订后的模型](examples/04-modelica-model-review/examples/corrected.mo)对照。

### 构建完整示例与本地市场

源码仓库不包含编译后的程序、插件 ZIP 和生成的市场插件目录。使用 03、05、07 或本地市场前，请先按下方“构建与自检”完成构建。02 和 08 需要可访问的 HTTP 服务，使用配套演示服务时请在构建后另开终端运行 `./dist/material-server.exe`。

## 目录与安装标识

- `examples/01-engineering-expert/` 对应 `engineering-expert@simulation-lab`
- `examples/04-modelica-model-review/` 对应 `modelica-model-review@simulation-lab`
- `examples/06-modelica-model-review-mogick/` 对应 `modelica-model-review-mogick@simulation-lab`
- `examples/03-simulation-data-analyzer/` 对应 `simulation-data-analyzer@simulation-lab`
- `examples/02-material-query/` 对应 `material-query@simulation-lab`
- `examples/07-simulation-data-analyzer-mogick/` 对应 `simulation-data-analyzer-mogick@simulation-lab`
- `examples/08-material-query-mogick/` 对应 `material-query-mogick@simulation-lab`
- `examples/05-simulation-report/` 对应 `simulation-report@simulation-lab`

## 从本地市场安装与验证

先运行 `task package` 生成市场内容。客户端需提供 `mogick plugin install`。使用市场时还需 `marketplace` 和 `browse`。在仓库根目录执行以下命令，登记来源后按需选装。将最后一条的标识替换为目标插件标识。

```powershell
mogick plugin marketplace add ./marketplace
mogick plugin browse --marketplace simulation-lab
mogick plugin install modelica-model-review@simulation-lab
```

`mogick plugin list` 用于核对启用状态，工具运行仍需通过新会话验证。目录安装与市场安装任选一种，避免重复。此处登记的是本地市场，更新源码后请重新构建。

## 构建与自检

Windows x64 环境需要 Go 1.25 或更高版本、Python 3.12 或更高版本和 Task 3。首次构建需具备 Go 模块缓存或下载条件。

```powershell
task package
task lint
task check
```

`task package` 运行单元测试、构建服务、生成八个独立 ZIP 和本地市场。`task check` 检查 SHA-256、压缩包内容、stdio 进程和 HTTP 接口。测试前需释放本机端口 18765。自检不会调用模型。

## 文件与服务

- `examples/` 为可编辑源码，`marketplace/` 为本地安装来源，`dist/` 包含 ZIP、校验和与独立材料服务。
- 材料服务使用仓库内的两条静态记录。运行 `./dist/material-server.exe` 后，仅接受本机 `127.0.0.1:18765/mcp` 连接。按 Ctrl+C 停止。无本地依赖指使用方仅需访问服务，不代表无需服务端。
- 第 03、05 和 07 个插件分别包含同一程序的独立副本。默认模式提供变量分析，`compare` 模式只提供响应对比。程序只读取自身包内 `examples/` 目录中不超过 8 MiB 的普通 CSV 文件，首列为严格递增的秒数 `time`。导入自有数据时先复制到源码包的该目录，重新打包并更新安装。分享前移除业务数据。
- 旧版示例市场使用其他名称。升级时先核对安装标识，需要时单独卸载旧副本，再登记新目录。

## 发布示例版本

在干净的 Windows x64 工作目录运行 `task release`，检查 `dist/release/` 内的九个 ZIP 和校验和。维护者确认后，在已推送的提交上创建并推送新的版本标签（如 `v1.0.1`）。GitHub Actions 重新构建并验证，附件全部上传成功后公开 Release。请勿重复使用已发布标签。
