# Cursor 会话只在登录与原生身份得到证明后就绪 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 只复用主机上已有的 `cursor_login` 登录，不做自动登录：原生端没有广告这个方法，或认证失败，就直接终止，提示需要在主机侧登录。
2. 加载失败绝不退回新建：`session/load` 的任何失败都终止启动，不会悄悄换成 `session/new` 给用户一个空会话。
3. 加载响应省略 `sessionId` 时沿用已授权的请求 id（原生实现确实会省略）；一旦出现回显，必须是与请求完全相同的非空字符串，不做去空白或大小写折叠。新建则必须返回非空 id，不能从通知里猜。
4. 加载回放可能先于响应到达：绑定前的通知先排队（有上限），身份确定并通过通知前缀屏障后再投影；会话 id 不是目标会话的更新只计数隔离，不写入当前会话。

## 代码对照 / Contradictions

| 声明 | 代码 | 类别 |
|---|---|---|
| server/docs/blueprints/CURSOR-GUI-ADAPTATION-SPEC.md:133 "记录 RPC id、method、requested sessionId、instance 和 load 代次" | 加载前的校验都存在（server/internal/cursorprovider/adapter.go:110、212、218@f41ed2682），但这些字段都不持久化；只保存了 session/workspace 绑定（:118-130） | WEAKER |
| 同文件 :134 "其它已授权且已绑定 session 的背景更新走自己的流" | 会话 id 不等于目标的更新一律只增加隔离计数（server/internal/cursorprovider/native_events.go:45-47、session_identity.go:53-59@f41ed2682），没有任何路由 | WEAKER |
| 同文件 :146-147 状态表含 `Unbound` 与 `TerminalOnly` | 代码只有 Spawn、Handshake、Ready、Streaming、Terminated（adapter.go:132、200、275、173、428，native_events.go:90@f41ed2682） | ABSENT |
| server/internal/cursorprovider/README.md:12-15 "initialize v1、既有 cursor_login 认证与显式 new/load；new 绝不替代失败的 load" | adapter.go:179-232@f41ed2682 | MET |

以上蓝图比对由一个只读子代理完成、并由本构建者抽查锚点；属于声明对照，不是运行结论。

## 谱系 / Lineage

- d44cf96d7（2026-10-19）引入握手；e3a9b120d（2026-10-19）"bind load identity to authorized request context" 加入 CL-01 身份规则与回放隔离。
