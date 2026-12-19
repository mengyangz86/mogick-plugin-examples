# 仿真结果对比与报告生成

按统一指标比较两组仿真响应，生成可复核的对比报告。 Windows x64。插件内含独立程序、两份 CSV、技能与报告模板。无需另装第 03 个插件。

## 安装

使用预构建包时，请从 [Releases](https://github.com/mengyangz86/mogick-plugin-examples/releases/latest) 下载 `simulation-report.zip`，解压后在包含 `plugin.json` 的目录运行 `mogick plugin install --path .`。从源码安装前，先在仓库根目录运行 `task package` 生成所需的 EXE。

从源码安装时，在示例仓库根目录执行以下命令，核对来源和权限后确认。

```powershell
mogick plugin install --path ./examples/05-simulation-report
mogick plugin list
```

也可登记本地市场后安装 `simulation-report@simulation-lab`。两种安装方式任选其一。

## 功能验证

新建会话，提交以下请求。

> 使用 simulation-comparison 技能比较 baseline.csv 和 optimized.csv 中的 rpm。两组均为从零开始的正阶跃，目标转速为 1000 r/min。生成仿真对比报告。

超调量由 12.5% 降至 4.8%，减少 7.7 个百分点。上升时间由 0.82 s 降至 0.65 s，调节时间由 2.30 s 降至 1.45 s。

## 异常验证

将目标值设为 0 时工具应拒绝计算。观察窗口不足时不得将缺失值填为零。
