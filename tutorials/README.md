# 插件开发教学工程

第 01 至 09 章和第 11 章各自包含所需插件文件。第 10 章用于连接已有服务，可配合第 04 或 05 章使用。首次开发建议先完成第一个插件。使用 PowerShell，进入对应目录后按该章说明操作。

| 教程与运行说明 | 安装或登记目录 | 文档 |
|---|---|---|
| [创建第一个插件](01-first/README.md) | `my-first-plugin` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-02-01) |
| [文本审阅专家](02-expert/README.md) | `my-expert` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-03-02) |
| [文本去重技能](03-skill/README.md) | `my-skill-plugin` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-03-01) |
| [Streamable HTTP 服务](04-http/README.md) | `my-http-plugin` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-03-03/s1) |
| [本地 stdio 程序](05-stdio/README.md) | `my-stdio-plugin` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-03-03/s6) |
| [技能与 MCP 组合](06-combo/README.md) | `my-combo-plugin` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-03-05) |
| [接入 Python 程序](07-adapter/README.md) | `my-stdio-plugin` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-07-04) |
| [接入企业 API](08-api/README.md) | `my-http-plugin` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-07-05) |
| [接入已有技能](09-import-skill/README.md) | `my-skills` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-07-02) |
| [连接已有 MCP 服务](10-connect/README.md) | `my-connector` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-07-03) |
| [团队本地市场](11-market/README.md) | `marketplace` | [开发步骤](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-04-03) |

## 环境与切换

文本插件无需编译。Go 工程各自包含模块清单，仅发布源码，构建后再安装。各教程复用技能名或工具名，验证时只启用当前版本。第 07、08 章沿用第 05、04 章的插件标识，切换前先核对 `mogick plugin list` 并卸载原测试副本。企业 API 需自备端点及凭据。

这些目录独立于 [业务示例](../examples/) 和其本地市场，根目录的 `task package` 只构建业务示例。
