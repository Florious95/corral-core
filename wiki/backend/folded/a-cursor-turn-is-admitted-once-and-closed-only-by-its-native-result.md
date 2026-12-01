# Cursor 回合只受理一次且只由原生结果关闭 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 先持久化受理记录再发送：调用方的短上下文（例如一次 HTTP 请求）结束不会取消原生回合；同一个操作 id 重复提交只返回已存的操作，不重发；内容或实例变了则冲突。
2. 关闭回合需要三件事同时成立：原生对 `session/prompt` 的响应、3 秒内通过通知前缀屏障、当前活动回合仍是这一个。任何一项不成立都记为"未知"，并关闭绑定，宁可承认不知道也不制造"已完成"。
3. 取消只是登记意图：`session/cancel` 只在提示请求的每个字节都写出之后才发送，不会抢在提示前面或漏进下一回合；只有原生返回 `stopReason:"cancelled"` 才算取消成功。
4. 连接丢失后不重发提示：重发可能让代理执行两次。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:111 "持久 Corral operation_id 对应一个 native request id" | 持久化的操作记录没有原生请求 id 字段（server/internal/cursorprovider/adapter.go:48-55@f41ed2682），请求 id 由客户端临时生成（server/internal/cursoracp/client.go:180@f41ed2682），二者的对应关系从不记录 | WEAKER |
| 同文件 :178（V04）"assistant 文字段，按 turn/segment 稳定 locator" | 文字只作为内部事件发出，带角色、回合 id、前 4096 字符预览与归档资源（adapter.go:59-68、native_events.go:203@f41ed2682），没有 locator 或分段 id | WEAKER |
| 同文件 :361-363 将 M1 协议解析、M2 卡片、M3 交互标为"未实现" | 编解码、生命周期、卡片与审批/问卷/计划交互都已实现（cursoracp 包、mapper.go、interactions.go@f41ed2682）；动态技能、命令与 @ 上下文仍不存在 | STALE-BEHAVIOR |
| server/internal/cursorprovider/README.md:16-23 关于 BeginPrompt/Operation/Cancel 的描述 | adapter.go:450-693@f41ed2682 | MET |

## 谱系 / Lineage

- d44cf96d7（2026-10-19）"implement internal provider, rich cards and notification fences" 引入回合受理、取消与通知屏障。
