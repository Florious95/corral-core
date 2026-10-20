# REQ-05 · 低延迟终端与连续触控

> 性质：跨端需求正本（What & Why），规范目标，不是实现完成声明。适用 Android / iOS / Desktop / 服务端。

## 1. 目的与边界

终端模式是原生 CLI 的忠实显示器与键盘；高速输出和高频触控不能造成停顿、排队回放或误输入。

实现手段只在关联契约中定义；本文件不规定线缆字段、框架或 UI 像素。规范词“必须/不得”是验收约束。指标需按档位报告，未满足前置条件为不可判，不得判通过。

## 2. 原子需求

### REQ-05.1 · 零感停顿的输入

键盘、快捷键、粘贴和指针操作不等待全量历史或 UI 重排；输入回执只能证明主机实际接收，不把排队视为执行。断线结果未知时不能自动重发可能已执行的输入。

核验：**TERM-01**。对应契约：[CTR-02.4](../contracts/CTR-02-MULTI-PATH-RACING-ROUTER.md)、[CTR-03.4](../contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-07.3](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)。

### REQ-05.2 · 连续手势背压

连续触控与滚轮在网络慢时保持有界；松手后不能继续数十秒回放。按下/抬起与最终位置必须保序，滚轮距离和指针位置的合并规则不能混为一谈。

核验：**TERM-02**。对应契约：[CTR-03.4](../contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-07.3](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)。

### REQ-05.3 · 平滑阅读与模式正确

本地历史阅读具备阻尼与惯性；应用接管鼠标的全屏程序收到正确滚轮/拖动，未接管时由本地历史处理。连接后的第一次点击也要正确，不依赖碰巧经过一次模式切换。

核验：**TERM-03**。对应契约：[CTR-07.2](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)、[CTR-07.4](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)。

### REQ-05.4 · 原子显示与多端尺寸礼让

终端原子更新不可露出半屏；Android/iOS 与 Desktop 同看时客户端礼让移动端尺寸，离开后可接管，正常网络恢复/重进不触发不必要重排。服务端提供事实，不增设尺寸权限仲裁。

核验：**TERM-04**。对应契约：[CTR-07.1](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)、[CTR-07.2](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)、[CTR-07.5](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)。

### REQ-05.5 · 空闲经济与退出干净

空闲不高频创建子进程，不因每个手势派生进程；监听与订阅共享有界资源。退出后无孤儿、悬挂订阅和遗留测试端口。所有缓冲溢出和等待都有可见恢复路径。

核验：**TERM-05**。对应契约：[CTR-03.3](../contracts/CTR-03-TRANSPORT-AND-FRAMING.md)、[CTR-07.1](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)、[CTR-07.5](../contracts/CTR-07-PERSISTENT-CONTROL-CHANNEL.md)。

## 3. SLO、前置条件与容错边界

- 本地键入/手势反馈 p95 ≤1 个显示周期；已连接、RTT ≤20ms 的键入到主机回显 p95 ≤80ms。广域网另外记录 RTT，不能把本地反馈当远端执行。
- 60/120Hz 连续触控 30s，松手后无与输入时长成比例的积压；无网络故障时最终抬起确认 ≤1 RTT+50ms（此前在途事件可额外占 1 RTT）。
- 正常 60Hz 阅读 p95 帧耗时 ≤16.7ms；欠载/软件渲染设备须报告环境，不放宽成伪绿。
- 空闲 5min 的进程派生次数 0（外部明确事件除外）；单台被测主机服务空闲 CPU 均值 <1% 单核，RSS 与队列不持续增长。
- 坚持 2026-08-22 release 真机“秒开无空白”金标准；设计参数不等于已有性能证明。

## 4. 跨端验收场景

1. **TERM-01**：大输出同时键入、回执前断网、回执丢失后恢复；无重复执行、未知明确。
2. **TERM-02**：120Hz 拖动/正反滚轮，注入 300ms RTT 与丢包，核最终位置与抬起，不出现延迟回放长尾。
3. **TERM-03**：shell、鼠标模式 TUI、替代屏分别首点、双指滚动、惯性；只走对应语义。
4. **TERM-04**：完整/破损/跨分片原子更新，手机+桌面加入退出、驻留同尺寸重进；无半屏、无尺寸争夺。
5. **TERM-05**：空闲与退出采样，连接/订阅数归零；只清理本测试创建的资源，不碰生产 tmux。

## 5. 证据与变更规则

至少记录候选提交/构建、平台/设备、网络路径、数据规模、冷暖缓存、起止事件、样本原始值、错误与降级结果。安全数据必须脱敏；不能只留下“PASS”。

所有需求与契约的双向映射见 [TRACEABILITY-MATRIX](../TRACEABILITY-MATRIX.md)。本轮仅冻结设计；通过 schema 校验不代表体验或性能验收通过。
