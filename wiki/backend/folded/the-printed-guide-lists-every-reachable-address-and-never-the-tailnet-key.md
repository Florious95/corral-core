# 打印的配对指引列出每个可达地址且从不打印 tailnet 密钥 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 二维码只承载一个主选地址；指引把其余可达地址逐条列出，供手机连不上主选时手填。回环地址只作为最后兜底的主选，从不作为备选列出。
2. 主选地址的自动探测先问路由表（向一个公共地址做 UDP 连接，不发包），被排除网段（代理软件的虚拟网卡常用的 198.18.0.0/15、链路本地）一律跳过，再退回到排好序的探测表。
3. 二维码在启动时立即打印且不再重打，换来启动不等 tailnet；代价是内嵌节点的 tailnet 地址与节点标识永远不会出现在打印的二维码或指引里。
4. tailnet 密钥只能进二维码载荷；明文指引里绝不出现，与令牌同级保密。

## 代码对照 / Contradictions

- 声称：docs/protocol.md:93-95 与 server/README.md:100 说起网成功后 tailnet 地址会追加进二维码的 `candidates`，指引照常列出 tailnet 地址。代码：server/cmd/agentmirrord/main.go:239-241 在拉起之前以空 tailnet 地址打印一次二维码，此后不再打印（@f41ed2682）；只有主机网卡本身带 100.64.0.0/10 地址时才会列出 tailnet 地址。类别：STALE-BEHAVIOR。
- 声称：server/internal/pairing/probe.go:112-114 注释说接口名（utun*/awdl*/bridge*、en*）属于地址选择契约。代码：server/internal/pairing/probe.go:124-149 从不读取接口名，排除完全按网段（@f41ed2682）。类别：UNENFORCED。
- 声称：server/internal/pairing/probe_test.go:138 注释说「RFC1918 physical-NIC addresses rank first」。代码：server/internal/pairing/probe.go:142 对全部局域网地址按字符串排序，不区分私有与公网，也不区分物理网卡（@f41ed2682）；测试数据恰好只有私有地址。类别：UNENFORCED。
- 父 L1 第二条要点「listing every address a phone may reach it on (LAN first, tailnet when enabled)」：内嵌节点的 tailnet 地址不会被列出，已报告给集成者，未改动。
- 已核对且相符：requirement-base/entries/011-技术路线裁定.md:11（二维码载服务端地址、令牌与可选密钥）、docs/protocol.md:73-75（候选按检测顺序、不含回环、回环主选时候选为空）。

## 谱系 / Lineage

- 9b80d4f0f（2026-09-28）整体导入；5530953e3（2026-10-01）恢复全量服务端能力。相关单元用例（入口六个、探测七个、tailnet 注入六个）在见证账本两次默认运行中均为绿。
