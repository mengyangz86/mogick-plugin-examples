# 仿真数据分析工具 · mogick-plugin

## 清单与加载方式

在 `plugin.json` 中用 `mcp` 指向 `./mcp.json`。服务键为 `simulation-data-analyzer-mogick`。 两种格式使用相同的验收数据，建议一次只启用一个版本。

通过本地程序计算 CSV 变量统计量、极值与区间数据。 Windows x64。随包程序通过 stdio 启动，默认读取包内 `examples/simulation.csv`。

## 安装

使用预构建包时，请从 [Releases](https://github.com/mengyangz86/mogick-plugin-examples/releases/latest) 下载 `simulation-data-analyzer-mogick.zip`，解压后在包含 `plugin.json` 的目录运行 `mogick plugin install --path .`。从源码安装前，先在仓库根目录运行 `task package` 生成所需的 EXE。

从源码安装时，在示例仓库根目录执行以下命令，核对来源和权限后确认。

```powershell
mogick plugin install --path ./examples/07-simulation-data-analyzer-mogick
mogick plugin list
```

也可登记本地市场后安装 `simulation-data-analyzer-mogick@simulation-lab`。两种安装方式任选其一。

## 功能验证

新建会话，提交以下请求。

> 读取 simulation.csv，计算 rpm 的样本均值、均方根和极值，列出最大转速首次出现的时间，并提取 1 至 3 秒的数据。

五个样本的最小值为 0，最大值为 1200 r/min，首次出现在 2 s。均值为 760 r/min，均方根约 871.78 r/min。闭区间内有三个样本。

## 异常验证

将变量改为 missing，应返回列名错误。使用 ../ 路径应被拒绝。
