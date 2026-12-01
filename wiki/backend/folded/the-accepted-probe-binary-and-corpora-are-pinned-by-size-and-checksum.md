# 认可的探针二进制与语料按大小和校验和钉死 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 状态只来自一个经过验收的外部探针，并且按版本坐标（平台、二进制大小与 SHA-256、两份语料的 SHA-256）钉死：探针升级必须同时改清单，不能静默换成另一个二进制。
2. 守护进程宁可拒绝启动，也不在探针不可用时退回“全部 unknown”：生产中探针还承担身份过滤（只列出可识别的 agent），没有它，一级菜单会列出所有 shell。
3. Pi 扩展缺失只记录错误、不阻止启动：Pi 状态退化为探针给出的 unknown/abnormal。

## 代码对照 / Contradictions

- L1 声称“二进制必须与认可的大小和校验和一致，输出才会被使用”：wiki/backend/l1/catalog/agent-status-comes-from-a-verified-host-probe.ts:13。代码更严：校验失败时守护进程直接以退出码 1 拒绝启动并记录 “accepted nodeprobe capability unavailable; refusing startup”，server/cmd/agentmirrord/main.go:103-106 @f41ed2682。分类：STRICTER。
- 未见证的拒收分支：平台不符、二进制大小或 SHA-256 不符、语料数量不是 2、语料路径异常、语料 SHA-256 不符（server/internal/nodeprobe/nodeprobe.go:66-111、:160-184）以及守护进程的拒绝启动（main.go:103-106）都没有任何用例驱动。现有见证只证明清单数值被钉住、以及本机安装的二进制能通过校验并运行。缺口，不是缺陷。
- 宿主依赖：TestAcceptedInstalledBinaryOnIsolatedFakeSocket 依赖 /Users/alauda/.local/bin/nodeprobe（或 PATH 上同名文件）与本机 Pi 扩展；在其他主机上 ResolveCapability 会失败，用例因此报错（darwin/arm64 以外跳过）。账本在本机运行时该二进制大小与 SHA-256 与清单一致。

## 谱系 / Lineage

- 063 号需求引入 nodeprobe；清单钉住源提交 23f2345da605d66cf85cefc9bd4b8d972d6bfb4c 与树 a6f16f70cf5df927b744affc1414bc1f1e5689d7。账本 f41ed2682 中两个用例两次运行均为绿。
