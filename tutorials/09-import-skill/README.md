# 接入已有技能

[打开开发指南](https://mogick-plugin-docs.prime-slug-3279.chatgpt.site/#dev-07-02)。在当前 README 所在目录打开 PowerShell。请先安装支持 `plugin install --path` 的 Mogick CLI。

已附带一个可替换的技能。导入自有技能时，整目录复制到 `my-skills/skills/`，同时保留参考文件。

## 安装与验证

确认插件来源和权限后安装。

```powershell
mogick plugin install --path ./my-skills
mogick plugin list
```

确认目标插件已启用。在 TUI 的 `/skills` 中按技能名查找，使用重复文本验证去重规则。
