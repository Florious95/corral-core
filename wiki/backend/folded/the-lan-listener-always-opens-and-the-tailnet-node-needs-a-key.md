# 局域网监听始终打开，tailnet 节点需要密钥 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：leader 转述）

取舍：
1. 降级运行：用户裁定 tailnet 失败或中断时，守护进程降级为只服务局域网，不退出进程。代码在 f41ed2682 上已是这样：拉起超时或失败、tailnet 监听失败、之后的 tailnet 服务错误，都只记一条不含凭据的告警，局域网继续服务。这一行为由此成为产品要求；README 与两处代码注释所说的“明确退出”成为过时的文档漂移。
2. 局域网优先：监听器组先打开局域网监听，内嵌节点只构造、不启动；守护进程在局域网已开始服务之后，才在后台拉起节点。因此控制面握手无论快慢，都不阻塞局域网。
3. 上游调试开关 `TS_DEBUG_REGISTER` 会在本地脱敏钩子生效之前，把完整的注册请求（含密钥）写进上游日志。所以有密钥时直接拒绝启动，而不是提供一个看似安全的日志器。
4. 见证缺口：裁定时，被定为产品要求的降级路径在守护进程层面没有任何用例（缺陷 D53）。Step 3 补上了启动失败的守护进程级见证，在集成树 48e1c16fd 上为绿。tailnet 监听失败与之后的服务错误仍无见证，因为单元测试从不让真实节点入网。

## 代码对照 / Contradictions

- 声称：server/README.md:98-100「控制面握手失败、key 无效/过期或 tailnet listener 失败都会明确退出，不会假装降级成功」。代码：server/cmd/agentmirrord/main.go:253-276 在失败时记录 `tailnet_up_failed` / `tailnet_listen_failed` 并返回，之后的服务错误记录 `tailnet_serve_failed`（:273-274），局域网继续服务（@f41ed2682；集成树 48e1c16fd 上行为相同，行号前移一行）。类别：STALE-BEHAVIOR。按 2026-11-30 裁定，代码是对的，README 是待修正的文档漂移；集成树没有改动文档，这一行从 D53 移入缺陷 D56（文档改动须经用户授权）。
- 已关闭：f41ed2682 上 server/cmd/agentmirrord/main.go:390-391 注释「past it the daemon fails loudly」与 server/internal/tsnetd/tsnetd.go:236-237 注释「startup must fail visibly instead」与降级代码相反。集成树上两处已改写为超时后记录告警、继续服务局域网（server/cmd/agentmirrord/main.go:389-390、server/internal/tsnetd/tsnetd.go:235-236@48e1c16fd）。run 自己的契约注释 server/cmd/agentmirrord/main.go:72 与代码一致。
- 缺陷线索（静态阅读，中等置信度）：Group 的 started 字段由后台拉起协程写入（server/internal/tsnetd/tsnetd.go:259，监听路径 :223），由 run 退出时的延迟清理调用 Close 读取（server/internal/tsnetd/tsnetd.go:290），两者之间没有同步。终止信号恰在拉起过程中到达时，这是一次数据竞争，Close 可能看到 false 而跳过关闭节点；进程随即退出，影响有限。未用竞态检测器运行验证。
- 待裁定（运行探针前的静态阅读，Step 3 单测席位发现）：配置了密钥时，tailnet 状态目录无法创建（server/internal/tsnetd/tsnetd.go:161@f41ed2682）或默认目录无法解析（:156）都会让构建监听器组失败，而 server/cmd/agentmirrord/main.go:165-174@f41ed2682（集成树 48e1c16fd 上为 :164-173，行为相同）对任何构建错误记录 `failed to open listeners` 并以退出码 1 结束进程。也就是说，一个只属于 tailnet 的配置故障会让守护进程退出，局域网也随之不服务。本契约“tailnet 绝不结束进程”只列了启动失败、监听失败与之后的服务错误三种情形，没有覆盖这一种；是否也应降级为只服务局域网，留给 leader 向用户确认，单测未对其下断言。`TS_DEBUG_REGISTER` 与密钥同时出现时的拒绝（tsnetd.go:130）是有意的安全拒绝，不在此列。
- 已核对且相符：server/README.md:81-82（无密钥不接触控制面、不建状态目录）、:120-121（上游日志脱敏、拒绝 `TS_DEBUG_REGISTER`）、:58（`TS_CONTROL_URL`）。

## 谱系 / Lineage

- 9b80d4f0f（2026-09-28）整体导入，5530953e3（2026-10-01）恢复全量服务端能力。监听器组的十五个单元用例在见证账本两次默认运行中均为绿；单元测试从不启动节点，真实 tailnet 联通在 server/README.md 的未验证清单中。
- 2026-11-30 用户裁定（leader 转述）：tailnet 失败只降级，定为产品要求。
- 2026-11-30 裁定落地（Step 3）：守护进程层面新增启动失败降级的见证 TestRunTailnetStartFailureKeepsLANServing，在 f41ed2682 上与集成树 48e1c16fd 上均为绿。
- 2026-11-30 集成收口：两处过时代码注释已改写，D53 关闭；README 的退出说法未改，转入 D56。
