# 工作进程剥掉手机不渲染的内容并取消 Pi 对话框 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 在工作进程一侧瘦身，而不是让手机丢弃：系统提示、重复的工具结果消息、扩展界面装饰（状态栏、小部件、标题）、增量里的用量统计和 `agent_end` 附带的整段消息，每轮可以省下几十 KiB 的手机流量。
2. 模型列表与会话状态只保留界面要显示的字段：价格、端点和请求头留在主机上，不发给手机。
3. Pi 的确认/选择/输入/编辑对话框（`confirm`、`select`、`input`、`editor`）由工作进程立即回复 `cancelled:true`：当时没有无头的审批界面，宁可明确取消，也不让代理永远等待，更不代替用户批准。请求记录本身照样发给手机。
4. 工具的中间结果是累积快照，逐块转发在慢链路上是平方级流量，所以每个工具每 150 ms 最多发一次，窗口内只保留最新一份。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| 整合前的父 L1 措辞"the daemon relays their conversation as typed messages, tool cards, approvals and questions, and forwards the user's replies"，以 Pi 工作进程为例 | Pi 的审批与提问类请求不会等待用户答复：server/internal/guirpc/worker.go:536-542@f41ed2682 立即回复取消；守护进程的命令白名单里也没有任何回答对话框的命令（server/internal/api/conversation.go:288-323@f41ed2682） | STALE-BEHAVIOR（2026-11-30 整合时父 L1 已按代码更正并改名） |
| 整合前的父 L1 措辞"Content the adapter does not recognise is shown through a safe fallback, never silently dropped" | 对 Pi：`extension_ui_request` 中方法不是 confirm/select/input/editor/notify 的记录被直接丢弃（worker.go:543-545@f41ed2682），`turn_start`/`turn_end` 与 system、toolResult 角色的消息也被丢弃（worker.go:440-442、463-464@f41ed2682）；未知类型的记录则原样转发，没有降级卡片 | WEAKER（2026-11-30 整合时父 L1 已按代码更正） |

## 谱系 / Lineage

- f828236f2（2026-10-04）引入记录投影、对话框取消与工具限流。
- 9da33dd44（2026-10-05，issue #50 D4）加入模型列表与 `set_model` 的瘦身投影。
