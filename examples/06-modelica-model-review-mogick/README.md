# Modelica 建模规范检查 · mogick-plugin

## 清单与加载方式

在 `plugin.json` 中用 `skills` 指向包含 `SKILL.md` 的目录。 两种格式使用相同的验收数据，建议一次只启用一个版本。

静态检查 Modelica 声明、单位、接口和文档。 纯技能插件，无需执行程序。将 `examples/incorrect.mo` 的源码粘贴到请求后，可与 `examples/corrected.mo` 对照。

## 安装

使用预构建包时，请从 [Releases](https://github.com/mengyangz86/mogick-plugin-examples/releases/latest) 下载 `modelica-model-review-mogick.zip`，解压后在包含 `plugin.json` 的目录运行 `mogick plugin install --path .`。

从源码安装时，在示例仓库根目录执行以下命令，核对来源和权限后确认。

```powershell
mogick plugin install --path ./examples/06-modelica-model-review-mogick
mogick plugin list
```

也可登记本地市场后安装 `modelica-model-review-mogick@simulation-lab`。两种安装方式任选其一。

## 功能验证

新建会话，提交以下请求。

> 按 modelica-model-review 检查下面的 Modelica 模型，列出问题位置、类型、依据与修改建议。

指出输入和输出的物理单位缺失、增益参数缺少说明等问题，区分团队规范与语言错误。静态审查不代表编译或仿真通过。

## 异常验证

删除输入模型后，技能应请求提供源代码。
