# 通知同步按冻结视图分页取回保留的历史 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 每次不带页令牌的同步都拍一个历史快照（视图），后续翻页都读这个快照。翻页期间新到的通知不会插进来，也不会造成重复或跳页；新通知从下一次同步的游标之后取回。
2. 游标里的序号用十进制字符串，避免 JavaScript 客户端丢失 uint64 精度；流标识变化（存储被重建）或游标早于保留范围时，响应带 `reset_reason`，客户端据此知道本地历史需要重置。
3. 页令牌是随机值，只在发出它的那条连接上有效，只能用一次；用过或不存在的令牌回 `invalid_field`。

## 代码对照 / Contradictions

- 线索（阅读得出，未运行）：server/internal/api/notifications.go:197-201@f41ed2682 把每个还有下一页的视图存进该连接的令牌表，表的大小没有上限（server/internal/api/ws_conn.go:75），只有令牌被使用或连接关闭时才释放。每个视图复制一份最多 1000 条的记录，所以一个已认证的客户端反复发起同步却从不翻页，可以让这条连接的内存持续增长。置信度：低到中（需要异常客户端）。
- 覆盖缺口：notifications_sync 的线协议处理（页大小默认值、令牌签发与失效、未协商能力时拒绝、存储不可用时拒绝）没有任何测试覆盖；能力门的拒绝码只在副本中运行了探针确认（`unsupported_type`，reason「notifications capability not negotiated」）。存储层的视图与分页由 TestRingAndFrozenPages 见证。

## 谱系 / Lineage

- 历史同步随 2c37d7ae9（2026-09-30）加入；TestRingAndFrozenPages 在两次账本运行中均为绿。
