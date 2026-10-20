# REQ-07 · 会话树、名称、用量与归档

> 性质：跨端需求正本（What & Why），规范目标，不是实现完成声明。适用 Android / iOS / Desktop / 服务端。

## 1. 目的与边界

用户应以会话语义管理工作，而不是操作主机文件路径或猜测不同 Provider 的隐藏状态。

实现手段只在关联契约中定义；本文件不规定线缆字段、框架或 UI 像素。规范词“必须/不得”是验收约束。指标需按档位报告，未满足前置条件为不可判，不得判通过。

## 2. 原子需求

### REQ-07.1 · 可追溯的分支克隆

从明确历史位置创建新分支，保留父会话与分叉来源，父会话不被修改；不支持分支的 Provider 应解释不支持，不以新空会话冒充分支。

核验：**SES-01**。对应契约：[CTR-04.1](../contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-05.5](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)。

### REQ-07.2 · 一致重命名

三端重命名同一会话后名称一致并持久化；并发改名不静默覆盖用户刚完成的操作。运行时终端标题不替代用户明确设置的名称。

核验：**SES-02**。对应契约：[CTR-05.5](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-08.3](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)。

### REQ-07.3 · 统一而诚实的计量

能统一查看 Provider 报告的 token、缓存、金额、上下文与额度；未知显示未知，不混算重叠缓存，不把不同币种或不同重置周期额度直接相加。

核验：**SES-03**。对应契约：[CTR-05.4](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.5](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)。

### REQ-07.4 · 可恢复归档

归档隐藏不活跃会话但保留历史和分支关系；归档不是删除或终止进程，恢复也不盲目再启动一个相同任务。历史保留边界必须可知。

核验：**SES-04**。对应契约：[CTR-04.4](../contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-05.5](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-08.4](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)。

### REQ-07.5 · 并发与生命周期安全

会话管理只作用于被授权工作区/目标，客户端不提供宿主绝对路径；重试不重复创建/克隆，旧运行实例的动作不落到新实例，动作结果有限时间可查。

核验：**SES-05**。对应契约：[CTR-01.5](../contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-03.5](../contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-05.1](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.5](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)。

## 3. SLO、前置条件与容错边界

- 本地归档/名称更新的视觉反馈 p95 ≤100ms，但未确认必须标记待保存；跨端在线可见 p95 ≤1s（RTT ≤50ms）。
- 创建/克隆/恢复 3s 内返回完成、失败或可查询的进行中；后台工作总预算 ≤30s，其中 Provider 启动 ≤15s。不可知结果不能报告失败后悄悄重做。
- 同一管理动作重试产生的额外会话/额外分支为 0；并发冲突 100% 可见。
- 用量来源覆盖率按 Provider 单独报告；未知金额显示为 0 的次数必须为 0。

## 4. 跨端验收场景

1. **SES-01**：在历史中部克隆、重复同一动作、父会话继续生成；分叉点不漂移，父会话无损。
2. **SES-02**：两端同时改名与离线后重试；冲突可见，重连后名称一致。
3. **SES-03**：缺失金额、缓存重叠、不同币种、额度重置、重复用量报告；不编造、不重复累计。
4. **SES-04**：归档正在运行任务、通知点击归档会话、恢复已退出实例；归档不杀任务，恢复不重复启动。
5. **SES-05**：跨工作区伪造 ID、过期实例管理、超时重试与服务崩溃；拒绝越权并给可查询结果。

## 5. 证据与变更规则

至少记录候选提交/构建、平台/设备、网络路径、数据规模、冷暖缓存、起止事件、样本原始值、错误与降级结果。安全数据必须脱敏；不能只留下“PASS”。

所有需求与契约的双向映射见 [TRACEABILITY-MATRIX](../TRACEABILITY-MATRIX.md)。本轮仅冻结设计；通过 schema 校验不代表体验或性能验收通过。
