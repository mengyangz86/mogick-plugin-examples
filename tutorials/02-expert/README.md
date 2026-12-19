# 文本审阅专家

[打开开发指南](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-03-02)。在当前 README 所在目录打开 PowerShell。请先安装支持 `plugin install --path` 的 Mogick CLI。

独立专家仅在 Mogick App 中使用。TUI 不提供插件专家入口。

## 安装与验证

确认插件来源和权限后安装。

```powershell
mogick plugin install --path ./my-expert
mogick plugin list
```

确认目标插件已启用。在 App 新建会话选择“文本审阅专家”。发送“检查重复用词。原文为请请确认。”，检查是否建议改成“请确认。”。
