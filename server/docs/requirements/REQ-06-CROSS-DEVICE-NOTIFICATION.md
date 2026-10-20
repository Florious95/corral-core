# REQ-06 · 跨设备系统通知与恢复

> 性质：跨端需求正本（What & Why），规范目标，不是实现完成声明。适用 Android / iOS / Desktop / 服务端。

## 1. 目的与边界

Agent 需要用户注意时能触达，不要求用户盯屏或让移动设备后台常驻耗电连接。

实现手段只在关联契约中定义；本文件不规定线缆字段、框架或 UI 像素。规范词“必须/不得”是验收约束。指标需按档位报告，未满足前置条件为不可判，不得判通过。

## 2. 原子需求

### REQ-06.1 · 系统级触达

任务完成、需要审批/输入、失败可触发真正的系统通知；Android、iOS、Desktop 共享事件身份。系统通知不同于应用内消息列表或权限引导。

核验：**NOT-01**。对应契约：[CTR-08.1](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.2](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)。

### REQ-06.2 · 点击准确直达

从冷启动、后台或另一主机界面点击通知，应定位到原主机的正确会话；目标已终止/归档/删除时说明事实，不跳到恰好复用的其他 pane。

核验：**NOT-02**。对应契约：[CTR-01.1](../contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-05.5](../contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-08.4](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)。

### REQ-06.3 · 后台节电与前台速回

后台不依赖持续心跳保证收件；回前台优先显示本地已知内容并增量恢复。应用被杀不损坏主机正在运行的任务。

核验：**NOT-03**。对应契约：[CTR-03.3](../contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-04.5](../contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-08.2](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.3](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)。

### REQ-06.4 · 可靠对账且不骚扰

每个设备同一事件至多显示一次横幅，重送、断网、乱序和跨端已读不会抹掉未收事件。多端同时提示遵循用户设置，不假设全平台能原子只通知一台。

核验：**NOT-04**。对应契约：[CTR-08.1](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.3](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.5](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)。

### REQ-06.5 · 权限、隐私与交付真实

尊重权限、静音、锁屏隐私与系统省电限制；推送服务接收不冒充用户已看见。不可达/未配置推送的端明确能力边界，不能靠后台死保活伪装支持。

核验：**NOT-05**。对应契约：[CTR-01.5](../contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-06.3](../contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-08.2](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.5](../contracts/CTR-08-NOTIFICATION-AND-RESUME.md)。

## 3. SLO、前置条件与容错边界

- 服务端收到合格事件到通知持久化 p95 ≤100ms；有合格系统推送通道时交给传输服务 p95 ≤1s（不含外部传输网络排队）。
- 设备在线、允许通知、无平台节流的受控测试：系统可见横幅 p95 ≤5s。OS/外部推送最终送达无硬 SLA，不将服务端回执当展示成功。
- 点击到本地会话壳/已缓存真实内容 p95 <100ms；增量恢复在已认证且 RTT ≤50ms 时 p95 ≤1s。
- 无法离线打开的目标，3s 内结束本轮等待并展示可重试状态；没有本地内容不能假装已恢复。
- 产品 SLO 不是外部供应商 SLA，也不产生未授权的商业赔付承诺。

## 4. 跨端验收场景

1. **NOT-01**：三端逐一在后台观察系统横幅并留系统级证据；只有应用内卡片不算通过。
2. **NOT-02**：冷启动点击、跨主机点击、会话退出后 pane 被复用；仅定位原目标或明确已不可用。
3. **NOT-03**：后台/进程被杀 30min 后有事件，再点击恢复；无移动端长连接保活前提，无整库重放。
4. **NOT-04**：重复、乱序、漏推、跨端已读、恢复中到新事件；按事件核对无重复横幅、无静默丢项。
5. **NOT-05**：关闭权限、锁屏隐藏内容、推送配置缺失、系统节流；分别给出真实交付层级与能力边界。

## 5. 证据与变更规则

至少记录候选提交/构建、平台/设备、网络路径、数据规模、冷暖缓存、起止事件、样本原始值、错误与降级结果。安全数据必须脱敏；不能只留下“PASS”。

所有需求与契约的双向映射见 [TRACEABILITY-MATRIX](../TRACEABILITY-MATRIX.md)。本轮仅冻结设计；通过 schema 校验不代表体验或性能验收通过。
