# 面板的每个观看者都知道有几部手机、几台桌面在看 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 计数来自已成功建立的订阅本身，不另设一套计数器：订阅在首帧快照入队之后才计入，拆除时移除，因此拆除与首帧交接竞争时不会出现幽灵计数。
2. 不带 `client_type` 的老客户端仍可订阅（线协议兼容），但不计入在场人数，也不触发在场帧。
3. 计数的是订阅而不是物理设备；同一连接对同一 ref 只能有一个订阅。

## 代码对照 / Contradictions

- 在场帧 `presence_update` 由 server/internal/api/presence.go:7–87@f41ed2682 产生；docs/protocol.md:147–166 的帧类型表与 §4.2 都没有列出这一帧，也没有列出 subscribe 的 `client_type`、`retain_pane_size` 字段。分类：ABSENT（文档缺失）。
- 无见证：api 包测试中检索不到 `PresenceUpdate`、`presence_update` 或 `ClientTypeDesktop`，服务端的在场登记、移除与广播没有任何用例；协议包对该帧的编解码校验不是本契约的见证。本契约因此为 tentative。

## 谱系 / Lineage

- 在本次重建的账本范围内没有与在场相关的运行记录。
