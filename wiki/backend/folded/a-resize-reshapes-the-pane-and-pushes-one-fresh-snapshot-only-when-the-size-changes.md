# 尺寸请求改面板、只有尺寸真变才补发一帧快照 · 原始意图与取舍

> 用户原话（2026-11-30）：行段由所细化的 L1 的 `sources` 字段列出。

（来源：brownfield reconstruction at f41ed2682）

取舍：
1. 同尺寸请求不补发快照：手机输入法弹起、发送后布局重排都会产生与当前尺寸相同的 resize；客户端把快照当作清屏重建，每次补发都是一次「整屏从上往下刷」（D-27）。代码在开闸前先读当前尺寸，相同就直接返回，一个实时字节都不排空。
2. 读回尺寸与请求前相同时，只有在闸门期间没有排空任何字节时才可以不补发快照：一旦排空过字节，不补发就等于静默丢字节。
3. resize 命令失败时先撤销镜像再回错误帧：闸门已开始排空字节，若恢复增量而不补快照，客户端会缺字节。

## 代码对照 / Contradictions

- 文档声称「resize 成功应用后 S 必须向该连接补发一帧二进制 snapshot」（docs/protocol.md:206–207）。代码：请求尺寸等于当前尺寸时不调用 tmux、不发任何帧（server/internal/api/ws_handler.go:634–637@f41ed2682）；读回等于请求前尺寸且未排空字节时同样不发（server/internal/api/ws_handler.go:659@f41ed2682）。分类：STALE-BEHAVIOR（D-27 之后的行为，文档未更新）。
- 文件头声称「每个 C→S 帧都有可判定结果——ack、数据回复或错误帧；没有帧被静默吞掉」（server/internal/api/ws_handler.go:5–7）。代码：已知但未订阅的 ref 的 resize、同尺寸 resize、另一闸门正在收敛时的 resize 都不回任何帧（server/internal/api/ws_handler.go:613–615、:634–637、:638–642@f41ed2682）。分类：WEAKER。
- 文档「未订阅会话的 resize 仍是 no-op、无任何回复」（docs/protocol.md:210）：对已在目录中的 ref 成立（MET）；目录中不存在的 ref 回 `session_not_found`（server/internal/api/ws_handler.go:608–611@f41ed2682），文档未写这一分支。
- 缺陷线索（静态，中等可信度）：三个依赖托管 PERF17 tmux 包装器的用例（TestResizeBeforeReadFailureStillRepushesSnapshot、TestResizeInternalFailureReturnsSessionNotFound、TestResizeUsesActualReadback；server/internal/api/resize_readback_health_test.go:447、:477、:508 的 Skip）在默认运行中永远跳过，而包装器不在 f41ed2682 的仓库内，账本中也没有门控运行：「读前尺寸失败仍补快照」「resize 失败回错误」「用读回值做 no-op 判定」三条分支没有被接纳的见证。
- 缺陷线索（静态，低可信度）：TestResizeUsesActualReadback 期望读回调用恰为 2 次（resize_readback_health_test.go:611–612）；按 f41ed2682 的代码，请求 120x30 而读回 80x24 时会读尺寸 3 次（处理器的读前一次，server/internal/api/ws_handler.go:629；Resize 内部的同尺寸预检一次与改后读回一次，server/internal/bridge/bridge.go:467 与 :474）。是否失配取决于不在仓库中的包装器如何计数，需在托管环境实跑判定。
- 命名与断言：TestResizeInternalFailureReturnsSessionNotFound 名字说「内部失败」，断言却是 `session_not_found`；代码只在桥接层归类为面板不存在时回 `session_not_found`，其他失败回 `internal`「resize failed」（ws_handler.go:652–656）。用例未运行，无法判定包装器制造的是哪一类失败。

## 谱系 / Lineage

- D-21：退订恢复原尺寸（见面板尺寸契约）；D-27：同尺寸 resize 不补快照（TestSameSizeResizeDoesNotRepushSnapshot 与其正向对照 TestRealResizeStillRepushesSnapshot）；fix-term-residuals：真实 resize 必须补快照并重锚游标。以上用例两次账本运行均为绿。
