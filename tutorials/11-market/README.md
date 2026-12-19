# 团队本地市场

本章已包含完整索引和一个技能插件。在此目录打开 PowerShell。若已登记同名市场，先核对路径。

```powershell
mogick plugin marketplace add ./marketplace
mogick plugin browse --marketplace team-local
```

确认条目和来源后安装。

```powershell
mogick plugin install my-first-plugin@team-local
mogick plugin inspect my-first-plugin@team-local
```

确认插件已启用，再按[编号技能](../01-first/README.md)的步骤验证。
