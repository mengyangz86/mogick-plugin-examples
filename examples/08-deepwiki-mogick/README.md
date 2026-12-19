# 开源仓库分析 · mogick-plugin

通过 [DeepWiki](https://docs.devin.ai/work-with-devin/deepwiki-mcp) 查询已收录的公开仓库。需要网络访问 `https://mcp.deepwiki.com/mcp`，无需本地服务或 API Key。查询内容会发往第三方，请勿提交私有代码、令牌或内部信息。

## 安装

从 [Releases](https://github.com/mengyangz86/mogick-plugin-examples/releases/latest) 下载 `deepwiki-mogick.zip`。解压后进入包含 `plugin.json` 的目录，执行 `mogick plugin install --path .`。核对连接地址和权限后确认。使用源码时，在仓库根目录执行以下命令。

```powershell
mogick plugin install --path ./examples/08-deepwiki-mogick
mogick plugin list
```

也可以从本地市场安装 `deepwiki-mogick@simulation-lab`。对比两种格式时请一次只启用其中一个插件。

## 使用方法

新建 TUI 会话，输入 `/mcp` 检查 `deepwiki-mogick` 的连接状态，再发送以下请求。

> 请调用 read_wiki_structure，查询 JuliaLang/julia 的文档目录，列出与编译流程相关的章节。

## 预期结果

核对工具调用中的 `repoName` 为 `JuliaLang/julia`，返回内容包含仓库文档目录，例如 Core Runtime and Compilation。章节可能随索引更新。若查询失败，先检查网络连接，再确认仓库已被收录。仅有模型回答无法证明工具已执行。

## 配置说明

清单中的 `mcp` 指向 `./mcp.json`。服务通过 Streamable HTTP 提供工具。两种格式共用同一远程地址，无需编译。
