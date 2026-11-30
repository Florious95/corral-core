# 身份查询与身份证明在不泄露令牌的前提下证明主机 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 身份证明只证明「这个 HTTP 回答者知道这台主机的令牌，并且回答的是这个目的地址」，从不认证 WebSocket 连接；所以两个端点都免令牌。
2. 证明绑定到实际连接的本地地址；监听通配地址时只在请求 Host 的字面 IPv4 与端口都与监听端口和目的地址一致时才接受 NAT 别名（如模拟器的 10.0.2.2），否则退回到配置的地址集。
3. 每个远端 IP 每秒五次的共享限流防止扫探；请求体上限 1 KiB 且严格拒绝未知字段与尾随内容。

## 代码对照 / Contradictions

- 缺陷线索（运行时已复现，低影响）：限流表的清理在键数超过 4096 时只删除空列表（server/internal/api/identity.go:84-90），而每个键至少保留一个时间戳，空列表永远不会出现，所以清理从不删除任何键，表随不同远端 IP 的数量无限增长。探针（在 /tmp 的固定提交副本中运行）：4146 个不同 IP 在同一时刻各请求一次，一小时后再来一个新 IP，表中有 4147 个键。
- 弱断言：server/internal/api/identity_limits_test.go:31-41 的 TestIdentifyRejectsBodyOverOneKiB 在超长请求体里放了未知字段 padding；仅凭拒绝未知字段（server/internal/api/identity.go:124）就会返回同样的 400 `bad_request`，所以去掉 1 KiB 上限这个测试也不会失败。探针：只含已知字段的超长请求体返回 400 `bad_request`（上限确实生效）；带未知字段的短请求体同样返回 400 `bad_request`。
- 已核对且相符：docs/README.md:77（Base32 主机身份、QR v1、令牌 HMAC 身份证明）。

## 谱系 / Lineage

- 24f0a646d（2026-10-01）「restore host identity and tmux socket discovery」恢复。八个用例在见证账本两次默认运行中均为绿。
