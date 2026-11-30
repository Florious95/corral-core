# 主机通过 DNS-SD 只通告公开身份 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 只通告公开的主机身份与端口，令牌与 tailnet 密钥从不进入任何 DNS 包；手机发现主机后仍须走身份证明与令牌认证。
2. 组播加入失败只降级：局域网服务、身份端点与二维码照常工作。
3. 自写的极小应答器而非第三方库：只回答本服务类型与服务枚举两种问题；为兼容早期测试，任何含有服务类型文本的包也会触发应答。

## 代码对照 / Contradictions

- 声称：requirement-base/entries/027-服务端自动发现.md:3 说服务端自动发现「只入库不施工」。代码：server/internal/pairing/dnssd.go 全文与 server/cmd/agentmirrord/main.go:225-237 已经在启动时注册组播通告，server/internal/api/identity.go:94-169 提供身份端点（@f41ed2682）；服务端一半已施工。类别：STALE-BEHAVIOR。
- 空测：server/internal/pairing/dnssd_test.go:107-112 的 TestDNSAdvertisementPortDoesNotUseNetworkProbe 只断言自己刚写下的字面值，不调用任何生产代码，见证不了任何东西（处置：DEAD）。
- 观察（静态阅读，低置信度）：server/internal/pairing/dnssd.go:262-264 的文本回退使任何含服务类型文本的 UDP 包都会触发一次应答；对服务枚举问题回答的是实例指针而不是服务类型指针（server/internal/pairing/dnssd.go:256 与 :330-336）。
- 已核对且相符：docs/README.md:61 与 :77（稳定的 128 位 Base32 主机身份）。

## 谱系 / Lineage

- 5530953e3（2026-10-01）恢复全量服务端能力时引入。五个用例在见证账本两次默认运行中均为绿，其中一个为空测；组播在真实网络上的发现没有任何驱动走过。
