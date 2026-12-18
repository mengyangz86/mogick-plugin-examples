---
name: simulation-comparison
description: 调用 compare_responses 比较两份零初值正阶跃仿真结果，并按模板生成报告。
---

1. 核对基准和优化文件名、变量、单位、正目标值及相同的输入工况。缺项先询问。只使用用户指定文件。
2. 调用本包的 compare_responses，传入 baseline、optimized、variable、target。工具不可用或输入错误时报告原因，禁止编造指标。
3. 使用相同时间轴。超调量为超过目标的最大正偏差除以目标。上升时间为首次达到 10% 和 90% 目标的采样时刻之差。调节时间从零时刻起算，取最后一次超出 ±2% 后的首个带内采样点，带内尾段至少两个样本。不插值。
4. 读取 references/report.md，在会话中输出 Markdown 报告。改变量统一为优化值减基准值，超调量差用百分点。null 写为未测得，不计算差值。区分指标改善和达到验收要求。
