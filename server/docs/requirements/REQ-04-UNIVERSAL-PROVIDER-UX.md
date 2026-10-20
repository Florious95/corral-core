# REQ-04 · 跨 Provider 的一致交互与丰富内容

> 性质：跨端需求正本（What & Why），规范目标，不是实现完成声明。适用 Android / iOS / Desktop / 服务端。

## 1. 目的与边界

Pi、Grok、Codex、Claude Code 的能力不同，但相同语义应具有相同操作方式；不支持的能力必须诚实降级。

实现手段只在关联契约中定义；本文件不规定线缆字段、框架或 UI 像素。规范词“必须/不得”是验收约束。指标需按档位报告，未满足前置条件为不可判，不得判通过。

## 2. 原子需求

### REQ-04.1 · 一致语义而非假兼容

创建/连接、发送、停止、审批、恢复的语义与结果状态三端一致；实际不支持的能力不能显示成可用，不能为了 GUI 破坏用户原生终端或强制私有启动包装。

核验：**UX-01**。对应契约：[CTR-05.1](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.2](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)。

### REQ-04.2 · 真实动态补全

输入命令前缀时，候选来自当前会话真实 Provider、扩展、命令与技能；版本或资源变化后刷新。候选点击只填本地草稿，不自动执行、不重排终端。

核验：**UX-02**。对应契约：[CTR-05.2](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.3](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)。

### REQ-04.3 · 高级内容可理解

工具执行、文件修改、产物、审批不得一律丢成普通文本。三端共享信息语义、运行状态与操作边界，而非强制同一像素布局。

核验：**UX-03**。对应契约：[CTR-06.1](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-06.2](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-06.3](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)。

### REQ-04.4 · 降级仍然完整且安全

未知内容类型或旧客户端可查看安全的摘要与原始资料；不丢正文、不崩整页、不执行嵌入脚本。审批必须显式选择，未知交互不能自动放行。

核验：**UX-04**。对应契约：[CTR-03.1](../contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-06.3](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-06.4](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)。

### REQ-04.5 · 发现有界与权限最小化

命令/技能发现不得遍历无界目录、跟随链接逃逸工作区、执行发现到的脚本、阻塞首屏或泄露主机路径和秘密；失败能解释但不妨碍普通输入。

核验：**UX-05**。对应契约：[CTR-05.3](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.4](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-06.5](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)。

## 3. SLO、前置条件与容错边界

- 用户草稿回填的本地响应 p95 ≤50ms，不依赖网络；补全目录可后台刷新，目录请求 ≤1.5s 给出完整或有原因的部分结果。
- 冷启动/连接 Provider ≤15s 成功或明确失败；停止请求 ≤3s 有真实确认或可见的待确认/失败状态。
- 各 Provider 的“能力存在/不存在、未知卡片、超大输出、审批过期”场景结果三端一致率 100%。
- 主机没有提供的金额、额度、上下文容量或结构化输出必须显示未知，不能编造零值或从终端渲染猜测审批。

## 4. 跨端验收场景

1. **UX-01**：四 Provider 分别覆盖支持与不支持的发送/停止/恢复；原生终端仍可直接 attach，无私有命令前提。
2. **UX-02**：运行时增删扩展、切 Provider、目录刷新失败；选择候选只改草稿，未按发送前主机没有输入。
3. **UX-03**：每种丰富内容在三端对照同一数据，状态、正文与可执行操作一致。
4. **UX-04**：未知类型/版本、非法富内容、过期审批、恶意 HTML/SVG；安全可读且无隐式授权。
5. **UX-05**：链接环、越界链接、超深/超多文件、极大描述；部分目录给出原因，UI 与终端操作不中断。

## 5. 证据与变更规则

至少记录候选提交/构建、平台/设备、网络路径、数据规模、冷暖缓存、起止事件、样本原始值、错误与降级结果。安全数据必须脱敏；不能只留下“PASS”。

所有需求与契约的双向映射见 [TRACEABILITY-MATRIX](../TRACEABILITY-MATRIX.md)。本轮仅冻结设计；通过 schema 校验不代表体验或性能验收通过。
