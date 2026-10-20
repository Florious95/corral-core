# 跨端需求 ↔ 技术契约双向追踪矩阵

> 本文件只声明设计覆盖关系和核验入口，不是产品任务状态账本。产品任务状态仍以 taskbook.yaml + .team/evidence 为准。结构校验/签名测试通过不代表 Android/iOS/Desktop/服务端已实现新协议。

## 1. 需求域与契约域总览

需求只定义目标、体验、SLO、容错；契约定义字段、算法、状态机、错误与断言。全部编号稳定，删除/语义改变必须做影响分析，不能悄悄复用编号。

| 需求 | CTR-01 | CTR-02 | CTR-03 | CTR-04 | CTR-05 | CTR-06 | CTR-07 | CTR-08 |
|---|---|---|---|---|---|---|---|---|
| [REQ-01](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) | ● | ● | — | — | — | — | — | ● |
| [REQ-02](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) | ● | ● | ● | — | — | — | — | ● |
| [REQ-03](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) | — | — | ● | ● | — | ● | ● | ● |
| [REQ-04](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) | — | — | ● | — | ● | ● | — | — |
| [REQ-05](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) | — | ● | ● | — | — | — | ● | — |
| [REQ-06](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) | ● | — | ● | ● | ● | ● | — | ● |
| [REQ-07](requirements/REQ-07-SESSION-MANAGEMENT.md) | ● | — | ● | ● | ● | — | — | ● |

## 2. 原子需求 → 契约与用户场景（35项）

每个场景的可执行操作与体验判据在对应 REQ 的第4节，线缆/故障注入断言在对应 CTR；实施席必须把场景细化为独立红测与设备步骤，不能将本文静态覆盖误当已验收。

