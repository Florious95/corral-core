# 手机订阅托管对话并被告知流结束的原因 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 对话复用已认证的同一条 WebSocket，而不是开第二个端口或路由：配对、令牌与回压只有一套，终端镜像路径不受影响。代价是对话帧必须先协商能力，未协商时一律按"未知帧类型"拒收。
2. 守护进程不解析代理的 JSON：工作进程的每行记录以 `{"seq":` 开头，守护进程把 `ref` 拼在前面直接转发，避免逐个 token 解码再编码。代价是任何不以该前缀开头的行都会结束这条流，而不是被跳过。
3. 流结束原因只分三种：面板不是托管对话（不可用）、代理已退出、流断但代理仍在（应带 `after_seq` 重订）。判断依据是私有 socket 是否仍存在，不额外探测进程。

## 代码对照 / Contradictions

以下是读代码得到的线索（lead），不是运行结论：

| 线索 | 代码 | 说明 |
|---|---|---|
| 每连接订阅数满 8 时回复的原因是 `lost` | server/internal/api/conversation.go:69-72@f41ed2682 | 协议注释把 `lost` 定义为"代理仍在、链路掉了，请带 after_seq 重订"（server/internal/protocol/conversation.go:50-52@f41ed2682）。用它拒绝第 9 个订阅，会诱导客户端立即重订并再次被拒。静态，中等置信度；范围内没有用例覆盖这条分支。 |
| 拨号、写 hello 或读 ready 失败一律报 `exited` | server/internal/api/conversation.go:198-201@f41ed2682 | 只有在已经收到 ready 之后才会区分 `lost`；socket 仍存在但握手失败（例如工作进程繁忙超时）也会被报成代理已退出。静态，低置信度。 |

## 谱系 / Lineage

- f828236f2（2026-10-04）"feat(serve): conversation_v1 over the existing /ws with a managed Pi RPC worker" 引入订阅、转发与三种结束原因。
- 7732374cf（2026-10-05，issue #54）加入"原地升级进行中"的等待与 `lost` 判定。
