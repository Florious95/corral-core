# 局域网监听始终打开，tailnet 节点需要密钥 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 局域网优先：监听器组先打开局域网监听，内嵌节点只构造不启动；只有守护进程在局域网已开始服务之后才在后台拉起节点，因此控制面握手无论快慢都不阻塞局域网。
2. 代码选择了「tailnet 失败只降级」：拉起超时或失败、tailnet 监听失败都只记一条不含凭据的告警，局域网继续服务。这与 README、父 L1 以及两处代码注释所说的「明确退出」相反；本契约按代码书写，冲突交由维护者裁定。
3. 上游调试开关 `TS_DEBUG_REGISTER` 会在本地脱敏钩子之前把完整注册请求（含密钥）写进上游日志，所以有密钥时直接拒绝启动，而不是提供一个看似安全的日志器。

## 代码对照 / Contradictions

- 声称：server/README.md:98-100「控制面握手失败、key 无效/过期或 tailnet listener 失败都会明确退出，不会假装降级成功」。代码：server/cmd/agentmirrord/main.go:253-276 在失败时记录 `tailnet_up_failed` / `tailnet_listen_failed` 并返回，局域网继续服务（@f41ed2682）。类别：STALE-BEHAVIOR。
- 声称：server/cmd/agentmirrord/main.go:390-391 注释「past it the daemon fails loudly」，server/internal/tsnetd/tsnetd.go:236-237 注释「startup must fail visibly instead」。代码：server/cmd/agentmirrord/main.go:258-262（@f41ed2682）超时只降级。类别：STALE-BEHAVIOR。run 自己的契约注释 server/cmd/agentmirrord/main.go:72 与代码一致。
- 父 L1 第三条要点「a failed tailnet start stops the daemon instead of silently running LAN-only」与上述代码相反，已报告给集成者，未改动。
- 缺陷线索（静态阅读，中等置信度）：Group 的 started 字段由后台拉起协程写入（server/internal/tsnetd/tsnetd.go:259，监听路径 :223），由 run 退出时的延迟清理调用 Close 读取（server/internal/tsnetd/tsnetd.go:290），两者之间没有同步。终止信号恰在拉起过程中到达时，这是一次数据竞争，Close 可能看到 false 而跳过关闭节点；进程随即退出，影响有限。未用竞态检测器运行验证。
- 已核对且相符：server/README.md:81-82（无密钥不接触控制面、不建状态目录）、:120-121（上游日志脱敏、拒绝 `TS_DEBUG_REGISTER`）、:58（`TS_CONTROL_URL`）。

## 谱系 / Lineage

- 9b80d4f0f（2026-09-28）整体导入，5530953e3（2026-10-01）恢复全量服务端能力。监听器组的十五个单元用例在见证账本两次默认运行中均为绿；单元测试从不启动节点，真实 tailnet 联通在 server/README.md 的未验证清单中。
