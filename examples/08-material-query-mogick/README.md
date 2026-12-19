# 工程材料参数查询 · mogick-plugin

## 清单与加载方式

在 `plugin.json` 中用 `mcp` 指向 `./mcp.json`。服务键为 `material-query-mogick`。 两种格式使用相同的验收数据，建议一次只启用一个版本。

通过 HTTP 查询材料状态、密度和弹性模量。 插件仅含配置。演示服务由提供方从仓库根目录运行 `./dist/material-server.exe`，验证结束后按 Ctrl+C。默认地址仅供同机演示，团队使用时将 `mcp.json` 中的 URL 换成已授权的 HTTPS MCP 地址后再安装。

## 安装

使用预构建包时，请从 [Releases](https://github.com/mengyangz86/mogick-plugin-examples/releases/latest) 下载 `material-query-mogick.zip`，解压后在包含 `plugin.json` 的目录运行 `mogick plugin install --path .`。使用默认地址时，需从完整市场包中启动材料服务。

从源码安装时，在示例仓库根目录执行以下命令，核对来源和权限后确认。

```powershell
mogick plugin install --path ./examples/08-material-query-mogick
mogick plugin list
```

也可登记本地市场后安装 `material-query-mogick@simulation-lab`。两种安装方式任选其一。

## 功能验证

新建会话，提交以下请求。

> 查询 6061-T6 铝合金和 304 热加工退火不锈钢的密度、弹性模量，列出材料状态、单位及来源。

6061-T6 的密度为 2700 kg/m³，弹性模量为 68.9 GPa。304 示例分别为 8000 kg/m³ 和 193 GPa。仅为室温演示值，不作为工程设计依据。

## 异常验证

查询未收录的材料，应返回空列表或明确错误，不得填入估计值。
