# 算法性能优化专家

静态分析 Julia 数值计算与内存分配。 无需执行 Julia 即可静态审查。复测要求 Julia 环境。

## 安装

使用预构建包时，请从 [Releases](https://github.com/mengyangz86/mogick-plugin-examples/releases/latest) 下载 `engineering-expert.zip`，解压后在包含 `plugin.json` 的目录运行 `mogick plugin install --path .`。

从源码安装时，在示例仓库根目录执行以下命令，核对来源和权限后确认。

```powershell
mogick plugin install --path ./examples/01-engineering-expert
mogick plugin list
```

也可登记本地市场后安装 `engineering-expert@simulation-lab`。两种安装方式任选其一。

## 功能验证

选择「算法性能优化专家」并新建会话，提交以下请求。

> 请静态审查 Julia 函数 `energy(x) = sum(abs2.(x))`，输入为 10 万个 Float64 元素。请分析临时分配并提供验证方案，不执行代码。

识别中间向量，提出 `sum(abs2, x)` 等候选实现。静态审查不得将估算值标为实测结果。

## 异常验证

仅要求优化程序但未提供源码时，应请求补充函数、输入和精度条件。