| 需求 ID | 体验约束 | 契约条款 | 验收场景 | 当前证明边界 |
|---|---|---|---|---|
| [REQ-01.1](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) | 唯一且稳定的主机 | [CTR-01.1](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-02.1](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md) | ID-01 | 设计规范；未声明运行时已实现 |
| [REQ-01.2](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) | 扫码即认领 | [CTR-01.2](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-01.3](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md) | ID-02 | 设计规范；未声明运行时已实现 |
| [REQ-01.3](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) | 跨环境自动连通 | [CTR-02.1](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-02.2](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md) | ID-03 | 设计规范；未声明运行时已实现 |
| [REQ-01.4](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) | 信任可解释且可撤销 | [CTR-01.3](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-01.4](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-01.5](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md) | ID-04 | 设计规范；未声明运行时已实现 |
| [REQ-01.5](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) | 三端一致与秘密保护 | [CTR-01.2](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-01.5](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-08.1](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | ID-05 | 设计规范；未声明运行时已实现 |
| [REQ-02.1](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) | 自动发现多路径 | [CTR-02.1](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-01.3](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md) | NET-01 | 设计规范；未声明运行时已实现 |
| [REQ-02.2](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) | 速度与优先顺序 | [CTR-02.2](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-02.5](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md) | NET-02 | 设计规范；未声明运行时已实现 |
| [REQ-02.3](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) | 无感漫游与防抖 | [CTR-02.3](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-02.4](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-08.3](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | NET-03 | 设计规范；未声明运行时已实现 |
| [REQ-02.4](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) | 失败边界明确 | [CTR-02.3](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-02.5](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-03.5](contracts/CTR-03-TRANSPORT-AND-FRAMING.md) | NET-04 | 设计规范；未声明运行时已实现 |
| [REQ-02.5](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) | 节电且不牺牲安全 | [CTR-01.3](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-02.1](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-03.3](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-08.2](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | NET-05 | 设计规范；未声明运行时已实现 |
| [REQ-03.1](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) | 长会话秒开 | [CTR-03.1](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-03.2](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-04.1](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-04.2](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md) | CTX-01 | 设计规范；未声明运行时已实现 |
| [REQ-03.2](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) | 阅读不被流式打断 | [CTR-04.3](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-06.4](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md) | CTX-02 | 设计规范；未声明运行时已实现 |
| [REQ-03.3](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) | 可持续历史回溯 | [CTR-04.1](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-04.4](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-07.2](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | CTX-03 | 设计规范；未声明运行时已实现 |
| [REQ-03.4](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) | 恢复不重放整个世界 | [CTR-04.2](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-04.5](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-08.3](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | CTX-04 | 设计规范；未声明运行时已实现 |
| [REQ-03.5](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) | 资源有界且性能不倒退 | [CTR-03.4](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-04.4](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-04.5](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md) | CTX-05 | 设计规范；未声明运行时已实现 |
| [REQ-04.1](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) | 一致语义而非假兼容 | [CTR-05.1](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.2](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | UX-01 | 设计规范；未声明运行时已实现 |
| [REQ-04.2](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) | 真实动态补全 | [CTR-05.2](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.3](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | UX-02 | 设计规范；未声明运行时已实现 |
| [REQ-04.3](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) | 高级内容可理解 | [CTR-06.1](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-06.2](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-06.3](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md) | UX-03 | 设计规范；未声明运行时已实现 |
| [REQ-04.4](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) | 降级仍然完整且安全 | [CTR-03.1](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-06.3](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-06.4](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md) | UX-04 | 设计规范；未声明运行时已实现 |
| [REQ-04.5](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) | 发现有界与权限最小化 | [CTR-05.3](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.4](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-06.5](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md) | UX-05 | 设计规范；未声明运行时已实现 |
| [REQ-05.1](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) | 零感停顿的输入 | [CTR-02.4](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-03.4](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-07.3](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | TERM-01 | 设计规范；未声明运行时已实现 |
| [REQ-05.2](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) | 连续手势背压 | [CTR-03.4](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-07.3](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | TERM-02 | 设计规范；未声明运行时已实现 |
| [REQ-05.3](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) | 平滑阅读与模式正确 | [CTR-07.2](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)、[CTR-07.4](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | TERM-03 | 设计规范；未声明运行时已实现 |
| [REQ-05.4](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) | 原子显示与多端尺寸礼让 | [CTR-07.1](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)、[CTR-07.2](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)、[CTR-07.5](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | TERM-04 | 设计规范；未声明运行时已实现 |
| [REQ-05.5](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) | 空闲经济与退出干净 | [CTR-03.3](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-07.1](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)、[CTR-07.5](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | TERM-05 | 设计规范；未声明运行时已实现 |
| [REQ-06.1](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) | 系统级触达 | [CTR-08.1](contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.2](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | NOT-01 | 设计规范；未声明运行时已实现 |
| [REQ-06.2](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) | 点击准确直达 | [CTR-01.1](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-05.5](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-08.4](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | NOT-02 | 设计规范；未声明运行时已实现 |
| [REQ-06.3](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) | 后台节电与前台速回 | [CTR-03.3](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-04.5](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-08.2](contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.3](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | NOT-03 | 设计规范；未声明运行时已实现 |
| [REQ-06.4](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) | 可靠对账且不骚扰 | [CTR-08.1](contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.3](contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.5](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | NOT-04 | 设计规范；未声明运行时已实现 |
| [REQ-06.5](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) | 权限、隐私与交付真实 | [CTR-01.5](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-06.3](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md)、[CTR-08.2](contracts/CTR-08-NOTIFICATION-AND-RESUME.md)、[CTR-08.5](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | NOT-05 | 设计规范；未声明运行时已实现 |
| [REQ-07.1](requirements/REQ-07-SESSION-MANAGEMENT.md) | 可追溯的分支克隆 | [CTR-04.1](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-05.5](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | SES-01 | 设计规范；未声明运行时已实现 |
| [REQ-07.2](requirements/REQ-07-SESSION-MANAGEMENT.md) | 一致重命名 | [CTR-05.5](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-08.3](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | SES-02 | 设计规范；未声明运行时已实现 |
| [REQ-07.3](requirements/REQ-07-SESSION-MANAGEMENT.md) | 统一而诚实的计量 | [CTR-05.4](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.5](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | SES-03 | 设计规范；未声明运行时已实现 |
| [REQ-07.4](requirements/REQ-07-SESSION-MANAGEMENT.md) | 可恢复归档 | [CTR-04.4](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md)、[CTR-05.5](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-08.4](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | SES-04 | 设计规范；未声明运行时已实现 |
| [REQ-07.5](requirements/REQ-07-SESSION-MANAGEMENT.md) | 并发与生命周期安全 | [CTR-01.5](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md)、[CTR-03.5](contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-05.1](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md)、[CTR-05.5](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | SES-05 | 设计规范；未声明运行时已实现 |

## 3. 契约条款 → 全部来源需求（40项）

| 契约条款 | 来源需求与场景 | 核验责任 |
|---|---|---|
| [CTR-01.1](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md) | [REQ-01.1](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-01、[REQ-06.2](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-02 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-01.2](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md) | [REQ-01.2](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-02、[REQ-01.5](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-01.3](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md) | [REQ-01.2](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-02、[REQ-01.4](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-04、[REQ-02.1](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-01、[REQ-02.5](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-01.4](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md) | [REQ-01.4](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-01.5](contracts/CTR-01-HOST-IDENTITY-AND-PAIRING.md) | [REQ-01.4](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-04、[REQ-01.5](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-05、[REQ-06.5](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-05、[REQ-07.5](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-02.1](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md) | [REQ-01.1](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-01、[REQ-01.3](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-03、[REQ-02.1](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-01、[REQ-02.5](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-02.2](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md) | [REQ-01.3](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-03、[REQ-02.2](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-02 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-02.3](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md) | [REQ-02.3](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-03、[REQ-02.4](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-02.4](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md) | [REQ-02.3](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-03、[REQ-05.1](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-01 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-02.5](contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md) | [REQ-02.2](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-02、[REQ-02.4](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-03.1](contracts/CTR-03-TRANSPORT-AND-FRAMING.md) | [REQ-03.1](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-01、[REQ-04.4](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-03.2](contracts/CTR-03-TRANSPORT-AND-FRAMING.md) | [REQ-03.1](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-01 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-03.3](contracts/CTR-03-TRANSPORT-AND-FRAMING.md) | [REQ-02.5](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-05、[REQ-05.5](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-05、[REQ-06.3](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-03 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-03.4](contracts/CTR-03-TRANSPORT-AND-FRAMING.md) | [REQ-03.5](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-05、[REQ-05.1](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-01、[REQ-05.2](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-02 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-03.5](contracts/CTR-03-TRANSPORT-AND-FRAMING.md) | [REQ-02.4](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-04、[REQ-07.5](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-04.1](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md) | [REQ-03.1](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-01、[REQ-03.3](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-03、[REQ-07.1](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-01 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-04.2](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md) | [REQ-03.1](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-01、[REQ-03.4](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-04.3](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md) | [REQ-03.2](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-02 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-04.4](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md) | [REQ-03.3](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-03、[REQ-03.5](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-05、[REQ-07.4](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-04.5](contracts/CTR-04-WINDOWED-PAGING-PROTOCOL.md) | [REQ-03.4](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-04、[REQ-03.5](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-05、[REQ-06.3](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-03 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-05.1](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | [REQ-04.1](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-01、[REQ-07.5](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-05.2](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | [REQ-04.1](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-01、[REQ-04.2](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-02 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-05.3](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | [REQ-04.2](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-02、[REQ-04.5](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-05.4](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | [REQ-04.5](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-05、[REQ-07.3](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-03 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-05.5](contracts/CTR-05-PROVIDER-ADAPTER-SPI.md) | [REQ-06.2](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-02、[REQ-07.1](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-01、[REQ-07.2](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-02、[REQ-07.3](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-03、[REQ-07.4](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-04、[REQ-07.5](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-06.1](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md) | [REQ-04.3](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-03 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-06.2](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md) | [REQ-04.3](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-03 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-06.3](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md) | [REQ-04.3](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-03、[REQ-04.4](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-04、[REQ-06.5](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-06.4](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md) | [REQ-03.2](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-02、[REQ-04.4](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-06.5](contracts/CTR-06-RICH-SURFACE-CARD-SCHEMA.md) | [REQ-04.5](requirements/REQ-04-UNIVERSAL-PROVIDER-UX.md) / UX-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-07.1](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | [REQ-05.4](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-04、[REQ-05.5](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-07.2](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | [REQ-03.3](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-03、[REQ-05.3](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-03、[REQ-05.4](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-07.3](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | [REQ-05.1](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-01、[REQ-05.2](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-02 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-07.4](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | [REQ-05.3](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-03 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-07.5](contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md) | [REQ-05.4](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-04、[REQ-05.5](requirements/REQ-05-LOW-LATENCY-TERMINAL.md) / TERM-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-08.1](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | [REQ-01.5](requirements/REQ-01-HOST-CENTRIC-IDENTITY.md) / ID-05、[REQ-06.1](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-01、[REQ-06.4](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-08.2](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | [REQ-02.5](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-05、[REQ-06.1](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-01、[REQ-06.3](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-03、[REQ-06.5](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-08.3](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | [REQ-02.3](requirements/REQ-02-NETWORK-ADAPTIVE-ROUTING.md) / NET-03、[REQ-03.4](requirements/REQ-03-LONG-CONTEXT-FLUENCY.md) / CTX-04、[REQ-06.3](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-03、[REQ-06.4](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-04、[REQ-07.2](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-02 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-08.4](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | [REQ-06.2](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-02、[REQ-07.4](requirements/REQ-07-SESSION-MANAGEMENT.md) / SES-04 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |
| [CTR-08.5](contracts/CTR-08-NOTIFICATION-AND-RESUME.md) | [REQ-06.4](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-04、[REQ-06.5](requirements/REQ-06-CROSS-DEVICE-NOTIFICATION.md) / NOT-05 | 服务端协议实现 + Android/iOS/Desktop 独立互操作与体验验收 |

## 4. 事实、设计决议与兼容迁移

| 议题 | 已读证据 | 本次明确决议/边界 |
|---|---|---|
| 主机身份 | `server/internal/pairing/host_id.go`：128-bit Base32，独立于 token | 原样保留 host_id；新增非对称主机验签，不改成公钥 hash 或硬件ID |
| 配对认证 | `pairing/qr.go` QR v1；`api/identity.go` HMAC identify | 新 QR v2+主机/客户端签名握手；旧协议不静默升级/降级，不声称当前已有TLS钉扎 |
| 路由优先级 | 需求维基 host-auto-discovery-routing 与原始需求101：TS优先、健康不抢占、全不可达无额外提示 | 本轮显式任务 LAN > Tailscale > Relay 优先；以并发错峰启动/同批裁决实现，先认证可用者立即胜出。健康不抢占和静默探索继续有效 |
| 大数据与终端 | `protocol/frames.go` v1 envelope；`binary.go` 1MiB encode cap | 新 profile 16KiB WS message + HTTP bulk；不把限制强套现有binary v1，不能直接替换破坏稳定性能 |
| 长会话 | `protocol/conversation.go` conversation_v1；`guirpc/worker.go` 8MiB/4000条内存历史和32MiB单record | conversation_window_v1 为新设计：持久索引、16位Hex、窗口+增量；不将旧有限回放称无限历史 |
| 原生Provider | `guirpc/supervisor.go` 当前仍含私有worker与子进程监督；`worker.go` get_commands投影 | 目标回归原生标准CLI/透明桥接；本轮不修改代码，四Provider能力须按版本逐一实测而非假设API存在 |
| 同步帧 | `api/reflow_gate.go` 增量匹配CSI ?2026与geometry epoch | 保护旧resize观察根因；同步end不等于正确行列。超时保留上一完整帧，不发布半帧 |
| 通知 | `notify/store.go` 独立notification-host-id、MaxRecords=1000；旧notifications_v1十进制seq | 新profile统一主机身份、独立stream与Hex cursor、可选系统推送；legacy数据需显式映射/迁移，不能直接拼接或删旧历史 |
| 多端尺寸 | `docs/多端协同与尺寸驻留契约规范.md` Presence+retain+服务端零策略拦截 | 保持事实广播、客户端礼让，不新建几何仲裁租约或服务端resize拒绝策略 |
| 100ms与性能基线 | 本轮明确目标<100ms；旧维基200ms；2026-08-22真机稳定基线 | 新严格目标按冷暖和网络档位测；不承诺违反物理RTT，保留稳定版本不倒退门，INCONCLUSIVE不能放行 |

## 5. 跨域集成与兼容验收门

| Gate | 操作与断言 | 对应场景 |
|---|---|---|
| G-01 身份/路由 | 三端绑定同一主机，注入同名异钥、三路径竞争、健康路径恢复；不能错误合并/降级/抢占 | ID-01～05、NET-01～05 |
| G-02 分帧/窗口 | WS编码后≤16KiB；冷首屏不全量回放；同H分页+WS接续无缺口；大正文只引用 | CTX-01/03/04/05、UX-04 |
| G-03 视口/卡片 | Reading中更新工具/差异/图片并加载前页；锚点≤1dp漂移，未知内容只读降级 | CTX-02、UX-03/04 |
| G-04 Provider/管理 | 四Provider逐个记录原生版本与真实能力，目录预算/链接逃逸受限，分支/改名/额度/归档不假实现 | UX-01/02/05、SES-01～05 |
| G-05 终端 | 真正alt-screen TUI中首点、拖动、双指滚轮、高RTT背压、断线/2026/多端尺寸，零误输入 | TERM-01～05 |
| G-06 通知/恢复 | 三端真正OS横幅+杀进程点击、错主机/旧instance拒绝、去重+漏推补账，后台不保活 | NOT-01～05、SES-04 |
| G-07 性能 | 先envcheck；冻结三夹具四段同批A/B/A/B，B/A≤1.10；另测本轮<100ms目标；最后用户真机秒开无空白 | CTX-01/05、TERM-04/05、NOT-03 |

### G-07 不可放宽的测量边界

`sh tools/perfbase/envcheck.sh --gate` 必须先过；再遵循 `.team/nodes/input-full-auto/perf-design/CONTRACT.md`。A绑定tag `baseline-20260822-release` 与参考APK MD5 `0907d6881bb1e034ef33a49f89afaa44`，B候选不同MD5；三夹具 `big_scrollback/real_claude_idle/redraw_tui`，四段 `tap_to_route_enter/route_enter_to_first_frame/first_frame_to_first_draw/tap_to_first_draw`，每包每夹具≥10完整冷点开样本，p50/p95各段B/A≤1.10，保留outlier与环境原始值。缺样本、身份、事件、环境就是不可判；当前已读CONTRACT仍写 `contract: blocked`，本文不伪称存在完整可执行采样器。
.team/perf/baseline-20260822.json 及tag同路径为null/INCONCLUSIVE，不是有效性能门。本轮运行文档/Schema/离线密码学校验与隔离tmux控制输出范围探针，不跑产品性能、AVD或生产daemon。

## 6. 协议实施顺序与追踪纪律

1. 先完成隔离互操作红测和身份/协议协商，旧客户端继续原协议；不能用重写旧帧来“一步上线”。
2. 各新能力单独协商上线，按矩阵场景验证，再逐端开启；不支持时诚实降级，安全绑定不自动回legacy。
3. Schema变更同步内联副本、机器文件、有效/无效fixture与双向映射；运行 `python3 server/docs/tools/validate.py`。
4. 产品修复仍须先成功复现，代码/测试/审查与真实设备验收按项目流程推进；文档交付不是实施授权或发布许可。
5. 各端交付证据必须同时记录 REQ-ID、CTR-ID、场景ID、schema/profile版本、构建、网络/数据档位、原始结果与截图；日志没有原始操作数不可验收。
