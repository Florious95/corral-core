# 尺寸变化后的快照要等 CLI 按新尺寸重画完 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 「安静一段时间」不被当作重画完成：二阶段重画（250 ms 画一半、600 ms 画完）会在中间出现静默，按静默截图会把半成品发给手机。代码只接受一个完整的同步输出帧（DEC 2026 的开与关都在本次尺寸变化之后出现）作为提前完成的证据，否则等到 800 ms 硬上限再截图。
2. 完成的同步帧仍可能是按旧宽度算出来的：截图里若有软换行，就拒绝这次提前完成，继续等更新的帧或硬上限。代价是：合法带软换行的程序永远走 800 ms 兜底，而不是走快速路径（TestInitialSubscribeWrappedSynchronizedOutputKeepsBoundedFallback 固定了这一点）。
3. 截图得到的网格必须等于请求的列行数，否则拒绝发布：另一个尺寸所有者（例如桌面端或其他客户端）在重画期间改了窗口时，宁可给出错误帧，也不把别的网格发给手机。

## 代码对照 / Contradictions

- 硬上限与重试上限：server/internal/api/reflow_gate.go:15–16@f41ed2682（800 ms、3 次截图）。
- 软换行拒绝：server/internal/api/ws_handler.go:761–765@f41ed2682；网格校验：server/internal/api/ws_handler.go:782–787@f41ed2682。
- 未找到与本契约冲突的文档声称；docs/protocol.md:206–209 只要求 resize 后补发快照，没有规定何时截图。

## 谱系 / Lineage

- 本契约的十二个用例（真实 tmux 九个、闸门级三个）在两次账本运行中均为绿；时间界限是回环环境下的 400 ms 与 600 ms，不是设备上的 250 ms 点按到字形验收。
